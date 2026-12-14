package wsengine

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coder/websocket"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestMessageIO(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		for {
			kind, data, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			if err := conn.Write(r.Context(), kind, data); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)

	conn, err := New(Options{}).Dial(context.Background(), workspace.Request{
		Kind: workspace.KindWebSocket,
		URL:  webSocketURL(server.URL),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })

	ctx := context.Background()
	if err := conn.SendText(ctx, "hello websocket"); err != nil {
		t.Fatal(err)
	}
	message, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if message.Binary || string(message.Data) != "hello websocket" {
		t.Fatalf("text message = %+v", message)
	}

	payload := []byte{0x00, 0x01, 0xff, 0x10}
	if err := conn.SendBinary(ctx, payload); err != nil {
		t.Fatal(err)
	}
	message, err = conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !message.Binary || !bytes.Equal(message.Data, payload) {
		t.Fatalf("binary message = %+v, want %v", message, payload)
	}
	if err := conn.Close(1000, "done"); err != nil {
		t.Fatal(err)
	}
}

func TestCloseInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		_ = conn.Write(r.Context(), websocket.MessageText, []byte("closing"))
		_ = conn.Close(websocket.StatusGoingAway, "restart")
	}))
	t.Cleanup(server.Close)

	conn, err := New(Options{}).Dial(context.Background(), workspace.Request{
		Kind: workspace.KindWebSocket,
		URL:  webSocketURL(server.URL),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })

	message, err := conn.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(message.Data) != "closing" {
		t.Fatalf("message = %q", message.Data)
	}
	_, err = conn.Read(context.Background())
	if err == nil {
		t.Fatal("read after close succeeded")
	}
	code, reason, ok := CloseInfo(err)
	if !ok || code != int(websocket.StatusGoingAway) || reason != "restart" {
		t.Fatalf("close info = %d, %q, %v (error: %v)", code, reason, ok, err)
	}
	if _, _, ok := CloseInfo(errors.New("not a close")); ok {
		t.Fatal("non-close error reported close information")
	}
}

func TestMessageLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		_ = conn.Write(r.Context(), websocket.MessageText, bytes.Repeat([]byte("x"), 32))
		_, _, _ = conn.Read(r.Context())
	}))
	t.Cleanup(server.Close)

	conn, err := New(Options{MaxMessageBytes: 8}).Dial(context.Background(), workspace.Request{
		Kind: workspace.KindWebSocket,
		URL:  webSocketURL(server.URL),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })

	if _, err := conn.Read(context.Background()); !errors.Is(err, ErrMessageTooBig) {
		t.Fatalf("read error = %v, want ErrMessageTooBig", err)
	}
}

func TestReadCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		_, _, _ = conn.Read(r.Context())
	}))
	t.Cleanup(server.Close)

	conn, err := New(Options{}).Dial(context.Background(), workspace.Request{
		Kind: workspace.KindWebSocket,
		URL:  webSocketURL(server.URL),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := conn.Read(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("read error = %v, want context.Canceled", err)
	}
}
