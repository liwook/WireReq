// Package httpengine executes HTTP requests for WireReq.
//
// Requests use the persisted workspace request shape, including query
// parameters, path placeholders ({name}), headers, and JSON/text bodies.
// Environment variables and secrets are resolved by the caller before a
// request reaches this package.
package httpengine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
)

// DefaultTimeout is used when Options.Timeout is zero.
const DefaultTimeout = 30 * time.Second

// DefaultMaxResponseBytes is used when Options.MaxResponseBytes is zero.
const DefaultMaxResponseBytes = 10 << 20

const maxRedirects = 10

var (
	// ErrNotHTTP reports a WebSocket or otherwise non-HTTP request.
	ErrNotHTTP = errors.New("httpengine: request is not HTTP")
	// ErrMissingPathParam reports a {name} placeholder without an enabled
	// path parameter.
	ErrMissingPathParam = errors.New("httpengine: missing path parameter")
	// ErrUnsupportedBody reports a body mode this milestone cannot send yet.
	ErrUnsupportedBody = errors.New("httpengine: unsupported body mode")
	// ErrUnsupportedAuth reports an authentication type the engine does not
	// know.
	ErrUnsupportedAuth = errors.New("httpengine: unsupported authentication")
	// ErrIncompleteAuth reports an auth type without the fields it needs.
	ErrIncompleteAuth = errors.New("httpengine: incomplete authentication")
	// ErrUnresolvedSecret reports a secret reference in a request that should
	// have been resolved by the caller before reaching the engine.
	ErrUnresolvedSecret = errors.New("httpengine: unresolved secret")
)

// Options configures a Client.
type Options struct {
	// Timeout limits one request and reading its response. Zero uses
	// DefaultTimeout; a negative value disables the timeout.
	Timeout time.Duration
	// Jar is the cookie jar. Nil creates a jar for the client.
	Jar http.CookieJar
	// Transport is the HTTP transport. Nil clones http.DefaultTransport.
	Transport http.RoundTripper
	// UserAgent is sent when the request has no User-Agent header.
	UserAgent string
	// MaxResponseBytes limits how much of a response body is read. Zero uses
	// DefaultMaxResponseBytes; a negative value reads the whole body.
	MaxResponseBytes int64
	// FollowRedirects allows the client to follow redirects. Nil keeps the
	// current behavior, which follows redirects.
	FollowRedirects *bool
	// NoCacheHeaders adds Cache-Control and Pragma no-cache headers.
	NoCacheHeaders bool
}

// Client sends HTTP requests. It keeps cookies between requests.
type Client struct {
	transport        http.RoundTripper
	jar              http.CookieJar
	timeout          time.Duration
	userAgent        string
	maxResponseBytes int64
	followRedirects  bool
	noCacheHeaders   bool
}

// New creates a client.
func New(opts Options) *Client {
	transport := opts.Transport
	if transport == nil {
		if base, ok := http.DefaultTransport.(*http.Transport); ok {
			transport = base.Clone()
		} else {
			transport = http.DefaultTransport
		}
	}
	jar := opts.Jar
	if jar == nil {
		jar, _ = cookiejar.New(nil)
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	maxResponseBytes := opts.MaxResponseBytes
	if maxResponseBytes == 0 {
		maxResponseBytes = DefaultMaxResponseBytes
	}
	followRedirects := true
	if opts.FollowRedirects != nil {
		followRedirects = *opts.FollowRedirects
	}
	return &Client{
		transport:        transport,
		jar:              jar,
		timeout:          timeout,
		userAgent:        opts.UserAgent,
		maxResponseBytes: maxResponseBytes,
		followRedirects:  followRedirects,
		noCacheHeaders:   opts.NoCacheHeaders,
	}
}

// Jar returns the client's cookie jar.
func (c *Client) Jar() http.CookieJar { return c.jar }

// CloseIdleConnections closes idle connections held by the transport.
func (c *Client) CloseIdleConnections() {
	if closer, ok := c.transport.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

// Response is the result of a completed HTTP exchange.
type Response struct {
	StatusCode int
	Status     string
	Headers    http.Header
	Body       []byte
	Size       int
	Duration   time.Duration
	// Truncated reports that Body stopped at the client's response limit.
	Truncated bool
	// FinalURL is the URL of the last request, after redirects.
	FinalURL string
	// Redirects holds each URL followed during redirects, in order.
	Redirects []string
}

// StreamMeta is the response information available before the body is read.
type StreamMeta struct {
	StatusCode int
	Status     string
	Headers    http.Header
	FinalURL   string
}

// Do sends spec and returns the completed response. HTTP status codes are not
// errors: a 4xx or 5xx response is returned normally.
func (c *Client) Do(ctx context.Context, spec workspace.Request) (*Response, error) {
	return c.do(ctx, spec, nil, nil)
}

// DoStream sends spec and reports response metadata and raw body chunks as
// they arrive. onMeta is called once after the response headers are received;
// onChunk is called for each chunk of body bytes. Chunks are copies and are
// safe for the caller to retain. HTTP status codes are not errors.
func (c *Client) DoStream(
	ctx context.Context,
	spec workspace.Request,
	onMeta func(StreamMeta),
	onChunk func([]byte) error,
) (*Response, error) {
	return c.do(ctx, spec, onMeta, onChunk)
}

func (c *Client) do(
	ctx context.Context,
	spec workspace.Request,
	onMeta func(StreamMeta),
	onChunk func([]byte) error,
) (*Response, error) {
	if spec.Kind != "" && spec.Kind != workspace.KindHTTP {
		return nil, fmt.Errorf("%w: %s", ErrNotHTTP, spec.Kind)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	req, err := buildRequest(ctx, spec, c.userAgent, c.noCacheHeaders)
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{
		Transport: c.transport,
		Jar:       c.jar,
	}
	var redirects []string
	httpClient.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if !c.followRedirects {
			return http.ErrUseLastResponse
		}
		if len(via) >= maxRedirects {
			return fmt.Errorf("httpengine: stopped after %d redirects", maxRedirects)
		}
		redirects = append(redirects, next.URL.String())
		return nil
	}

	started := time.Now()
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("httpengine: send request: %w", sanitizeURLError(err))
	}
	defer resp.Body.Close()

	if onMeta != nil {
		onMeta(StreamMeta{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Headers:    resp.Header.Clone(),
			FinalURL:   resp.Request.URL.String(),
		})
	}

	var body []byte
	truncated := false
	if onChunk == nil {
		if c.maxResponseBytes > 0 {
			body, err = io.ReadAll(io.LimitReader(resp.Body, c.maxResponseBytes+1))
			if err == nil && int64(len(body)) > c.maxResponseBytes {
				truncated = true
				body = body[:c.maxResponseBytes]
			}
		} else {
			body, err = io.ReadAll(resp.Body)
		}
		if err != nil {
			return nil, fmt.Errorf("httpengine: read response body: %w", err)
		}
	} else {
		const streamChunkSize = 32 << 10
		buf := make([]byte, streamChunkSize)
		remaining := c.maxResponseBytes
		for {
			readSize := len(buf)
			if remaining >= 0 && int64(readSize) > remaining {
				readSize = int(remaining)
			}
			if readSize == 0 {
				extra := make([]byte, 1)
				n, readErr := resp.Body.Read(extra)
				if n > 0 {
					truncated = true
				}
				if readErr != nil {
					if readErr == io.EOF {
						break
					}
					return nil, fmt.Errorf("httpengine: read response body: %w", readErr)
				}
				continue
			}
			n, readErr := resp.Body.Read(buf[:readSize])
			if n > 0 {
				chunk := append([]byte(nil), buf[:n]...)
				body = append(body, chunk...)
				if remaining >= 0 {
					remaining -= int64(n)
				}
				if chunkErr := onChunk(chunk); chunkErr != nil {
					return nil, fmt.Errorf("httpengine: stream chunk: %w", chunkErr)
				}
			}
			if readErr != nil {
				if readErr == io.EOF {
					break
				}
				return nil, fmt.Errorf("httpengine: read response body: %w", readErr)
			}
		}
	}
	duration := time.Since(started)
	headers := resp.Header.Clone()
	return &Response{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    headers,
		Body:       body,
		Size:       len(body),
		Duration:   duration,
		Truncated:  truncated,
		FinalURL:   resp.Request.URL.String(),
		Redirects:  redirects,
	}, nil
}

// sanitizeURLError drops query strings, fragments, and user information from
// URL errors, since credentials may be carried there. The error chain stays
// intact for errors.Is and errors.As.
func sanitizeURLError(err error) error {
	uerr, ok := err.(*url.Error)
	if !ok {
		return err
	}
	clean := *uerr
	if parsed, parseErr := url.Parse(uerr.URL); parseErr == nil {
		parsed.RawQuery = ""
		parsed.Fragment = ""
		parsed.User = nil
		clean.URL = parsed.String()
	} else {
		clean.URL = ""
	}
	clean.Err = sanitizeURLError(uerr.Err)
	return &clean
}
