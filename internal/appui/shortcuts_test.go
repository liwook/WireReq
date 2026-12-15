package appui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSidebarAndImportShortcuts(t *testing.T) {
	app, tt := newTestApp(t)
	app.sidebarTab.Set(sidebarHistory)
	tt.Frame()

	tt.Key(ui.Cmd, ui.Key1)
	if app.sidebarTab.Peek() != sidebarCollections {
		t.Error("Ctrl/Cmd+1 did not switch to the collections sidebar")
	}
	tt.Key(ui.Cmd, ui.Key2)
	if app.sidebarTab.Peek() != sidebarHistory {
		t.Error("Ctrl/Cmd+2 did not switch to the history sidebar")
	}
	tt.Key(ui.Cmd, ui.Key3)
	if !app.envManagerOpen.Peek() {
		t.Fatal("Ctrl/Cmd+3 did not open the environment manager")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if app.envManagerOpen.Peek() {
		t.Fatal("environment manager did not close")
	}
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyI)
	if !app.importOpen.Peek() {
		t.Fatal("Ctrl/Cmd+I did not open the import dialog")
	}
	before := len(app.httpTabs.Peek())
	tt.Key(ui.Cmd, ui.KeyN)
	if got := len(app.httpTabs.Peek()); got != before {
		t.Errorf("new request shortcut fired while the import dialog was open: tabs %d -> %d", before, got)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func TestNewRequestShortcut(t *testing.T) {
	app, tt := newTestApp(t)
	before := len(app.httpTabs.Peek())
	tt.Key(ui.Cmd, ui.KeyN)
	if got := len(app.httpTabs.Peek()); got != before+1 {
		t.Fatalf("tabs = %d, want %d after Ctrl/Cmd+N", got, before+1)
	}
	if req := app.httpActive.Peek(); req == nil || req.kind != modeHTTP {
		t.Fatal("Ctrl/Cmd+N did not activate the new HTTP request")
	}
}

func TestSendShortcut(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]

	reached := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		select {
		case reached <- struct{}{}:
		default:
		}
		<-release
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		server.Close()
	})

	login.url.Set(server.URL + "/v1/login")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)

	select {
	case <-reached:
	case <-time.After(2 * time.Second):
		t.Fatal("Ctrl/Cmd+Enter did not send the request")
	}
	tt.Frame()
	if !login.sending.Peek() {
		t.Error("request is not marked as sending")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if login.sending.Peek() {
		t.Error("request is still sending after cancel")
	}
	if got := login.sendErr.Peek(); got != "请求已取消" {
		t.Errorf("send error = %q, want 请求已取消", got)
	}
}

func TestCancelRequestShortcut(t *testing.T) {
	for name, press := range map[string]func(tt *ui.Tester){
		"Escape":      func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) },
		"Ctrl+Period": func(tt *ui.Tester) { tt.Key(ui.Cmd, ui.KeyPeriod) },
	} {
		t.Run(name, func(t *testing.T) {
			app, tt := newTestApp(t)
			login := app.requests[testLoginID]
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

			login.url.Set(server.URL + "/slow")
			tt.Frame()
			if err := tt.Click("发送"); err != nil {
				t.Fatal(err)
			}
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("request did not reach the server")
			}
			tt.Frame()
			press(tt)
			if login.sending.Peek() {
				t.Error("request is still sending after shortcut cancel")
			}
			if got := login.sendErr.Peek(); got != "请求已取消" {
				t.Errorf("send error = %q, want 请求已取消", got)
			}
		})
	}
}

func TestWebSocketSendShortcut(t *testing.T) {
	server, observed, frames := startWSAppServer(t)
	app, tt := newTestApp(t)
	wsReq := app.requests[testWSID]
	wsReq.url.Set("ws" + server.URL[4:] + "/notifications")
	tt.Frame()
	if err := tt.Click("WebSocket 连接"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("连接"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "WebSocket connected", func() bool {
		return wsReq.wsState.Peek() == wsConnected
	})
	<-observed
	typeWSComposer(t, tt, "消息内容", "ping")
	tt.Key(ui.Cmd, ui.KeyEnter)
	select {
	case frame := <-frames:
		if string(frame.data) != "ping" {
			t.Errorf("frame = %q, want ping", frame.data)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Ctrl/Cmd+Enter did not send the WebSocket message")
	}
}
