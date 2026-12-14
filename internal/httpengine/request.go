package httpengine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
)

var pathParamPattern = regexp.MustCompile(`\{([^{}]+)\}`)

func buildRequest(ctx context.Context, spec workspace.Request, userAgent string) (*http.Request, error) {
	method := strings.ToUpper(strings.TrimSpace(spec.Method))
	if method == "" {
		method = http.MethodGet
	}
	finalURL, err := buildURL(spec.URL, spec.PathParams, spec.QueryParams)
	if err != nil {
		return nil, err
	}
	body, contentType, err := buildBody(spec.Body)
	if err != nil {
		return nil, err
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, finalURL, reader)
	if err != nil {
		return nil, fmt.Errorf("httpengine: invalid request: %w", err)
	}
	for _, header := range spec.Headers {
		if !header.Enabled || header.Key == "" {
			continue
		}
		if strings.EqualFold(header.Key, "Host") {
			req.Host = header.Value
			continue
		}
		req.Header.Add(header.Key, header.Value)
	}
	if contentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentType)
	}
	if userAgent != "" && req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", userAgent)
	}
	return req, nil
}

func buildURL(raw string, pathParams, queryParams []workspace.KV) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("httpengine: request URL is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("httpengine: invalid request URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return "", fmt.Errorf("httpengine: unsupported URL scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("httpengine: request URL has no host")
	}
	if err := replacePathParams(u, pathParams); err != nil {
		return "", err
	}
	appendQueryParams(u, queryParams)
	return u.String(), nil
}

func replacePathParams(u *url.URL, params []workspace.KV) error {
	rawPath := u.RawPath
	if rawPath == "" || !strings.Contains(rawPath, "{") {
		return nil
	}
	values := make(map[string]string, len(params))
	for _, param := range params {
		if !param.Enabled {
			continue
		}
		if _, exists := values[param.Key]; !exists {
			values[param.Key] = param.Value
		}
	}
	var missing string
	replaced := pathParamPattern.ReplaceAllStringFunc(rawPath, func(match string) string {
		name := match[1 : len(match)-1]
		value, ok := values[name]
		if !ok {
			if missing == "" {
				missing = name
			}
			return match
		}
		return url.PathEscape(value)
	})
	if missing != "" {
		return fmt.Errorf("%w: %s", ErrMissingPathParam, missing)
	}
	decoded, err := url.PathUnescape(replaced)
	if err != nil {
		return fmt.Errorf("httpengine: escape request path: %w", err)
	}
	u.Path = decoded
	u.RawPath = replaced
	return nil
}

func appendQueryParams(u *url.URL, params []workspace.KV) {
	parts := make([]string, 0, len(params)+1)
	if u.RawQuery != "" {
		parts = append(parts, u.RawQuery)
	}
	for _, param := range params {
		if !param.Enabled || param.Key == "" {
			continue
		}
		parts = append(parts, url.QueryEscape(param.Key)+"="+url.QueryEscape(param.Value))
	}
	if len(parts) == 0 {
		return
	}
	u.RawQuery = strings.Join(parts, "&")
}

func buildBody(body workspace.Body) ([]byte, string, error) {
	switch body.Mode {
	case "", workspace.BodyNone:
		return nil, "", nil
	case workspace.BodyJSON:
		return []byte(body.Text), "application/json", nil
	case workspace.BodyText:
		return []byte(body.Text), "text/plain; charset=utf-8", nil
	default:
		return nil, "", fmt.Errorf("%w: %s", ErrUnsupportedBody, body.Mode)
	}
}
