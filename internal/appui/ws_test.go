package appui

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/egoist/mygo/ui"
)

type wsTestObserved struct {
	authorization     string
	requestedProtocol string
	selectedProtocol  string
}

type wsTestFrame struct {
	binary bool
	data   []byte
}

func startWSAppServer(t *testing.T) (*httptest.Server, <-chan wsTestObserved, <-chan wsTestFrame) {
	t.Helper()
	observed := make(chan wsTestObserved, 1)
	frames := make(chan wsTestFrame, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"json"}})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		observed <- wsTestObserved{
			authorization:     r.Header.Get("Authorization"),
			requestedProtocol: r.Header.Get("Sec-WebSocket-Protocol"),
			selectedProtocol:  conn.Subprotocol(),
		}
		for {
			kind, data, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			frames <- wsTestFrame{binary: kind == websocket.MessageBinary, data: append([]byte(nil), data...)}
			if err := conn.Write(r.Context(), kind, data); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	return server, observed, frames
}

func chooseWSMessageType(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "消息类型")
	if !ok {
		t.Fatal("message type select not found")
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	if err := tt.Click(want); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func typeWSComposer(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("composer field %q not found", label)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Type(value)
	tt.Frame()
}

func TestWebSocketSessionUI(t *testing.T) {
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
	gotHandshake := <-observed
	if gotHandshake.authorization != "Bearer demo-token" ||
		gotHandshake.requestedProtocol != "json" ||
		gotHandshake.selectedProtocol != "json" {
		t.Fatalf("handshake = %+v", gotHandshake)
	}

	chooseWSMessageType(t, tt, "二进制")
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if got := wsReq.wsError.Peek(); got != "请输入二进制文件路径" {
		t.Fatalf("empty binary path error = %q", got)
	}
	if len(wsReq.messages.Peek()) != 0 {
		t.Fatalf("messages after empty binary send = %d", len(wsReq.messages.Peek()))
	}

	chooseWSMessageType(t, tt, "文本")
	typeWSComposer(t, tt, "消息内容", "hello websocket")
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "text message echoed", func() bool {
		return len(wsReq.messages.Peek()) == 2
	})
	firstFrame := <-frames
	if firstFrame.binary || string(firstFrame.data) != "hello websocket" {
		t.Fatalf("first server frame = %+v", firstFrame)
	}
	messages := wsReq.messages.Peek()
	if messages[0].direction != wsSent || messages[1].direction != wsReceived {
		t.Fatalf("text message directions = %+v, %+v", messages[0], messages[1])
	}
	if messages[0].content != "hello websocket" || messages[1].content != "hello websocket" {
		t.Fatalf("text message contents = %q, %q", messages[0].content, messages[1].content)
	}

	payload := []byte{0x00, 0x01, 'A', 0xff}
	path := filepath.Join(t.TempDir(), "payload.bin")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	chooseWSMessageType(t, tt, "二进制")
	if _, ok := tt.AccessByRole(ui.RoleTextField, "二进制文件路径"); !ok {
		t.Fatal("binary path field is not shown")
	}
	wsReq.wsBinaryPath.Set(path)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTextField, "二进制文件路径"); !ok || info.Value != path {
		t.Fatalf("binary path field = %+v", info)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "binary message echoed", func() bool {
		return len(wsReq.messages.Peek()) == 4
	})
	binaryFrame := <-frames
	if !binaryFrame.binary || !bytes.Equal(binaryFrame.data, payload) {
		t.Fatalf("second server frame = %+v", binaryFrame)
	}
	messages = wsReq.messages.Peek()
	if messages[2].direction != wsSent || messages[3].direction != wsReceived {
		t.Fatalf("binary message directions = %+v, %+v", messages[2], messages[3])
	}
	if messages[2].kind != "二进制" || messages[3].kind != "二进制" || messages[2].size != len(payload) {
		t.Fatalf("binary messages = %+v, %+v", messages[2], messages[3])
	}
	if messages[2].content != hexPreview(string(payload)) || messages[3].content != hexPreview(string(payload)) {
		t.Fatalf("binary previews = %q, %q", messages[2].content, messages[3].content)
	}
	if !tt.HasText("4 条") {
		t.Fatal("message count is not shown")
	}

	if err := tt.Click("断开"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := wsReq.wsState.Peek(); got != wsDisconnected {
		t.Fatalf("state after disconnect = %q", got)
	}
	if got := wsReq.wsCloseCode.Peek(); got != 1000 {
		t.Fatalf("close code after disconnect = %d", got)
	}
	if got := wsReq.wsCloseReason.Peek(); got != "客户端断开" {
		t.Fatalf("close reason after disconnect = %q", got)
	}
	if !tt.HasText("已断开（1000 客户端断开）") {
		t.Fatal("disconnect status is not shown")
	}
}

func TestWebSocketServerCloseInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"json"}})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		_ = conn.Write(r.Context(), websocket.MessageText, []byte("bye"))
		_ = conn.Close(websocket.StatusGoingAway, "restart")
	}))
	t.Cleanup(server.Close)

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
	waitForUI(t, tt, "server close info", func() bool {
		return wsReq.wsState.Peek() == wsDisconnected && wsReq.wsCloseCode.Peek() == 1001
	})
	if got := wsReq.wsCloseReason.Peek(); got != "restart" {
		t.Fatalf("close reason = %q", got)
	}
	messages := wsReq.messages.Peek()
	if len(messages) != 1 || messages[0].content != "bye" || messages[0].direction != wsReceived {
		t.Fatalf("messages before close = %+v", messages)
	}
	if !tt.HasText("已断开（1001 restart）") {
		t.Fatal("server close status is not shown")
	}
}

func TestWebSocketEnvironmentInterpolation(t *testing.T) {
	server, observed, _ := startWSAppServer(t)
	app, tt := newTestApp(t)
	env := app.activeEnvironment()
	addRuntimeEnvironmentVariable(env, "wsHost", strings.TrimPrefix(server.URL, "http://"))
	addRuntimeEnvironmentVariable(env, "token", "env-token")
	addRuntimeEnvironmentVariable(env, "proto", "json")

	wsReq := app.requests[testWSID]
	wsReq.url.Set("ws://{{wsHost}}/socket")
	wsReq.subprotocol.Set("{{proto}}")
	for _, row := range wsReq.headers.rows.Peek() {
		if row.key.Peek() == "Authorization" {
			row.value.Set("Bearer {{token}}")
		}
	}
	tt.Frame()
	if err := tt.Click("WebSocket 连接"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("连接"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "environment WebSocket", func() bool {
		return wsReq.wsState.Peek() == wsConnected
	})
	got := <-observed
	if got.authorization != "Bearer env-token" || got.requestedProtocol != "json" || got.selectedProtocol != "json" {
		t.Fatalf("resolved handshake = %+v", got)
	}
	if err := tt.Click("断开"); err != nil {
		t.Fatal(err)
	}
}

func TestWebSocketCancelWhileConnecting(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })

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
	waitForUI(t, tt, "WebSocket connecting", func() bool {
		return wsReq.wsState.Peek() == wsConnecting
	})
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := wsReq.wsState.Peek(); got != wsDisconnected {
		t.Fatalf("state after cancel = %q", got)
	}
	if got := wsReq.wsError.Peek(); got != "" {
		t.Fatalf("error after cancel = %q", got)
	}
	if !tt.HasText("未连接") {
		t.Fatal("cancelled connection did not return to the disconnected status")
	}
}

func TestWebSocketConnectionError(t *testing.T) {
	app, tt := newTestApp(t)
	wsReq := app.requests[testWSID]
	wsReq.url.Set("http://example.test/socket")
	tt.Frame()
	if err := tt.Click("WebSocket 连接"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("连接"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "invalid WebSocket URL", func() bool {
		return wsReq.wsState.Peek() == wsDisconnected && wsReq.wsError.Peek() != ""
	})
	if got := wsReq.wsError.Peek(); got != "连接失败：WebSocket 地址必须使用 ws:// 或 wss://，并包含主机名" {
		t.Fatalf("connection error = %q", got)
	}
	if !tt.HasText("连接失败：WebSocket 地址必须使用 ws:// 或 wss://，并包含主机名") {
		t.Fatal("connection error is not shown")
	}
}
