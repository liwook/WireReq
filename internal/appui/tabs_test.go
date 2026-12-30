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

func tabCenter(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTab, name)
	if !ok {
		t.Fatalf("tab %q not found", name)
	}
	return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
}

func tabOrder(list []*request) []string {
	out := make([]string, 0, len(list))
	for _, req := range list {
		out = append(out, req.name.Peek())
	}
	return out
}

func TestTabReorderMovesTabAndSelection(t *testing.T) {
	app, tt := newTestApp(t)
	before := tabOrder(app.tabs[modeHTTP].tabs.Peek())
	if len(before) < 3 {
		t.Fatalf("need at least 3 tabs, got %v", before)
	}
	first := before[0]
	target := before[2]

	app.tabs[modeHTTP].selected.Set(0)
	tt.Frame()
	from := tabCenter(t, tt, first)
	to := tabCenter(t, tt, target)
	tt.Drag(from, ui.Point{X: to.X + 4, Y: to.Y})
	tt.Frame()

	after := tabOrder(app.tabs[modeHTTP].tabs.Peek())
	moved := false
	for i, name := range after {
		if name == first {
			moved = i > 0
			break
		}
	}
	if !moved {
		t.Fatalf("tab %q did not move: before %v, after %v", first, before, after)
	}
	if got := app.tabs[modeHTTP].tabs.Peek()[app.tabs[modeHTTP].selected.Peek()].name.Peek(); got != first {
		t.Fatalf("selected tab after drag = %q, want %q", got, first)
	}
}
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
	if !app.imports.open.Peek() {
		t.Fatal("Ctrl/Cmd+I did not open the import dialog")
	}
	before := len(app.tabs[modeHTTP].tabs.Peek())
	tt.Key(ui.Cmd, ui.KeyN)
	if got := len(app.tabs[modeHTTP].tabs.Peek()); got != before {
		t.Errorf("new request shortcut fired while the import dialog was open: tabs %d -> %d", before, got)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func TestNewRequestShortcut(t *testing.T) {
	app, tt := newTestApp(t)
	before := len(app.tabs[modeHTTP].tabs.Peek())
	tt.Key(ui.Cmd, ui.KeyN)
	if got := len(app.tabs[modeHTTP].tabs.Peek()); got != before+1 {
		t.Fatalf("tabs = %d, want %d after Ctrl/Cmd+N", got, before+1)
	}
	if req := app.tabs[modeHTTP].active.Peek(); req == nil || req.kind != modeHTTP {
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
func TestShortcutsShownDirectlyInSettings(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("快捷键说明"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed")
	}
	if app.shortcutsOpen.Peek() {
		t.Fatal("shortcut dialog should not open")
	}
	for _, want := range []string{"Ctrl/Cmd + N", "新建请求", "Ctrl/Cmd + I", "导入集合"} {
		if !tt.HasText(want) {
			t.Errorf("settings shortcut page missing %q", want)
		}
	}
}
func TestWindowControlButtonsCallNativeActions(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	var minimized, toggled, closed int
	var onMaximize, onUnmaximize func()
	app.SetWindowControls(WindowControls{
		Minimize:       func() { minimized++ },
		ToggleMaximize: func() { toggled++ },
		Close:          func() { closed++ },
		IsMaximized:    func() bool { return false },
		OnMaximize:     func(fn func()) { onMaximize = fn },
		OnUnmaximize:   func(fn func()) { onUnmaximize = fn },
	})
	tt.Frame()

	if err := tt.Click("最小化"); err != nil {
		t.Fatal(err)
	}
	if minimized != 1 {
		t.Fatalf("minimize calls = %d", minimized)
	}
	if err := tt.Click("最大化"); err != nil {
		t.Fatal(err)
	}
	if toggled != 1 {
		t.Fatalf("maximize calls = %d", toggled)
	}
	onMaximize()
	tt.Frame()
	if !tt.HasText("还原") {
		t.Fatal("restore button was not shown after maximize")
	}
	if err := tt.Click("还原"); err != nil {
		t.Fatal(err)
	}
	if toggled != 2 {
		t.Fatalf("restore calls = %d", toggled)
	}
	onUnmaximize()
	tt.Frame()
	if !tt.HasText("最大化") {
		t.Fatal("maximize button was not shown after unmaximize")
	}
	if err := tt.Click("关闭窗口"); err != nil {
		t.Fatal(err)
	}
	if closed != 1 {
		t.Fatalf("close calls = %d", closed)
	}
}

func TestWindowControlsStartInRestoreStateWhenMaximized(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.SetWindowControls(WindowControls{IsMaximized: func() bool { return true }})
	tt.Frame()
	if !tt.HasText("还原") {
		t.Fatal("restore button was not shown for a maximized window")
	}
}

func TestShellInsetResetsWhenMaximized(t *testing.T) {
	app, _ := newEmptyTestApp(t)
	var onMaximize, onUnmaximize func()
	app.SetWindowControls(WindowControls{
		IsMaximized:  func() bool { return false },
		OnMaximize:   func(fn func()) { onMaximize = fn },
		OnUnmaximize: func(fn func()) { onUnmaximize = fn },
	})
	if app.shellRadius() != shellCornerRadius || app.shellPadding() != shellInset {
		t.Fatalf("normal shell = %v/%v", app.shellRadius(), app.shellPadding())
	}
	onMaximize()
	if app.shellRadius() != 0 || app.shellPadding() != 0 {
		t.Fatalf("maximized shell = %v/%v", app.shellRadius(), app.shellPadding())
	}
	onUnmaximize()
	if app.shellRadius() != shellCornerRadius || app.shellPadding() != shellInset {
		t.Fatalf("restored shell = %v/%v", app.shellRadius(), app.shellPadding())
	}
}
