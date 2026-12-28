package httpengine

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
)

func httpRequest(method, url string) workspace.Request {
	return workspace.Request{
		Kind:   workspace.KindHTTP,
		Method: method,
		URL:    url,
	}
}

func TestRequestConstructionAndResponse(t *testing.T) {
	var (
		mu          sync.Mutex
		method      string
		escapedPath string
		rawQuery    string
		headers     http.Header
		body        string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		method = r.Method
		escapedPath = r.URL.EscapedPath()
		rawQuery = r.URL.RawQuery
		headers = r.Header.Clone()
		body = string(raw)
		mu.Unlock()
		w.Header().Set("X-Reply", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))
	t.Cleanup(server.Close)

	client := New(Options{UserAgent: "WireReq test"})
	t.Cleanup(client.CloseIdleConnections)

	spec := workspace.Request{
		Kind:   workspace.KindHTTP,
		Method: "post",
		URL:    server.URL + "/users/{id}/orders?fixed=1",
		PathParams: []workspace.KV{
			{Enabled: true, Key: "id", Value: "a b/c"},
			{Enabled: false, Key: "unused", Value: "ignored"},
		},
		QueryParams: []workspace.KV{
			{Enabled: true, Key: "tag", Value: "one two"},
			{Enabled: true, Key: "tag", Value: "<x>"},
			{Enabled: false, Key: "off", Value: "1"},
			{Enabled: true, Key: "empty", Value: ""},
			{Enabled: true, Key: "", Value: "ignored"},
		},
		Headers: []workspace.KV{
			{Enabled: true, Key: "X-Test", Value: "one"},
			{Enabled: true, Key: "X-Test", Value: "two"},
			{Enabled: false, Key: "X-Disabled", Value: "yes"},
			{Enabled: true, Key: "Content-Type", Value: "application/vnd.test+json"},
		},
		Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"ok":true}`},
	}

	resp, err := client.Do(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if method != "POST" {
		t.Errorf("method = %q, want POST", method)
	}
	if escapedPath != "/users/a%20b%2Fc/orders" {
		t.Errorf("escaped path = %q", escapedPath)
	}
	if rawQuery != "fixed=1&tag=one+two&tag=%3Cx%3E&empty=" {
		t.Errorf("raw query = %q", rawQuery)
	}
	if got := headers.Values("X-Test"); len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Errorf("X-Test = %v, want one and two", got)
	}
	if got := headers.Get("X-Disabled"); got != "" {
		t.Errorf("disabled header was sent: %q", got)
	}
	if got := headers.Get("Content-Type"); got != "application/vnd.test+json" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := headers.Get("User-Agent"); got != "WireReq test" {
		t.Errorf("User-Agent = %q", got)
	}
	if body != `{"ok":true}` {
		t.Errorf("body = %q", body)
	}
	if resp.StatusCode != http.StatusCreated || resp.Status != "201 Created" {
		t.Errorf("status = %d %q", resp.StatusCode, resp.Status)
	}
	if resp.Headers.Get("X-Reply") != "yes" {
		t.Errorf("response header X-Reply = %q", resp.Headers.Get("X-Reply"))
	}
	if string(resp.Body) != "created" || resp.Size != 7 {
		t.Errorf("response body = %q, size = %d", resp.Body, resp.Size)
	}
	if !strings.HasSuffix(resp.FinalURL, "/users/a%20b%2Fc/orders?fixed=1&tag=one+two&tag=%3Cx%3E&empty=") {
		t.Errorf("final URL = %q", resp.FinalURL)
	}
}

func TestDefaultBodyContentTypes(t *testing.T) {
	cases := []struct {
		name     string
		body     workspace.Body
		wantType string
		wantBody string
	}{
		{name: "json", body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"a":1}`}, wantType: "application/json", wantBody: `{"a":1}`},
		{name: "graphql", body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
			Query: "{ hello }", Variables: `{"id": "42"}`, Operation: "Get",
		}}, wantType: "application/json", wantBody: `{"operationName":"Get","query":"{ hello }","variables":{"id":"42"}}`},
		{name: "text", body: workspace.Body{Mode: workspace.BodyText, Text: "hello"}, wantType: "text/plain; charset=utf-8", wantBody: "hello"},
		{name: "none", body: workspace.Body{Mode: workspace.BodyNone}, wantType: "", wantBody: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				mu      sync.Mutex
				gotType string
				gotBody string
			)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				mu.Lock()
				gotType = r.Header.Get("Content-Type")
				gotBody = string(raw)
				mu.Unlock()
				_, _ = w.Write([]byte("ok"))
			}))
			t.Cleanup(server.Close)
			client := New(Options{})
			spec := httpRequest("POST", server.URL)
			spec.Body = tc.body
			if _, err := client.Do(context.Background(), spec); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			if gotType != tc.wantType {
				t.Errorf("Content-Type = %q, want %q", gotType, tc.wantType)
			}
			if gotBody != tc.wantBody {
				t.Errorf("body = %q, want %q", gotBody, tc.wantBody)
			}
		})
	}
}

func TestHostHeader(t *testing.T) {
	var (
		mu      sync.Mutex
		gotHost string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotHost = r.Host
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)
	spec := httpRequest("GET", server.URL)
	spec.Headers = []workspace.KV{{Enabled: true, Key: "Host", Value: "api.example.test"}}
	client := New(Options{})
	if _, err := client.Do(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if gotHost != "api.example.test" {
		t.Errorf("Host = %q, want api.example.test", gotHost)
	}
}

func TestResponseLimit(t *testing.T) {
	const payload = "0123456789abcdef0123456789abcdef"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(server.Close)

	limited, err := New(Options{MaxResponseBytes: 16}).Do(context.Background(), httpRequest("GET", server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if string(limited.Body) != payload[:16] || limited.Size != 16 || !limited.Truncated {
		t.Fatalf("limited response = body %q size %d truncated %v", limited.Body, limited.Size, limited.Truncated)
	}
	exact, err := New(Options{MaxResponseBytes: int64(len(payload))}).Do(context.Background(), httpRequest("GET", server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if string(exact.Body) != payload || exact.Truncated {
		t.Fatalf("exact response = body %q truncated %v", exact.Body, exact.Truncated)
	}
	unlimited, err := New(Options{MaxResponseBytes: -1}).Do(context.Background(), httpRequest("GET", server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if string(unlimited.Body) != payload || unlimited.Truncated {
		t.Fatalf("unlimited response = body %q truncated %v", unlimited.Body, unlimited.Truncated)
	}
}

func TestBuildErrorRedactsCredentials(t *testing.T) {
	spec := httpRequest("GET", "http://user:pass@example.test/%zz?token=supersecret")
	_, err := New(Options{}).Do(context.Background(), spec)
	if err == nil {
		t.Fatal("invalid request URL succeeded")
	}
	for _, secret := range []string{"pass@", "supersecret"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("build error contains %q: %v", secret, err)
		}
	}
}

func TestAuthentication(t *testing.T) {
	type capture struct {
		header http.Header
		query  url.Values
	}
	cases := []struct {
		name              string
		auth              workspace.Auth
		wantHeader        string
		wantHeaderValue   string
		wantQueryKey      string
		wantQueryValue    string
		wantMissingHeader string
	}{
		{
			name:            "bearer",
			auth:            workspace.Auth{Type: workspace.AuthBearer, Token: workspace.SensitiveValue{Value: "token-123"}},
			wantHeader:      "Authorization",
			wantHeaderValue: "Bearer token-123",
		},
		{
			name:            "basic",
			auth:            workspace.Auth{Type: workspace.AuthBasic, Username: "Ada", Password: workspace.SensitiveValue{Value: "s3cret"}},
			wantHeader:      "Authorization",
			wantHeaderValue: "Basic " + base64.StdEncoding.EncodeToString([]byte("Ada:s3cret")),
		},
		{
			name:            "api key header",
			auth:            workspace.Auth{Type: workspace.AuthAPIKey, APIKeyName: "X-API-Key", APIKeyValue: workspace.SensitiveValue{Value: "key-123"}, APIKeyIn: workspace.APIKeyHeader},
			wantHeader:      "X-API-Key",
			wantHeaderValue: "key-123",
		},
		{
			name:              "api key query",
			auth:              workspace.Auth{Type: workspace.AuthAPIKey, APIKeyName: "api_key", APIKeyValue: workspace.SensitiveValue{Value: "key 123"}, APIKeyIn: workspace.APIKeyQuery},
			wantQueryKey:      "api_key",
			wantQueryValue:    "key 123",
			wantMissingHeader: "X-API-Key",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			captured := make(chan capture, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				captured <- capture{header: r.Header.Clone(), query: r.URL.Query()}
				_, _ = w.Write([]byte("ok"))
			}))
			t.Cleanup(server.Close)
			spec := httpRequest("GET", server.URL+"/?existing=1")
			spec.Auth = tc.auth
			if _, err := New(Options{}).Do(context.Background(), spec); err != nil {
				t.Fatal(err)
			}
			got := <-captured
			if got.query.Get("existing") != "1" {
				t.Errorf("existing query parameter was lost: %v", got.query)
			}
			if tc.wantHeader != "" {
				if value := got.header.Get(tc.wantHeader); value != tc.wantHeaderValue {
					t.Errorf("%s = %q, want %q", tc.wantHeader, value, tc.wantHeaderValue)
				}
			}
			if tc.wantQueryKey != "" {
				if value := got.query.Get(tc.wantQueryKey); value != tc.wantQueryValue {
					t.Errorf("%s = %q, want %q", tc.wantQueryKey, value, tc.wantQueryValue)
				}
			}
			if tc.wantMissingHeader != "" && got.header.Get(tc.wantMissingHeader) != "" {
				t.Errorf("%s should not be set when the API key is in the query", tc.wantMissingHeader)
			}
		})
	}
}

func TestAuthValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		auth    workspace.Auth
		wantErr error
	}{
		{
			name:    "empty bearer token",
			auth:    workspace.Auth{Type: workspace.AuthBearer},
			wantErr: ErrIncompleteAuth,
		},
		{
			name:    "unresolved secret",
			auth:    workspace.Auth{Type: workspace.AuthBearer, Token: workspace.SensitiveValue{SecretRef: "auth/req/token"}},
			wantErr: ErrUnresolvedSecret,
		},
		{
			name:    "empty basic username",
			auth:    workspace.Auth{Type: workspace.AuthBasic, Password: workspace.SensitiveValue{Value: "secret"}},
			wantErr: ErrIncompleteAuth,
		},
		{
			name:    "empty API key name",
			auth:    workspace.Auth{Type: workspace.AuthAPIKey, APIKeyValue: workspace.SensitiveValue{Value: "key"}},
			wantErr: ErrIncompleteAuth,
		},
		{
			name:    "empty API key value",
			auth:    workspace.Auth{Type: workspace.AuthAPIKey, APIKeyName: "X-API-Key"},
			wantErr: ErrIncompleteAuth,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := httpRequest("GET", "http://example.test/")
			spec.Auth = tc.auth
			if _, err := New(Options{}).Do(context.Background(), spec); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestTransportErrorRedactsQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	serverURL := server.URL
	server.Close()

	spec := httpRequest("GET", serverURL+"/?existing=1")
	spec.Auth = workspace.Auth{
		Type:        workspace.AuthAPIKey,
		APIKeyName:  "api_key",
		APIKeyValue: workspace.SensitiveValue{Value: "super-secret-token"},
		APIKeyIn:    workspace.APIKeyQuery,
	}
	_, err := New(Options{Timeout: 2 * time.Second}).Do(context.Background(), spec)
	if err == nil {
		t.Fatal("request to a closed server succeeded")
	}
	if strings.Contains(err.Error(), "super-secret-token") {
		t.Fatalf("transport error contains the API key: %v", err)
	}
	if strings.Contains(err.Error(), "existing=1") {
		t.Fatalf("transport error contains the query string: %v", err)
	}
}

func TestCookieJar(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/set":
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: "abc", Path: "/"})
			_, _ = w.Write([]byte("set"))
		case "/get":
			cookie, err := r.Cookie("sid")
			if err != nil {
				http.Error(w, "missing cookie", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(cookie.Value))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := New(Options{})
	if _, err := client.Do(context.Background(), httpRequest("GET", server.URL+"/set")); err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(context.Background(), httpRequest("GET", server.URL+"/get"))
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Body) != "abc" {
		t.Fatalf("second request body = %q, want abc", resp.Body)
	}
}

func TestRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/new":
			_, _ = w.Write([]byte("done"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := New(Options{})
	resp, err := client.Do(context.Background(), httpRequest("GET", server.URL+"/old"))
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Body) != "done" {
		t.Errorf("body = %q, want done", resp.Body)
	}
	if resp.FinalURL != server.URL+"/new" {
		t.Errorf("final URL = %q, want %s/new", resp.FinalURL, server.URL)
	}
	if len(resp.Redirects) != 1 || resp.Redirects[0] != server.URL+"/new" {
		t.Errorf("redirects = %v", resp.Redirects)
	}
}

func TestRedirectPreservesBodyOn307(t *testing.T) {
	var (
		mu     sync.Mutex
		method string
		body   string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/new", http.StatusTemporaryRedirect)
		case "/new":
			raw, _ := io.ReadAll(r.Body)
			mu.Lock()
			method = r.Method
			body = string(raw)
			mu.Unlock()
			_, _ = w.Write([]byte("ok"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	spec := httpRequest("POST", server.URL+"/old")
	spec.Body = workspace.Body{Mode: workspace.BodyJSON, Text: `{"ok":true}`}
	client := New(Options{})
	if _, err := client.Do(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if method != "POST" || body != `{"ok":true}` {
		t.Errorf("307 redirected request = %s %q, want POST body", method, body)
	}
}

func TestRedirectLimit(t *testing.T) {
	var requests int
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		http.Redirect(w, r, "/loop", http.StatusFound)
	}))
	t.Cleanup(server.Close)
	client := New(Options{})
	if _, err := client.Do(context.Background(), httpRequest("GET", server.URL+"/loop")); err == nil {
		t.Fatal("redirect loop succeeded")
	} else if !strings.Contains(err.Error(), "stopped after") {
		t.Errorf("redirect error = %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if requests > maxRedirects+1 {
		t.Errorf("server handled %d requests, want at most %d", requests, maxRedirects+1)
	}
}

func TestCancellation(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(started) })
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})
	client := New(Options{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := client.Do(ctx, httpRequest("GET", server.URL))
		errCh <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach the server")
	}
	cancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("request was not canceled")
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})
	client := New(Options{Timeout: 20 * time.Millisecond})
	done := make(chan error, 1)
	go func() {
		_, err := client.Do(context.Background(), httpRequest("GET", server.URL))
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("timeout error = %v, want context.DeadlineExceeded", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("request did not time out")
	}
}

func TestFormBody(t *testing.T) {
	var (
		mu          sync.Mutex
		contentType string
		body        string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		contentType = r.Header.Get("Content-Type")
		body = string(raw)
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)
	spec := httpRequest("POST", server.URL)
	spec.Body = workspace.Body{
		Mode: workspace.BodyForm,
		Form: []workspace.KV{
			{Enabled: true, Key: "name", Value: "Ada Lovelace"},
			{Enabled: true, Key: "tag", Value: "a&b=c"},
			{Enabled: false, Key: "off", Value: "1"},
			{Enabled: true, Key: "", Value: "skip"},
			{Enabled: true, Key: "empty", Value: ""},
		},
	}
	if _, err := New(Options{}).Do(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if contentType != "application/x-www-form-urlencoded" {
		t.Errorf("Content-Type = %q", contentType)
	}
	if body != "name=Ada+Lovelace&tag=a%26b%3Dc&empty=" {
		t.Errorf("form body = %q", body)
	}
}

func TestMultipartBody(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(filePath, []byte("file content"), 0o600); err != nil {
		t.Fatal(err)
	}
	type part struct {
		name        string
		filename    string
		contentType string
		body        string
	}
	var (
		mu          sync.Mutex
		topType     string
		parts       []part
		parseFailed string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		topType = r.Header.Get("Content-Type")
		mu.Unlock()
		reader, err := r.MultipartReader()
		if err != nil {
			mu.Lock()
			parseFailed = err.Error()
			mu.Unlock()
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var got []part
		for {
			next, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				mu.Lock()
				parseFailed = err.Error()
				mu.Unlock()
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			raw, _ := io.ReadAll(next)
			got = append(got, part{
				name:        next.FormName(),
				filename:    next.FileName(),
				contentType: next.Header.Get("Content-Type"),
				body:        string(raw),
			})
		}
		mu.Lock()
		parts = got
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)
	spec := httpRequest("POST", server.URL)
	spec.Headers = []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}}
	spec.Body = workspace.Body{
		Mode: workspace.BodyMultipart,
		Multipart: []workspace.MultipartPart{
			{Enabled: true, Name: "comment", Kind: "text", Value: "hello"},
			{Enabled: true, Name: "meta", Kind: "text", Value: `{"x":1}`, ContentType: "application/json"},
			{Enabled: true, Name: "upload", Kind: "file", FilePath: filePath, ContentType: "application/x-custom"},
			{Enabled: false, Name: "skip", Kind: "text", Value: "no"},
			{Enabled: true, Name: "", Kind: "text", Value: "skip"},
		},
	}
	resp, err := New(Options{}).Do(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	mu.Lock()
	defer mu.Unlock()
	if parseFailed != "" {
		t.Fatalf("multipart parse failed: %s", parseFailed)
	}
	if !strings.HasPrefix(topType, "multipart/form-data; boundary=") {
		t.Errorf("top Content-Type = %q, want generated multipart boundary", topType)
	}
	if len(parts) != 3 {
		t.Fatalf("parts = %+v, want 3", parts)
	}
	byName := make(map[string]part, len(parts))
	for _, p := range parts {
		byName[p.name] = p
	}
	if got := byName["comment"]; got.body != "hello" || got.contentType != "" || got.filename != "" {
		t.Errorf("comment part = %+v", got)
	}
	if got := byName["meta"]; got.body != `{"x":1}` || got.contentType != "application/json" {
		t.Errorf("meta part = %+v", got)
	}
	if got := byName["upload"]; got.body != "file content" || got.filename != "notes.txt" || got.contentType != "application/x-custom" {
		t.Errorf("upload part = %+v", got)
	}
}

func TestBinaryBody(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "payload.bin")
	content := "binary\x00data"
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var (
		mu          sync.Mutex
		contentType string
		body        string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		contentType = r.Header.Get("Content-Type")
		body = string(raw)
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)
	spec := httpRequest("POST", server.URL)
	spec.Body = workspace.Body{Mode: workspace.BodyBinary, FilePath: filePath}
	if _, err := New(Options{}).Do(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if body != content {
		t.Errorf("binary body = %q, want %q", body, content)
	}
	if contentType != "application/octet-stream" {
		t.Errorf("Content-Type = %q", contentType)
	}
}

func TestMissingBodyFiles(t *testing.T) {
	dir := t.TempDir()
	spec := httpRequest("POST", "http://example.test/")
	spec.Body = workspace.Body{Mode: workspace.BodyBinary, FilePath: filepath.Join(dir, "missing.bin")}
	if _, err := New(Options{}).Do(context.Background(), spec); err == nil {
		t.Fatal("missing binary body file succeeded")
	}

	spec.Body = workspace.Body{Mode: workspace.BodyBinary}
	if _, err := New(Options{}).Do(context.Background(), spec); err == nil {
		t.Fatal("empty binary body path succeeded")
	}

	spec.Body = workspace.Body{
		Mode: workspace.BodyMultipart,
		Multipart: []workspace.MultipartPart{
			{Enabled: true, Name: "upload", Kind: "file", FilePath: filepath.Join(dir, "missing.txt")},
		},
	}
	if _, err := New(Options{}).Do(context.Background(), spec); err == nil {
		t.Fatal("missing multipart file succeeded")
	}

	spec.Body = workspace.Body{
		Mode: workspace.BodyMultipart,
		Multipart: []workspace.MultipartPart{
			{Enabled: true, Name: "upload", Kind: "file", FilePath: dir},
		},
	}
	if _, err := New(Options{}).Do(context.Background(), spec); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("directory as multipart file error = %v", err)
	}

	spec.Body = workspace.Body{
		Mode: workspace.BodyMultipart,
		Multipart: []workspace.MultipartPart{
			{Enabled: true, Name: "upload", Kind: "file"},
		},
	}
	if _, err := New(Options{}).Do(context.Background(), spec); err == nil {
		t.Fatal("empty multipart file path succeeded")
	}
}

func TestHTTPStatusIsNotAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	resp, err := New(Options{}).Do(context.Background(), httpRequest("GET", server.URL))
	if err != nil {
		t.Fatalf("Do returned an error for HTTP 500: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
	if string(resp.Body) != "nope\n" {
		t.Errorf("body = %q", resp.Body)
	}
}

func TestRejectsUnsupportedInputs(t *testing.T) {
	cases := []struct {
		name    string
		spec    workspace.Request
		wantErr error
	}{
		{
			name:    "websocket",
			spec:    workspace.Request{Kind: workspace.KindWebSocket, Method: "GET", URL: "http://example.test/"},
			wantErr: ErrNotHTTP,
		},
		{
			name:    "body",
			spec:    workspace.Request{Kind: workspace.KindHTTP, Method: "POST", URL: "http://example.test/", Body: workspace.Body{Mode: workspace.BodyMode("unknown")}},
			wantErr: ErrUnsupportedBody,
		},
		{
			name:    "auth",
			spec:    workspace.Request{Kind: workspace.KindHTTP, Method: "GET", URL: "http://example.test/", Auth: workspace.Auth{Type: workspace.AuthType("unknown")}},
			wantErr: ErrUnsupportedAuth,
		},
		{
			name:    "missing path parameter",
			spec:    workspace.Request{Kind: workspace.KindHTTP, Method: "GET", URL: "http://example.test/users/{id}"},
			wantErr: ErrMissingPathParam,
		},
		{
			name: "unsupported scheme",
			spec: workspace.Request{Kind: workspace.KindHTTP, Method: "GET", URL: "ftp://example.test/"},
		},
		{
			name: "empty URL",
			spec: workspace.Request{Kind: workspace.KindHTTP, Method: "GET"},
		},
		{
			name: "invalid URL",
			spec: workspace.Request{Kind: workspace.KindHTTP, Method: "GET", URL: "http://[::1"},
		},
	}
	client := New(Options{})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := client.Do(context.Background(), tc.spec)
			if err == nil {
				t.Fatal("Do succeeded, want an error")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestHTTPSRequest(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("secure"))
	}))
	t.Cleanup(server.Close)

	client := New(Options{Transport: server.Client().Transport})
	resp, err := client.Do(context.Background(), httpRequest("GET", server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Body) != "secure" {
		t.Errorf("HTTPS body = %q, want secure", resp.Body)
	}
	if resp.Duration <= 0 {
		t.Errorf("Duration = %v, want a positive value", resp.Duration)
	}
}

func TestAPIKeyHostHeader(t *testing.T) {
	var (
		mu      sync.Mutex
		gotHost string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotHost = r.Host
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	spec := httpRequest("GET", server.URL)
	spec.Auth = workspace.Auth{
		Type:        workspace.AuthAPIKey,
		APIKeyName:  "Host",
		APIKeyValue: workspace.SensitiveValue{Value: "api.example.test"},
		APIKeyIn:    workspace.APIKeyHeader,
	}
	if _, err := New(Options{}).Do(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if gotHost != "api.example.test" {
		t.Errorf("Host from API key = %q, want api.example.test", gotHost)
	}
}

func TestInvalidAPIKeyLocation(t *testing.T) {
	spec := httpRequest("GET", "http://example.test/")
	spec.Auth = workspace.Auth{
		Type:        workspace.AuthAPIKey,
		APIKeyName:  "X-API-Key",
		APIKeyValue: workspace.SensitiveValue{Value: "key-123"},
		APIKeyIn:    workspace.APIKeyLocation("cookie"),
	}
	_, err := New(Options{}).Do(context.Background(), spec)
	if err == nil {
		t.Fatal("invalid API key location succeeded")
	}
	if !strings.Contains(err.Error(), `invalid API key location "cookie"`) {
		t.Errorf("error = %v, want invalid API key location", err)
	}
}

func TestClientDefaults(t *testing.T) {
	client := New(Options{})
	if client.timeout != DefaultTimeout {
		t.Errorf("timeout = %v, want %v", client.timeout, DefaultTimeout)
	}
	if client.maxResponseBytes != DefaultMaxResponseBytes {
		t.Errorf("maxResponseBytes = %d, want %d", client.maxResponseBytes, DefaultMaxResponseBytes)
	}
	if client.Jar() == nil {
		t.Error("Jar() = nil, want an auto-created cookie jar")
	}

	disabled := New(Options{Timeout: -1, MaxResponseBytes: -1})
	if disabled.timeout != -1 {
		t.Errorf("disabled timeout = %v, want -1", disabled.timeout)
	}
	if disabled.maxResponseBytes != -1 {
		t.Errorf("disabled maxResponseBytes = %d, want -1", disabled.maxResponseBytes)
	}
}

func TestMultipartFileContentTypeInference(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "payload.json")
	if err := os.WriteFile(filePath, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var (
		mu          sync.Mutex
		contentType string
		body        string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("upload")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()
		raw, _ := io.ReadAll(file)
		mu.Lock()
		contentType = header.Header.Get("Content-Type")
		body = string(raw)
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	spec := httpRequest("POST", server.URL)
	spec.Body = workspace.Body{
		Mode: workspace.BodyMultipart,
		Multipart: []workspace.MultipartPart{
			{Enabled: true, Name: "upload", Kind: "file", FilePath: filePath},
		},
	}
	if _, err := New(Options{}).Do(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if contentType != "application/json" {
		t.Errorf("inferred Content-Type = %q, want application/json", contentType)
	}
	if body != `{"a":1}` {
		t.Errorf("upload body = %q", body)
	}
}

func TestDoStream(t *testing.T) {
	firstReceived := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Reply", "yes")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("one"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		<-firstReceived
		_, _ = w.Write([]byte("two"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)

	var (
		mu     sync.Mutex
		meta   StreamMeta
		chunks []string
	)
	resp, err := New(Options{}).DoStream(
		context.Background(),
		httpRequest("GET", server.URL),
		func(m StreamMeta) {
			mu.Lock()
			meta = m
			mu.Unlock()
		},
		func(chunk []byte) error {
			text := string(chunk)
			mu.Lock()
			chunks = append(chunks, text)
			mu.Unlock()
			if text == "one" {
				once.Do(func() { close(firstReceived) })
			}
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(chunks) < 2 {
		t.Fatalf("chunks = %v, want at least two reads", chunks)
	}
	if got := strings.Join(chunks, ""); got != "onetwo" {
		t.Errorf("streamed body = %q, want onetwo", got)
	}
	if meta.StatusCode != http.StatusOK || meta.Headers.Get("X-Reply") != "yes" || meta.FinalURL != server.URL {
		t.Errorf("stream meta = %+v", meta)
	}
	if string(resp.Body) != "onetwo" || resp.Size != 6 {
		t.Errorf("final response = body %q size %d", resp.Body, resp.Size)
	}
}

func TestDoStreamTruncation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("abcdef"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)

	var streamed strings.Builder
	resp, err := New(Options{MaxResponseBytes: 4}).DoStream(
		context.Background(),
		httpRequest("GET", server.URL),
		nil,
		func(chunk []byte) error {
			_, _ = streamed.Write(chunk)
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if streamed.String() != "abcd" {
		t.Errorf("streamed body = %q, want abcd", streamed.String())
	}
	if string(resp.Body) != "abcd" || !resp.Truncated {
		t.Errorf("final response = body %q truncated %v", resp.Body, resp.Truncated)
	}
}

func TestDoStreamCancellation(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("first"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := New(Options{}).DoStream(ctx, httpRequest("GET", server.URL), nil, func(chunk []byte) error {
			cancel()
			return nil
		})
		errCh <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("streaming request did not reach the server")
	}
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("streaming request was not canceled")
	}
}

func TestDoStreamChunkError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("data"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)

	stop := errors.New("stop streaming")
	_, err := New(Options{}).DoStream(
		context.Background(),
		httpRequest("GET", server.URL),
		nil,
		func(chunk []byte) error { return stop },
	)
	if !errors.Is(err, stop) {
		t.Fatalf("chunk error = %v, want %v", err, stop)
	}
}

func TestNoCacheHeaders(t *testing.T) {
	var headers http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client := New(Options{NoCacheHeaders: true})
	resp, err := client.Do(context.Background(), httpRequest("GET", server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if got := headers.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := headers.Get("Pragma"); got != "no-cache" {
		t.Errorf("Pragma = %q", got)
	}
}

func TestFollowRedirectsCanBeDisabled(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("target"))
	}))
	t.Cleanup(target.Close)
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	t.Cleanup(source.Close)

	follow := true
	client := New(Options{FollowRedirects: &follow})
	resp, err := client.Do(context.Background(), httpRequest("GET", source.URL))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || string(resp.Body) != "target" {
		t.Fatalf("followed response = %d %q", resp.StatusCode, resp.Body)
	}

	follow = false
	client = New(Options{FollowRedirects: &follow})
	resp, err = client.Do(context.Background(), httpRequest("GET", source.URL))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want 302", resp.StatusCode)
	}
}
