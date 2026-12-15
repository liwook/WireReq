package appui

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestUIStreamingRawResponse(t *testing.T) {
	firstReceived := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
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

	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
	req.url.Set(server.URL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}

	waitForUI(t, tt, "first stream chunk", func() bool {
		live := req.live.Peek()
		return live != nil && live.ed != nil && live.ed.Buffer.String() == "one"
	})
	close(firstReceived)
	waitForUI(t, tt, "final stream response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil && req.live.Peek().body == "onetwo"
	})

	live := req.live.Peek()
	if live == nil || live.body != "onetwo" || live.ed.Buffer.String() != "onetwo" {
		t.Fatalf("final stream live response = %+v", live)
	}
	if len(app.history.Peek()) != 1 || app.history.Peek()[0].Status != http.StatusOK {
		t.Fatalf("streaming history = %+v", app.history.Peek())
	}
}

func TestUIStreamingCancel(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startOnce.Do(func() { close(started) })
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		server.Close()
	})

	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
	req.url.Set(server.URL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("streaming request did not reach the server")
	}
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if req.sending.Peek() || req.live.Peek() != nil {
		t.Fatalf("state after cancel = sending %v live %+v", req.sending.Peek(), req.live.Peek())
	}
	if got := req.sendErr.Peek(); got != "请求已取消" {
		t.Errorf("send error = %q, want 请求已取消", got)
	}
}
