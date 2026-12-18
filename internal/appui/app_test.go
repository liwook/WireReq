package appui

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestInitialLayout(t *testing.T) {
	app, tt := newTestApp(t)
	if app.mode.Peek() != modeHTTP {
		t.Fatalf("mode = %d, want HTTP", app.mode.Peek())
	}
	if app.httpSelected.Peek() != 0 {
		t.Fatalf("http tab = %d, want 0", app.httpSelected.Peek())
	}
	if got := app.treeSelected.Peek(); got != testLoginID {
		t.Fatalf("tree selection = %q, want %s", got, testLoginID)
	}
	for _, want := range []string{"WireReq", "登录成功", "200 OK", "保存当前响应"} {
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

func clickTreeRequest(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("tree item %q not found", name)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
}

func switchToWS(t *testing.T, tt *ui.Tester) {
	t.Helper()
	clickTreeRequest(t, tt, "WebSocket 连接")
}

func switchToHTTP(t *testing.T, tt *ui.Tester) {
	t.Helper()
	clickTreeRequest(t, tt, "登录")
}

func newHTTPRequest(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("新建"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("新建 HTTP 请求"); err != nil {
		t.Fatal(err)
	}
}

func TestClickTreeRowTogglesFolder(t *testing.T) {
	app, tt := newTestAppAt(t, writeTestWorkspace(t, testWorkspaceData()), false)
	if app.treeExpanded.PeekHas("folder-users") {
		t.Fatal("folder should start collapsed")
	}
	if err := tt.Click("用户模块"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.treeExpanded.PeekHas("folder-users") {
		t.Fatal("clicking the folder row did not expand it")
	}
	if err := tt.Click("用户模块"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.treeExpanded.PeekHas("folder-users") {
		t.Fatal("clicking the folder row again did not collapse it")
	}
}

func TestStartupDoesNotExpandEveryCollection(t *testing.T) {
	app, _ := newTestAppAt(t, writeTestWorkspace(t, testWorkspaceData()), false)
	if !app.treeExpanded.PeekHas("collection-sample") {
		t.Fatal("first collection should be expanded when no tab is restored")
	}
	if app.treeExpanded.PeekHas("folder-users") || app.treeExpanded.PeekHas("folder-orders") {
		t.Fatal("folders should stay collapsed on a fresh startup")
	}
}

func TestSessionRestoresTabsSelectionModeAndSection(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	login.section.Set(3)
	captcha := app.requests[testCaptchaID]
	app.httpTabs.Set([]*request{captcha, login})
	app.httpSelected.Set(1)
	app.mode.Set(modeWS)
	tt.Frame()

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.mode.Peek() != modeWS {
		t.Fatalf("restored mode = %d, want WS", reloaded.mode.Peek())
	}
	if got := len(reloaded.httpTabs.Peek()); got != 2 {
		t.Fatalf("restored http tabs = %d, want 2", got)
	}
	if got := reloaded.httpSelected.Peek(); got != 1 {
		t.Fatalf("restored selection = %d, want 1", got)
	}
	if got := reloaded.requests[testLoginID].section.Peek(); got != 3 {
		t.Fatalf("restored section = %d, want 3", got)
	}
}

func TestSessionSkipsDeletedRequests(t *testing.T) {
	app, _ := newTestApp(t)
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	ws := loaded.Workspace
	ws.Session = workspace.Session{
		Mode:         "http",
		HTTPTabs:     []workspace.SessionTab{{RequestID: testLoginID}, {RequestID: "missing"}},
		HTTPSelected: 1,
	}
	if err := app.store.Save(ws); err != nil {
		t.Fatal(err)
	}
	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reloaded.httpTabs.Peek()); got != 1 {
		t.Fatalf("restored tabs = %d, want 1 after skipping a missing request", got)
	}
	if got := reloaded.httpSelected.Peek(); got != 0 {
		t.Fatalf("clamped selection = %d, want 0", got)
	}
}

func TestModeSwitchUsesIndependentWebSocketView(t *testing.T) {
	app, tt := newTestApp(t)
	switchToWS(t, tt)
	if app.mode.Peek() != modeWS {
		t.Fatalf("mode = %d, want WS", app.mode.Peek())
	}
	if got := app.treeSelected.Peek(); got != testWSID {
		t.Errorf("tree selection = %q, want %s", got, testWSID)
	}
	for _, want := range []string{"消息流", "WebSocket 连接"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in WebSocket mode", want)
		}
	}

	switchToHTTP(t, tt)
	if app.mode.Peek() != modeHTTP {
		t.Fatalf("mode = %d, want HTTP", app.mode.Peek())
	}
	if got := app.treeSelected.Peek(); got != testLoginID {
		t.Errorf("tree selection = %q, want %s", got, testLoginID)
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
	if got := app.wsActive.Peek(); got == nil || got.id != testWSID {
		t.Fatalf("active tab = %+v, want %s", got, testWSID)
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
	if got := app.httpActive.Peek(); got == nil || got.id != testUserID {
		t.Fatalf("active tab = %+v, want %s", got, testUserID)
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
	if err := tt.Click("状态变体"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("用户名或密码错误"); err != nil {
		t.Fatal(err)
	}
	login := app.requests[testLoginID]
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

func TestNewRequest(t *testing.T) {
	app, tt := newTestApp(t)
	newHTTPRequest(t, tt)
	list := app.httpTabs.Peek()
	if len(list) != 4 {
		t.Fatalf("open tabs = %d, want 4", len(list))
	}
	active := app.httpActive.Peek()
	if active == nil || active.name.Peek() != "未命名请求" {
		t.Fatalf("active tab = %+v, want a new request", active)
	}
	if app.requests[active.id] != active {
		t.Error("new request is not part of the workspace")
	}
	if node := app.nodes[active.id]; node == nil || node.parent == nil || node.parent.id != "folder-users" {
		t.Errorf("new request parent = %+v, want folder-users", node)
	}
	if got := app.treeSelected.Peek(); got != active.id {
		t.Errorf("tree selection = %q, want new request %q", got, active.id)
	}
	if !tt.HasText("未命名请求") {
		t.Error("new tab title is not shown")
	}
	if err := tt.Click("状态变体"); err != nil {
		t.Fatal(err)
	}
	if !hasMenuItem(tt, "还没有保存的响应变体") {
		t.Errorf("empty variants state is not in the menu: %v", tt.Menu())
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

func TestHistoryTabShowsEmptyState(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("历史"); err != nil {
		t.Fatal(err)
	}
	if got := app.sidebarTab.Peek(); got != sidebarHistory {
		t.Fatalf("sidebar tab = %d, want history", got)
	}
	if !tt.HasText("还没有历史记录") {
		t.Error("empty history state is not shown")
	}
	if tt.HasText("14:31:40") {
		t.Error("old demo history is still shown")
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

func TestCloseActiveTab(t *testing.T) {
	app, tt := newTestApp(t)
	closeTabByButton(t, tt, "登录")
	if got := len(app.httpTabs.Peek()); got != 2 {
		t.Fatalf("open tabs = %d, want 2 after closing the active tab", got)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != testCaptchaID {
		t.Fatalf("active tab = %+v, want %s", got, testCaptchaID)
	}
	if got := app.treeSelected.Peek(); got != testCaptchaID {
		t.Errorf("tree selection = %q, want %s", got, testCaptchaID)
	}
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
	if got := app.httpActive.Peek(); got == nil || got.id != testLoginID {
		t.Fatalf("active tab = %+v, want reopened %s", got, testLoginID)
	}
}

func TestRequestSectionTabs(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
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
	switchToWS(t, tt)
	if err := tt.Click("Headers"); err != nil {
		t.Fatal(err)
	}
	ws := app.requests[testWSID]
	if got := ws.wsSection.Peek(); got != 1 {
		t.Fatalf("ws section = %d, want headers", got)
	}
	if !tt.HasText("子协议") {
		t.Error("WebSocket header panel is not shown")
	}
}

func TestAddKVRow(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	before := len(login.params.rows.Peek())
	if err := tt.Click("添加一行"); err != nil {
		t.Fatal(err)
	}
	if got := len(login.params.rows.Peek()); got != before+1 {
		t.Errorf("param rows = %d, want %d", got, before+1)
	}
}

func TestFirstRunCreatesDefaultWorkspace(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if got := len(app.httpTabs.Peek()); got != 0 {
		t.Errorf("http tabs = %d, want 0", got)
	}
	if got := len(app.wsTabs.Peek()); got != 0 {
		t.Errorf("ws tabs = %d, want 0", got)
	}
	res, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Found {
		t.Fatal("workspace file was not created")
	}
	if len(res.Workspace.Nodes) != 1 || res.Workspace.Nodes[0].Name != "默认集合" {
		t.Errorf("nodes = %+v", res.Workspace.Nodes)
	}
	if len(res.Workspace.Environments) != 1 || res.Workspace.Environments[0].Name != "dev" {
		t.Errorf("environments = %+v", res.Workspace.Environments)
	}
	if app.environmentName(app.env.Peek()) != "dev" {
		t.Errorf("active environment = %q", app.env.Peek())
	}
	for _, want := range []string{"默认集合", "还没有打开的请求"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in first-run view", want)
		}
	}
}

func TestNewRequestAutosavesAndReloads(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	tt.Frame()
	req := app.httpActive.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}
	id := req.id

	req.url.Set("https://example.com/api")
	req.method.Set("POST")
	req.bodyMode.Set(bodyJSON)
	tt.Frame()
	body := "{\n  \"ok\": true\n}"
	req.body.Buffer.Reset(body)
	req.pathParams.add()
	pathRow := req.pathParams.rows.Peek()[0]
	pathRow.key.Set("id")
	pathRow.value.Set("42")
	tt.Frame()

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.requests[id]
	if got == nil {
		t.Fatalf("request %q was not persisted", id)
	}
	if got.url.Peek() != "https://example.com/api" || got.method.Peek() != "POST" {
		t.Errorf("persisted request = %s %s", got.method.Peek(), got.url.Peek())
	}
	if got.bodyMode.Peek() != bodyJSON {
		t.Errorf("body mode = %q, want JSON", got.bodyMode.Peek())
	}
	if got.body.Buffer.String() != body {
		t.Errorf("body = %q, want %q", got.body.Buffer.String(), body)
	}
	pathRows := got.pathParams.rows.Peek()
	if len(pathRows) != 1 || pathRows[0].key.Peek() != "id" || pathRows[0].value.Peek() != "42" {
		t.Errorf("persisted path parameters = %+v", pathRows)
	}
	if len(reloaded.collections[0].children) != 1 {
		t.Errorf("collection children = %d, want 1", len(reloaded.collections[0].children))
	}
}

func TestEnvironmentSelectionPersists(t *testing.T) {
	app, tt := newTestApp(t)
	app.env.Set(testStagingEnvID)
	tt.Frame()

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.env.Peek(); got != testStagingEnvID {
		t.Errorf("reloaded environment = %q, want %s", got, testStagingEnvID)
	}
	if got := reloaded.environmentName(reloaded.env.Peek()); got != "staging" {
		t.Errorf("reloaded environment name = %q", got)
	}
}

func rightClickTreeItem(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("tree item %q not found", name)
	}
	tt.RightClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
}

func hasMenuItem(tt *ui.Tester, label string) bool {
	return slices.Contains(tt.Menu(), label)
}

func TestContextMenusOfferNodeActions(t *testing.T) {
	app, tt := newTestApp(t)

	rightClickTreeItem(t, tt, "示例项目")
	for _, want := range []string{"新建请求", "新建文件夹", "重命名", "删除集合"} {
		if !hasMenuItem(tt, want) {
			t.Errorf("collection menu missing %q: %v", want, tt.Menu())
		}
	}
	if hasMenuItem(tt, "移动到") {
		t.Errorf("collection menu unexpectedly offers moving: %v", tt.Menu())
	}
	tt.CloseMenu()

	// A folder can move to another collection; add one so that target exists.
	app.addCollection()
	tt.Frame()

	rightClickTreeItem(t, tt, "用户模块")
	for _, want := range []string{"新建请求", "新建子文件夹", "重命名", "移动到", "删除文件夹"} {
		if !hasMenuItem(tt, want) {
			t.Errorf("folder menu missing %q: %v", want, tt.Menu())
		}
	}
	tt.CloseMenu()

	rightClickTreeItem(t, tt, "登录")
	for _, want := range []string{"重命名", "移动到", "删除请求"} {
		if !hasMenuItem(tt, want) {
			t.Errorf("request menu missing %q: %v", want, tt.Menu())
		}
	}
	tt.CloseMenu()
}

func newCollection(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("新建"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("新建集合"); err != nil {
		t.Fatal(err)
	}
}

func TestNewCollectionFolderAndRename(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newCollection(t, tt)
	if got := len(app.collections); got != 2 {
		t.Fatalf("collections = %d, want 2", got)
	}
	collection := app.collections[1]
	if collection.nameNow() != "新集合" {
		t.Fatalf("new collection = %q", collection.nameNow())
	}
	if got := app.treeSelected.Peek(); got != collection.id {
		t.Errorf("tree selection = %q, want new collection", got)
	}

	rightClickTreeItem(t, tt, "新集合")
	if err := tt.ChooseMenuItem("新建文件夹"); err != nil {
		t.Fatal(err)
	}
	if got := len(collection.children); got != 1 {
		t.Fatalf("new collection children = %d, want 1", got)
	}
	folder := collection.children[0]
	if folder.kind != nodeFolder || folder.nameNow() != "新文件夹" {
		t.Fatalf("new folder = %+v", folder)
	}

	rightClickTreeItem(t, tt, "新文件夹")
	if err := tt.ChooseMenuItem("重命名"); err != nil {
		t.Fatal(err)
	}
	if got := app.renameTarget.Peek(); got != folder {
		t.Fatalf("rename target = %+v, want the new folder", got)
	}
	app.renameDraft.Set("接口")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if folder.nameNow() != "接口" {
		t.Errorf("folder name = %q, want 接口", folder.nameNow())
	}

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.collections) != 2 {
		t.Fatalf("reloaded collections = %d, want 2", len(reloaded.collections))
	}
	if got := reloaded.collections[1]; got.nameNow() != "新集合" || len(got.children) != 1 || got.children[0].nameNow() != "接口" {
		t.Errorf("reloaded managed tree = %+v", got)
	}
}

func TestActiveTabRevealWithManyTabs(t *testing.T) {
	app, tt := newTestApp(t)
	var lastReq *request
	for i := 0; i < 12; i++ {
		req := newEmptyRequest(modeHTTP)
		req.name.Set(fmt.Sprintf("滚动标签%02d", i))
		app.openRequest(req)
		lastReq = req
	}
	tt.Frame()
	last := -1
	for i, req := range app.httpTabs.Peek() {
		if req == lastReq {
			last = i
			break
		}
	}
	if last < 0 {
		t.Fatal("last opened tab not found")
	}
	app.httpSelected.Set(0)
	tt.Frame()
	app.httpSelected.Set(last)
	tt.Frame()
	if !tt.HasText(lastReq.name.Get()) {
		t.Fatalf("active tab %q is not visible", lastReq.name.Get())
	}
}

func TestNestedFoldersRoundTripAndMoveGuard(t *testing.T) {
	nestedRequest := workspace.Request{
		ID: "req_nested", Name: "嵌套请求", Kind: workspace.KindHTTP,
		Method: "GET", URL: "https://example.test/",
		Body: workspace.Body{Mode: workspace.BodyNone}, Auth: workspace.Auth{Type: workspace.AuthNone},
	}
	ws := workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID: "col_nested", Kind: workspace.NodeCollection, Name: "嵌套集合",
			Children: []workspace.Node{{
				ID: "folder_parent", Kind: workspace.NodeFolder, Name: "beyond项目",
				Children: []workspace.Node{{
					ID: "folder_child", Kind: workspace.NodeFolder, Name: "applet",
					Children: []workspace.Node{fixtureRequestNode(nestedRequest)},
				}},
			}},
		}},
	}
	app, tt := newTestAppAt(t, writeTestWorkspace(t, ws), false)

	collection := app.collections[0]
	if len(collection.children) != 1 || collection.children[0].nameNow() != "beyond项目" {
		t.Fatalf("collection children = %+v", collection.children)
	}
	parent := collection.children[0]
	if len(parent.children) != 1 || parent.children[0].nameNow() != "applet" {
		t.Fatalf("parent children = %+v", parent.children)
	}
	child := parent.children[0]
	if len(child.children) != 1 || child.children[0].request == nil {
		t.Fatalf("child children = %+v", child.children)
	}

	snapshot := app.snapshotWorkspace()
	if len(snapshot.Nodes) != 1 || len(snapshot.Nodes[0].Children) != 1 ||
		len(snapshot.Nodes[0].Children[0].Children) != 1 ||
		len(snapshot.Nodes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("snapshot lost nested folders: %+v", snapshot.Nodes)
	}

	app.moveNode(parent, child)
	if parent.parent != collection {
		t.Error("moving a folder into its descendant was accepted")
	}

	rightClickTreeItem(t, tt, "beyond项目")
	if err := tt.ChooseMenuItem("新建子文件夹"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(parent.children) != 2 {
		t.Fatalf("children after adding subfolder = %d, want 2", len(parent.children))
	}
}

func TestRenameRequestUpdatesTabAndPersists(t *testing.T) {
	app, tt := newTestApp(t)
	rightClickTreeItem(t, tt, "登录")
	if err := tt.ChooseMenuItem("重命名"); err != nil {
		t.Fatal(err)
	}
	if got := app.renameTarget.Peek(); got == nil || got.id != testLoginID {
		t.Fatalf("rename target = %+v, want login", got)
	}
	if !tt.Focused("名称") {
		t.Error("rename dialog did not focus the name input")
	}
	app.renameDraft.Set("登录 v2")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}

	login := app.requests[testLoginID]
	if got := login.name.Peek(); got != "登录 v2" {
		t.Fatalf("request name = %q, want 登录 v2", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "登录 v2"); !ok {
		t.Error("open tab did not follow the new request name")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "登录 v2"); !ok {
		t.Error("tree row did not follow the new request name")
	}

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.requests[testLoginID]; got == nil || got.name.Peek() != "登录 v2" {
		t.Errorf("reloaded request = %+v", got)
	}
}

func TestMoveRequestFromContextMenu(t *testing.T) {
	app, tt := newTestApp(t)
	rightClickTreeItem(t, tt, "获取用户")
	if err := tt.ChooseMenuItem("移动到", "集合：示例项目"); err != nil {
		t.Fatal(err)
	}
	node := app.nodes[testUserID]
	if node == nil || node.parent == nil || node.parent.id != "collection-sample" {
		t.Fatalf("moved request parent = %+v", node)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.nodes[testUserID]; got == nil || got.parent == nil || got.parent.id != "collection-sample" {
		t.Errorf("reloaded moved request parent = %+v", got)
	}
}

func TestDeleteFolderClosesItsTabs(t *testing.T) {
	app, tt := newTestApp(t)
	rightClickTreeItem(t, tt, "用户模块")
	if err := tt.ChooseMenuItem("删除文件夹"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("删除文件夹“用户模块”？") {
		t.Error("delete confirmation title is not shown")
	}
	if !tt.HasText("其中的 3 个请求也会被删除，此操作无法撤销。") {
		t.Error("delete confirmation does not mention the contained requests")
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{testUserID, testLoginID, testCaptchaID} {
		if app.requests[id] != nil {
			t.Errorf("request %q was not deleted", id)
		}
		if app.nodes[id] != nil {
			t.Errorf("tree node %q was not deleted", id)
		}
	}
	if app.nodes["folder-users"] != nil {
		t.Error("folder node was not deleted")
	}
	tabs := app.httpTabs.Peek()
	if len(tabs) != 1 || tabs[0].id != testOrdersID {
		t.Fatalf("http tabs = %+v, want only orders", tabs)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != testOrdersID {
		t.Errorf("active HTTP tab = %+v, want orders", got)
	}
	if got := app.treeSelected.Peek(); got != testOrdersID {
		t.Errorf("tree selection = %q, want orders", got)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.requests[testLoginID] != nil || reloaded.nodes["folder-users"] != nil || reloaded.requests[testOrdersID] == nil {
		t.Error("deleted folder contents were not removed from the workspace file")
	}
}

func TestDeleteRequestFromContextMenu(t *testing.T) {
	app, tt := newTestApp(t)
	rightClickTreeItem(t, tt, "获取验证码")
	if err := tt.ChooseMenuItem("删除请求"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("删除请求“获取验证码”？") {
		t.Error("delete confirmation title is not shown")
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if app.requests[testCaptchaID] != nil {
		t.Error("request was not deleted")
	}
	if got := len(app.httpTabs.Peek()); got != 2 {
		t.Errorf("http tabs = %d, want 2", got)
	}
	if got := app.httpActive.Peek(); got == nil || got.id != testLoginID {
		t.Errorf("active tab = %+v, want login", got)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir()})
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.requests[testCaptchaID] != nil {
		t.Error("deleted request was not removed from the workspace file")
	}
}

func TestDeleteCollectionAndLastCollectionGuard(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newCollection(t, tt)
	collection := app.collections[1]
	newHTTPRequest(t, tt)
	req := app.httpActive.Peek()
	if req == nil {
		t.Fatal("request was not created in the new collection")
	}
	if node := app.nodes[req.id]; node == nil || node.parent != collection {
		t.Fatalf("new request parent = %+v, want the new collection", node)
	}

	rightClickTreeItem(t, tt, "新集合")
	if err := tt.ChooseMenuItem("删除集合"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if got := len(app.collections); got != 1 {
		t.Errorf("collections after delete = %d, want 1", got)
	}
	if app.requests[req.id] != nil {
		t.Error("request inside the deleted collection still exists")
	}
	if got := len(app.httpTabs.Peek()); got != 0 {
		t.Errorf("http tabs after deleting the collection = %d, want 0", got)
	}
	if got := app.treeSelected.Peek(); got != "" {
		t.Errorf("tree selection after deleting active request = %q, want empty", got)
	}

	rightClickTreeItem(t, tt, "默认集合")
	if !hasMenuItem(tt, "删除集合") {
		t.Fatal("last collection has no delete menu item")
	}
	if err := tt.ChooseMenuItem("删除集合"); err == nil {
		t.Error("the last collection could be deleted")
	}
	tt.CloseMenu()
	if got := len(app.collections); got != 1 {
		t.Errorf("last collection count = %d, want 1", got)
	}
}
