package httpengine

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/liwook/WireReq/internal/graphql"
	"github.com/liwook/WireReq/internal/workspace"
)

var pathParamPattern = regexp.MustCompile(`\{([^{}]+)\}`)

func buildRequest(ctx context.Context, spec workspace.Request, userAgent string, noCache bool) (*http.Request, error) {
	method := strings.ToUpper(strings.TrimSpace(spec.Method))
	if method == "" {
		method = http.MethodGet
	}
	authLocation, err := validateAuth(spec.Auth)
	if err != nil {
		return nil, err
	}
	queryParams := spec.QueryParams
	if spec.Auth.Type == workspace.AuthAPIKey && authLocation == workspace.APIKeyQuery {
		queryParams = append(append([]workspace.KV(nil), spec.QueryParams...), workspace.KV{
			Enabled: true,
			Key:     spec.Auth.APIKeyName,
			Value:   spec.Auth.APIKeyValue.Value,
		})
	}
	finalURL, err := buildURL(spec.URL, spec.PathParams, queryParams)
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
		return nil, fmt.Errorf("httpengine: invalid request: %w", sanitizeURLError(err))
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
	if contentType != "" {
		if spec.Body.Mode == workspace.BodyMultipart || req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", contentType)
		}
	}
	if noCache {
		if req.Header.Get("Cache-Control") == "" {
			req.Header.Set("Cache-Control", "no-cache")
		}
		if req.Header.Get("Pragma") == "" {
			req.Header.Set("Pragma", "no-cache")
		}
	}
	if userAgent != "" && req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", userAgent)
	}
	applyAuth(req, spec.Auth, authLocation)
	return req, nil
}

func validateAuth(auth workspace.Auth) (workspace.APIKeyLocation, error) {
	for _, secret := range []workspace.SensitiveValue{auth.Token, auth.Password, auth.APIKeyValue} {
		if secret.SecretRef != "" {
			return "", fmt.Errorf("%w: %s", ErrUnresolvedSecret, secret.SecretRef)
		}
	}
	switch auth.Type {
	case "", workspace.AuthNone:
		return "", nil
	case workspace.AuthBearer:
		if strings.TrimSpace(auth.Token.Value) == "" {
			return "", fmt.Errorf("%w: bearer token is empty", ErrIncompleteAuth)
		}
		return "", nil
	case workspace.AuthBasic:
		if strings.TrimSpace(auth.Username) == "" {
			return "", fmt.Errorf("%w: basic username is empty", ErrIncompleteAuth)
		}
		return "", nil
	case workspace.AuthAPIKey:
		if strings.TrimSpace(auth.APIKeyName) == "" {
			return "", fmt.Errorf("%w: API key name is empty", ErrIncompleteAuth)
		}
		if strings.TrimSpace(auth.APIKeyValue.Value) == "" {
			return "", fmt.Errorf("%w: API key value is empty", ErrIncompleteAuth)
		}
		location := auth.APIKeyIn
		if location == "" {
			location = workspace.APIKeyHeader
		}
		if location != workspace.APIKeyHeader && location != workspace.APIKeyQuery {
			return "", fmt.Errorf("httpengine: invalid API key location %q", location)
		}
		return location, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedAuth, auth.Type)
	}
}

func applyAuth(req *http.Request, auth workspace.Auth, location workspace.APIKeyLocation) {
	switch auth.Type {
	case workspace.AuthBearer:
		req.Header.Set("Authorization", "Bearer "+auth.Token.Value)
	case workspace.AuthBasic:
		raw := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + auth.Password.Value))
		req.Header.Set("Authorization", "Basic "+raw)
	case workspace.AuthAPIKey:
		if location == workspace.APIKeyQuery {
			return
		}
		if strings.EqualFold(auth.APIKeyName, "Host") {
			req.Host = auth.APIKeyValue.Value
			return
		}
		req.Header.Set(auth.APIKeyName, auth.APIKeyValue.Value)
	}
}

func buildURL(raw string, pathParams, queryParams []workspace.KV) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("httpengine: request URL is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("httpengine: invalid request URL: %w", sanitizeURLError(err))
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
	case workspace.BodyForm:
		return buildFormBody(body.Form), "application/x-www-form-urlencoded", nil
	case workspace.BodyMultipart:
		return buildMultipartBody(body.Multipart)
	case workspace.BodyBinary:
		return buildBinaryBody(body.FilePath)
	case workspace.BodyGraphQL:
		data, err := graphql.Payload(body)
		if err != nil {
			return nil, "", err
		}
		return data, "application/json", nil
	default:
		return nil, "", fmt.Errorf("%w: %s", ErrUnsupportedBody, body.Mode)
	}
}

func buildFormBody(rows []workspace.KV) []byte {
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		if !row.Enabled || row.Key == "" {
			continue
		}
		parts = append(parts, url.QueryEscape(row.Key)+"="+url.QueryEscape(row.Value))
	}
	return []byte(strings.Join(parts, "&"))
}

func buildMultipartBody(parts []workspace.MultipartPart) ([]byte, string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for _, part := range parts {
		if !part.Enabled || part.Name == "" {
			continue
		}
		if part.Kind == "file" {
			if err := addMultipartFile(writer, part); err != nil {
				return nil, "", err
			}
			continue
		}
		if err := addMultipartText(writer, part); err != nil {
			return nil, "", err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("httpengine: encode multipart body: %w", err)
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

func addMultipartText(writer *multipart.Writer, part workspace.MultipartPart) error {
	header, err := multipartHeader(part, "")
	if err != nil {
		return err
	}
	field, err := writer.CreatePart(header)
	if err != nil {
		return fmt.Errorf("httpengine: create multipart field %q: %w", part.Name, err)
	}
	if _, err := io.WriteString(field, part.Value); err != nil {
		return fmt.Errorf("httpengine: write multipart field %q: %w", part.Name, err)
	}
	return nil
}

func addMultipartFile(writer *multipart.Writer, part workspace.MultipartPart) error {
	path := strings.TrimSpace(part.FilePath)
	if path == "" {
		return fmt.Errorf("httpengine: file part %q has no file path", part.Name)
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("httpengine: open file part %q: %w", part.Name, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("httpengine: stat file part %q: %w", part.Name, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("httpengine: file part %q is not a regular file", part.Name)
	}
	header, err := multipartHeader(part, filepath.Base(path))
	if err != nil {
		return err
	}
	if part.ContentType == "" {
		contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		header.Set("Content-Type", contentType)
	}
	field, err := writer.CreatePart(header)
	if err != nil {
		return fmt.Errorf("httpengine: create multipart file %q: %w", part.Name, err)
	}
	if _, err := io.Copy(field, file); err != nil {
		return fmt.Errorf("httpengine: write file part %q: %w", part.Name, err)
	}
	return nil
}

func multipartHeader(part workspace.MultipartPart, filename string) (textproto.MIMEHeader, error) {
	params := map[string]string{"name": part.Name}
	if filename != "" {
		params["filename"] = filename
	}
	disposition := mime.FormatMediaType("form-data", params)
	if disposition == "" {
		return nil, fmt.Errorf("httpengine: invalid multipart field %q", part.Name)
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", disposition)
	if part.ContentType != "" {
		header.Set("Content-Type", part.ContentType)
	}
	return header, nil
}

func buildBinaryBody(path string) ([]byte, string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, "", fmt.Errorf("httpengine: binary body has no file path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("httpengine: read body file %q: %w", path, err)
	}
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return data, contentType, nil
}
