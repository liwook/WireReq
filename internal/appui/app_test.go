package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func newTestApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	app := New()
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	return app, tt
}

func TestInitialLayout(t *testing.T) {
	app, tt := newTestApp(t)
	if app.mode.Peek() != modeHTTP {
		t.Fatalf("mode = %d, want HTTP", app.mode.Peek())
	}
	if app.httpSelected.Peek() != 0 {
		t.Fatalf("http tab = %d, want 0", app.httpSelected.Peek())
	}
	if got := app.treeSelected.Peek(); got != "req-login" {
		t.Fatalf("tree selection = %q, want req-login", got)
	}
	for _, want := range []string{"WireReq", "登录成功", "200 OK", "状态变体"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in initial view", want)
		}
	}
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("signals read once outside bindings: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
}

func TestModeSwitchUsesIndependentWebSocketView(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("WS 模式"); err != nil {
		t.Fatal(err)
	}
	if app.mode.Peek() != modeWS {
		t.Fatalf("mode = %d, want WS", app.mode.Peek())
	}
	if got := app.treeSelected.Peek(); got != "req-ws-notify" {
		t.Errorf("tree selection = %q, want req-ws-notify", got)
	}
	for _, want := range []string{"消息流", "示例会话", "WebSocket 连接"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in WebSocket mode", want)
		}
	}
	if tt.HasText("状态变体") {
		t.Error("HTTP status-variant panel is still visible in WebSocket mode")
	}

	if err := tt.Click("HTTP 模式"); err != nil {
		t.Fatal(err)
	}
	if app.mode.Peek() != modeHTTP {
		t.Fatalf("mode = %d, want HTTP", app.mode.Peek())
	}
	if !tt.HasText("状态变体") {
		t.Error("HTTP status-variant panel did not come back")
	}
	if got := app.treeSelected.Peek(); got != "req-login" {
		t.Errorf("tree selection = %q, want req-login", got)
	}
}

func TestTreeWebSocketRequestSwitchesMode(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("WebSocket 连接"); err != nil {
		t.Fatal(err)
	}
	if app.mode.Peek() != modeWS {
		t.Fatalf("mode = %d, want WS", app.mode.Peek())
	}
	if got := app.wsActive.Peek(); got == nil || got.id != "req-ws-notify" {
		t.Fatalf("active tab = %+v, want req-ws-notify", got)
	}
	if !tt.HasText("消息流") {
		t.Error("WebSocket view is not shown after opening the tree request")
	}
}

func TestOpenRequestFromTree(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("获取用户"); err != nil {
		t.Fatal(err)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != "req-user" {
		t.Fatalf("active tab = %+v, want req-user", got)
	}
	if got := len(app.httpTabs.Peek()); got != 4 {
		t.Errorf("open tabs = %d, want 4", got)
	}
	if !tt.HasText("用户信息") {
		t.Error("response of the opened request is not shown")
	}
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("signals read once outside bindings: %v", got)
	}
}

func TestSelectSavedResponseVariant(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("用户名或密码错误"); err != nil {
		t.Fatal(err)
	}
	login := app.requests["req-login"]
	if got := login.selected.Peek(); got == nil || got.status != 401 {
		t.Fatalf("selected variant = %+v, want status 401", got)
	}
	if _, ok := tt.AccessNamed("401 Unauthorized"); !ok {
		t.Error("response status did not follow the chosen variant")
	}
	if _, ok := tt.AccessNamed("200 OK"); ok {
		t.Error("old response status is still visible after choosing another variant")
	}
}

func TestNewScratchRequest(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	list := app.httpTabs.Peek()
	if len(list) != 4 {
		t.Fatalf("open tabs = %d, want 4", len(list))
	}
	active := app.httpActive.Peek()
	if active == nil || active.name != "未命名请求" {
		t.Fatalf("active tab = %+v, want a scratch request", active)
	}
	if !tt.HasText("未命名请求") {
		t.Error("new tab title is not shown")
	}
	if !tt.HasText("还没有响应变体") {
		t.Error("empty variants state is not shown for a new request")
	}
	if got := app.treeSelected.Peek(); got != "" {
		t.Errorf("tree selection = %q, want cleared", got)
	}
}

func TestSearchFiltersTree(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("订单")
	if got := app.query.Peek(); got != "订单" {
		t.Fatalf("query = %q, want 订单", got)
	}
	if tt.HasText("没有匹配的请求") {
		t.Error("empty search state is shown for a matching query")
	}
	tt.Type("-no-such")
	tt.Frame()
	if !tt.HasText("没有匹配的请求") {
		t.Error("empty search state is not shown")
	}
	if got := len(app.filteredTree.Peek()); got != 0 {
		t.Errorf("filtered tree has %d roots, want 0", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if got := app.query.Peek(); got != "" {
		t.Errorf("query = %q, want cleared by Escape", got)
	}
	if tt.HasText("没有匹配的请求") {
		t.Error("empty search state is still shown after clearing the query")
	}
}

func TestHistoryTabOpensRequest(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("历史"); err != nil {
		t.Fatal(err)
	}
	if got := app.sidebarTab.Peek(); got != sidebarHistory {
		t.Fatalf("sidebar tab = %d, want history", got)
	}
	if !tt.HasText("14:31:40") {
		t.Error("demo history is not shown")
	}
	if err := tt.Click("GET 获取用户 200"); err != nil {
		t.Fatal(err)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != "req-user" {
		t.Fatalf("active tab = %+v, want req-user", got)
	}
}

func TestCloseActiveTab(t *testing.T) {
	app, tt := newTestApp(t)
	tab, ok := tt.AccessByRole(ui.RoleTab, "登录")
	if !ok {
		t.Fatal("login tab not found")
	}
	tt.ClickAt(ui.Point{
		X: tab.Bounds.X + tab.Bounds.W - 17,
		Y: tab.Bounds.Y + tab.Bounds.H/2,
	})
	if got := len(app.httpTabs.Peek()); got != 2 {
		t.Fatalf("open tabs = %d, want 2 after closing the active tab", got)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != "req-captcha" {
		t.Fatalf("active tab = %+v, want req-captcha", got)
	}
	if got := app.treeSelected.Peek(); got != "req-captcha" {
		t.Errorf("tree selection = %q, want req-captcha", got)
	}
}

func closeTabByButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	tab, ok := tt.AccessByRole(ui.RoleTab, name)
	if !ok {
		t.Fatalf("tab %q not found", name)
	}
	tt.ClickAt(ui.Point{
		X: tab.Bounds.X + tab.Bounds.W - 17,
		Y: tab.Bounds.Y + tab.Bounds.H/2,
	})
}

func TestCloseAllTabsAndReopenFromTree(t *testing.T) {
	app, tt := newTestApp(t)
	for _, name := range []string{"登录", "获取验证码", "订单列表"} {
		closeTabByButton(t, tt, name)
	}
	if got := app.httpActive.Peek(); got != nil {
		t.Fatalf("active tab = %+v, want nil", got)
	}
	if !tt.HasText("还没有打开的请求") {
		t.Error("empty workbench state is not shown")
	}
	if got := app.treeSelected.Peek(); got != "" {
		t.Errorf("tree selection = %q, want cleared", got)
	}
	if err := tt.Click("登录"); err != nil {
		t.Fatal(err)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != "req-login" {
		t.Fatalf("active tab = %+v, want reopened req-login", got)
	}
}

func TestRequestSectionTabs(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests["req-login"]
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}
	if got := login.section.Peek(); got != 2 {
		t.Fatalf("section = %d, want body", got)
	}
	if !tt.HasText("Body 类型") {
		t.Error("body panel is not shown")
	}
	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	if got := login.authType.Peek(); got != authNone {
		t.Errorf("auth type = %q, want %q", got, authNone)
	}
	if !tt.HasText("鉴权类型") {
		t.Error("auth panel is not shown")
	}
}

func TestWebSocketHeadersTab(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("WS 模式"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Headers"); err != nil {
		t.Fatal(err)
	}
	ws := app.requests["req-ws-notify"]
	if got := ws.wsSection.Peek(); got != 1 {
		t.Fatalf("ws section = %d, want headers", got)
	}
	if !tt.HasText("子协议") {
		t.Error("WebSocket header panel is not shown")
	}
}

func TestAddKVRow(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests["req-login"]
	before := len(login.params.rows.Peek())
	if err := tt.Click("添加一行"); err != nil {
		t.Fatal(err)
	}
	if got := len(login.params.rows.Peek()); got != before+1 {
		t.Errorf("param rows = %d, want %d", got, before+1)
	}
}
