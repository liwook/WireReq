// Package wsengine executes WebSocket sessions for WireReq.
//
// Requests use the persisted workspace request shape, including headers and
// subprotocol. Environment variables and secrets are resolved by the caller
// before a request reaches this package.
package wsengine

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/liwook/WireReq/internal/workspace"
)

// DefaultMaxMessageBytes is used when Options.MaxMessageBytes is zero.
const DefaultMaxMessageBytes = 10 << 20

// DefaultHandshakeTimeout limits establishing a connection.
const DefaultHandshakeTimeout = 30 * time.Second

var (
	// ErrNotWebSocket reports an HTTP or otherwise non-WebSocket request.
	ErrNotWebSocket = errors.New("wsengine: request is not WebSocket")
	// ErrEmptyURL reports a missing WebSocket URL.
	ErrEmptyURL = errors.New("wsengine: WebSocket URL is empty")
	// ErrInvalidURL reports a URL that is not a usable ws or wss URL.
	ErrInvalidURL = errors.New("wsengine: invalid WebSocket URL")
)

// Options configures a Client.
type Options struct {
	// HTTPClient performs the handshake. Nil uses a client with a 30 second
	// handshake timeout. The client's timeout limits the handshake only; reads
	// and writes use their own contexts.
	HTTPClient *http.Client
	// MaxMessageBytes limits one incoming message. Zero uses
	// DefaultMaxMessageBytes; a negative value disables the limit.
	MaxMessageBytes int64
}

// Client opens WebSocket connections.
type Client struct {
	httpClient      *http.Client
	maxMessageBytes int64
}

// New creates a WebSocket client.
func New(opts Options) *Client {
	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: DefaultHandshakeTimeout}
	}
	maxMessageBytes := opts.MaxMessageBytes
	if maxMessageBytes == 0 {
		maxMessageBytes = DefaultMaxMessageBytes
	}
	if maxMessageBytes < 0 {
		maxMessageBytes = -1
	}
	return &Client{httpClient: httpClient, maxMessageBytes: maxMessageBytes}
}

// Dial opens a WebSocket connection. The caller must read from the returned
// connection until it closes and must close it when finished.
func (c *Client) Dial(ctx context.Context, spec workspace.Request) (*Conn, error) {
	if spec.Kind != "" && spec.Kind != workspace.KindWebSocket {
		return nil, fmt.Errorf("%w: %s", ErrNotWebSocket, spec.Kind)
	}
	rawURL := strings.TrimSpace(spec.URL)
	if rawURL == "" {
		return nil, ErrEmptyURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, sanitizeURLError(err))
	}
	switch strings.ToLower(parsed.Scheme) {
	case "ws", "wss":
	default:
		return nil, fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, parsed.Scheme)
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("%w: missing host", ErrInvalidURL)
	}

	header := make(http.Header)
	host := ""
	for _, item := range spec.Headers {
		if !item.Enabled || strings.TrimSpace(item.Key) == "" {
			continue
		}
		if strings.EqualFold(item.Key, "Host") {
			host = item.Value
			continue
		}
		header.Add(item.Key, item.Value)
	}
	opts := &websocket.DialOptions{
		HTTPClient:   c.httpClient,
		HTTPHeader:   header,
		Host:         host,
		Subprotocols: splitSubprotocols(spec.Subprotocol),
	}
	conn, resp, err := websocket.Dial(ctx, rawURL, opts)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		return nil, fmt.Errorf("wsengine: dial: %w", sanitizeURLError(err))
	}
	conn.SetReadLimit(c.maxMessageBytes)
	return &Conn{conn: conn}, nil
}

// Conn is an open WebSocket connection.
type Conn struct {
	conn *websocket.Conn
}

// Subprotocol returns the subprotocol the server selected, or "".
func (c *Conn) Subprotocol() string {
	return c.conn.Subprotocol()
}

// Close performs the closing handshake.
func (c *Conn) Close(code int, reason string) error {
	return c.conn.Close(websocket.StatusCode(code), reason)
}

// CloseNow closes the connection without a closing handshake.
func (c *Conn) CloseNow() error {
	return c.conn.CloseNow()
}

func splitSubprotocols(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// sanitizeURLError drops query strings, fragments, and user information from
// URL errors, since credentials may be carried there.
func sanitizeURLError(err error) error {
	var uerr *url.Error
	if !errors.As(err, &uerr) {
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
