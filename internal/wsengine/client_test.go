package wsengine

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/liwook/WireReq/internal/workspace"
)

type handshake struct {
	header            http.Header
	host              string
	requestedProtocol string
	selectedProtocol  string
}

func websocketServer(t *testing.T) (*httptest.Server, <-chan handshake) {
	t.Helper()
	observed := make(chan handshake, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hs := handshake{
			header:            r.Header.Clone(),
			host:              r.Host,
			requestedProtocol: r.Header.Get("Sec-WebSocket-Protocol"),
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"json", "chat"}})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		hs.selectedProtocol = conn.Subprotocol()
		observed <- hs
		_, _, _ = conn.Read(r.Context())
	}))
	t.Cleanup(server.Close)
	return server, observed
}

func webSocketURL(serverURL string) string {
	return "ws" + strings.TrimPrefix(serverURL, "http")
}

func TestDialHandshakeHeadersAndSubprotocol(t *testing.T) {
	server, observed := websocketServer(t)
	spec := workspace.Request{
		Kind:        workspace.KindWebSocket,
		URL:         webSocketURL(server.URL) + "/socket",
		Subprotocol: "json, chat",
		Headers: []workspace.KV{
			{Enabled: true, Key: "Authorization", Value: "Bearer test-token"},
			{Enabled: true, Key: "X-Test", Value: "yes"},
			{Enabled: true, Key: "Host", Value: "override.example"},
			{Enabled: false, Key: "X-Disabled", Value: "no"},
		},
	}
	conn, err := New(Options{}).Dial(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	got := <-observed
	if value := got.header.Get("Authorization"); value != "Bearer test-token" {
		t.Errorf("Authorization = %q", value)
	}
	if value := got.header.Get("X-Test"); value != "yes" {
		t.Errorf("X-Test = %q", value)
	}
	if value := got.header.Get("X-Disabled"); value != "" {
		t.Errorf("disabled header was sent: %q", value)
	}
	if got.host != "override.example" {
		t.Errorf("Host = %q, want override.example", got.host)
	}
	if got.requestedProtocol != "json,chat" {
		t.Errorf("requested subprotocols = %q", got.requestedProtocol)
	}
	if got.selectedProtocol != "json" || conn.Subprotocol() != "json" {
		t.Errorf("selected subprotocol = %q, want json", got.selectedProtocol)
	}
	if err := conn.Close(1000, "done"); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func TestDialWSS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		_, _, _ = conn.Read(r.Context())
	}))
	t.Cleanup(server.Close)

	spec := workspace.Request{
		Kind: workspace.KindWebSocket,
		URL:  "wss" + strings.TrimPrefix(server.URL, "https") + "/secure",
	}
	conn, err := New(Options{HTTPClient: server.Client()}).Dial(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	if err := conn.Close(1000, "done"); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func TestDialValidation(t *testing.T) {
	cases := []struct {
		name    string
		spec    workspace.Request
		wantErr error
	}{
		{
			name:    "non websocket",
			spec:    workspace.Request{Kind: workspace.KindHTTP, URL: "ws://example.test/"},
			wantErr: ErrNotWebSocket,
		},
		{
			name:    "empty URL",
			spec:    workspace.Request{Kind: workspace.KindWebSocket},
			wantErr: ErrEmptyURL,
		},
		{
			name:    "http URL",
			spec:    workspace.Request{Kind: workspace.KindWebSocket, URL: "http://example.test/"},
			wantErr: ErrInvalidURL,
		},
		{
			name:    "missing host",
			spec:    workspace.Request{Kind: workspace.KindWebSocket, URL: "ws:///path"},
			wantErr: ErrInvalidURL,
		},
		{
			name:    "malformed URL",
			spec:    workspace.Request{Kind: workspace.KindWebSocket, URL: "ws://[::1"},
			wantErr: ErrInvalidURL,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(Options{}).Dial(context.Background(), tc.spec); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
