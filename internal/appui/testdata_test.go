package appui

import (
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
)

const (
	testLoginID      = "req-login"
	testCaptchaID    = "req-captcha"
	testOrdersID     = "req-orders"
	testUserID       = "req-user"
	testWSID         = "req-ws-notify"
	testDevEnvID     = "env-dev"
	testStagingEnvID = "env-staging"
)

func fixtureRequestNode(request workspace.Request) workspace.Node {
	return workspace.Node{
		ID: request.ID, Kind: workspace.NodeRequest, Name: request.Name, Request: &request,
	}
}

func testWorkspaceData() workspace.Workspace {
	login := workspace.Request{
		ID: testLoginID, Name: "登录", Kind: workspace.KindHTTP, Method: "POST",
		URL:         "https://api.example.com/v1/login",
		QueryParams: []workspace.KV{{Enabled: true, Key: "source", Value: "web"}, {Enabled: true, Key: "remember", Value: "true"}},
		Headers:     []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}, {Enabled: true, Key: "Accept", Value: "application/json"}},
		Body:        workspace.Body{Mode: workspace.BodyJSON, Text: "{\n  \"username\": \"demo\",\n  \"password\": \"demo-password\"\n}"},
		ResponseVariants: []workspace.ResponseVariant{
			{
				ID: "login-200", Name: "登录成功", Status: 200, DurationMS: 742, Size: 173,
				ContentType: "application/json",
				Headers:     []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
				Body:        "{\n  \"accessToken\": \"demo-session-token\",\n  \"tokenType\": \"Bearer\",\n  \"expiresIn\": 3600\n}",
			},
			{
				ID: "login-401", Name: "用户名或密码错误", Status: 401, DurationMS: 58, Size: 76,
				ContentType: "application/json",
				Headers:     []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
				Body:        "{\n  \"code\": \"INVALID_CREDENTIALS\",\n  \"message\": \"用户名或密码错误\"\n}",
			},
		},
	}
	captcha := workspace.Request{
		ID: testCaptchaID, Name: "获取验证码", Kind: workspace.KindHTTP, Method: "GET",
		URL:         "https://api.example.com/v1/auth/captcha",
		QueryParams: []workspace.KV{{Enabled: true, Key: "scene", Value: "login"}},
		Headers:     []workspace.KV{{Enabled: true, Key: "Accept", Value: "application/json"}},
		Body:        workspace.Body{Mode: workspace.BodyNone},
		ResponseVariants: []workspace.ResponseVariant{{
			ID: "captcha-200", Name: "验证码已生成", Status: 200, DurationMS: 48,
			ContentType: "application/json", Body: `{"captchaId":"cap_demo_01","expiresIn":300}`,
		}},
	}
	order := workspace.Request{
		ID: testOrdersID, Name: "订单列表", Kind: workspace.KindHTTP, Method: "POST",
		URL:     "https://api.example.com/v1/orders/query",
		Headers: []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
		Body:    workspace.Body{Mode: workspace.BodyJSON, Text: "{\n  \"page\": 1,\n  \"pageSize\": 20\n}"},
		ResponseVariants: []workspace.ResponseVariant{{
			ID: "orders-200", Name: "订单列表", Status: 200, DurationMS: 218,
			ContentType: "application/json", Body: `{"page":1,"pageSize":20,"total":42}`,
		}},
	}
	user := workspace.Request{
		ID: testUserID, Name: "获取用户", Kind: workspace.KindHTTP, Method: "GET",
		URL:     "https://api.example.com/v1/users/me",
		Headers: []workspace.KV{{Enabled: true, Key: "Accept", Value: "application/json"}},
		Body:    workspace.Body{Mode: workspace.BodyNone},
		ResponseVariants: []workspace.ResponseVariant{{
			ID: "user-200", Name: "用户信息", Status: 200, DurationMS: 132,
			ContentType: "application/json", Body: `{"id":"u_10001","name":"演示用户","role":"admin"}`,
		}},
	}
	ws := workspace.Request{
		ID: testWSID, Name: "WebSocket 连接", Kind: workspace.KindWebSocket,
		Method: "WS", URL: "wss://api.example.com/ws/notifications",
		Headers:     []workspace.KV{{Enabled: true, Key: "Authorization", Value: "Bearer demo-token"}},
		Body:        workspace.Body{Mode: workspace.BodyNone},
		Subprotocol: "json",
	}
	return workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID:   "collection-sample",
			Kind: workspace.NodeCollection,
			Name: "示例项目",
			Children: []workspace.Node{
				{
					ID: "folder-users", Kind: workspace.NodeFolder, Name: "用户模块",
					Children: []workspace.Node{fixtureRequestNode(user), fixtureRequestNode(login), fixtureRequestNode(captcha)},
				},
				{
					ID: "folder-orders", Kind: workspace.NodeFolder, Name: "订单",
					Children: []workspace.Node{fixtureRequestNode(order)},
				},
				fixtureRequestNode(ws),
			},
		}},
		Environments: []workspace.Environment{
			{ID: testDevEnvID, Name: "dev"},
			{ID: testStagingEnvID, Name: "staging"},
		},
		ActiveEnvironment: testDevEnvID,
	}
}

func writeTestWorkspace(t *testing.T, ws workspace.Workspace) string {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Save(ws); err != nil {
		t.Fatal(err)
	}
	return dir
}

func openInitialTabs(app *App) {
	for _, id := range []string{testWSID, testLoginID, testCaptchaID, testOrdersID, testLoginID} {
		if req := app.requests[id]; req != nil {
			app.openRequest(req)
		}
	}
}

func newTestAppAt(t *testing.T, dir string, openTabs bool) (*App, *ui.Tester) {
	t.Helper()
	return newTestAppAtWithSecrets(t, dir, openTabs, newMemorySecrets())
}

func newTestAppAtWithSecrets(t *testing.T, dir string, openTabs bool, store secrets.Store) (*App, *ui.Tester) {
	t.Helper()
	app, err := New(Options{DataDir: dir, Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	if openTabs {
		openInitialTabs(app)
	}
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	ui.Watch(app.language.Get, func(value, _ i18n.Language) {
		tt.SetLocale(i18n.ToTag(value))
	})
	tt.Frame()
	return app, tt
}

func newTestAppWithSecrets(t *testing.T, store secrets.Store) (*App, *ui.Tester) {
	t.Helper()
	return newTestAppAtWithSecrets(t, writeTestWorkspace(t, testWorkspaceData()), true, store)
}

func newTestApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	return newTestAppAt(t, writeTestWorkspace(t, testWorkspaceData()), true)
}

func newEmptyTestApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	return newTestAppAt(t, t.TempDir(), false)
}

func openImportFromSettings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入集合"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

type memorySecrets struct {
	mu        sync.Mutex
	values    map[string]string
	getErr    error
	setErr    error
	deleteErr error
}

func newMemorySecrets() *memorySecrets {
	return &memorySecrets{values: make(map[string]string)}
}

func (m *memorySecrets) Get(key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.getErr != nil {
		return "", m.getErr
	}
	value, ok := m.values[key]
	if !ok {
		return "", secrets.ErrNotFound
	}
	return value, nil
}

func (m *memorySecrets) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.setErr != nil {
		return m.setErr
	}
	m.values[key] = value
	return nil
}

func (m *memorySecrets) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.values, key)
	return nil
}

func workspaceRequest(ws *workspace.Workspace, id string) *workspace.Request {
	var walk func([]workspace.Node) *workspace.Request
	walk = func(nodes []workspace.Node) *workspace.Request {
		for i := range nodes {
			if nodes[i].Request != nil && nodes[i].Request.ID == id {
				return nodes[i].Request
			}
			if found := walk(nodes[i].Children); found != nil {
				return found
			}
		}
		return nil
	}
	return walk(ws.Nodes)
}

// reopenApp flushes pending autosave writes and opens the same data directory
// again, for tests that reload the persisted workspace.
func reopenApp(t *testing.T, app *App, store secrets.Store) *App {
	t.Helper()
	app.flushSave()
	if store == nil {
		store = newMemorySecrets()
	}
	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	return reloaded
}
