package appui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
)

func chooseManagerEnvironment(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "当前环境")
	if !ok {
		t.Fatal("environment manager select not found")
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	if err := tt.Click(want); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func typeEnvironmentField(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("environment field %q not found", label)
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	tt.Type(value)
	tt.Frame()
}

func toggleEnvironmentSecret(t *testing.T, tt *ui.Tester) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "密钥")
	if !ok {
		t.Fatal("environment secret checkbox not found")
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	tt.Frame()
}

func addRuntimeEnvironmentVariable(env *environment, name, value string) *envVariable {
	variable := env.addVariable()
	variable.name.Set(name)
	variable.value.Set(value)
	return variable
}

func workspaceEnvironment(ws *workspace.Workspace, id string) *workspace.Environment {
	for i := range ws.Environments {
		if ws.Environments[i].ID == id {
			return &ws.Environments[i]
		}
	}
	return nil
}

func TestEnvironmentManagerCRUD(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	if err := tt.Click("管理环境"); err != nil {
		t.Fatal(err)
	}
	if !app.envManagerOpen.Peek() {
		t.Fatal("environment manager did not open")
	}
	if !tt.HasText("环境管理") {
		t.Fatal("environment manager title is not shown")
	}
	assertFieldInsideDialog(t, tt, "环境名称")

	chooseManagerEnvironment(t, tt, "staging")
	if got := app.env.Peek(); got != testStagingEnvID {
		t.Fatalf("active environment = %q, want staging", got)
	}
	chooseManagerEnvironment(t, tt, "dev")
	if got := app.env.Peek(); got != testDevEnvID {
		t.Fatalf("active environment = %q, want dev", got)
	}

	if err := tt.Click("新建环境"); err != nil {
		t.Fatal(err)
	}
	if got := len(app.envs.Peek()); got != 3 {
		t.Fatalf("environment count = %d, want 3", got)
	}
	active := app.activeEnvironment()
	if active == nil || active.name.Peek() != "新环境" {
		t.Fatalf("new environment = %+v", active)
	}
	active.name.Set("本地")
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTextField, "环境名称"); !ok || info.Value != "本地" {
		t.Fatalf("environment name field = %+v", info)
	}

	if err := tt.Click("添加变量"); err != nil {
		t.Fatal(err)
	}
	variables := active.variables.Peek()
	if len(variables) != 1 {
		t.Fatalf("variable count = %d, want 1", len(variables))
	}
	variable := variables[0]
	typeEnvironmentField(t, tt, "变量名", "baseUrl")
	typeEnvironmentField(t, tt, "变量值", "https://api.example.com")
	if variable.name.Peek() != "baseUrl" || variable.value.Peek() != "https://api.example.com" {
		t.Fatalf("runtime variable = %q = %q", variable.name.Peek(), variable.value.Peek())
	}

	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if app.envManagerOpen.Peek() {
		t.Fatal("environment manager did not close")
	}
	if !tt.HasText("本地") {
		t.Fatal("sidebar does not show the renamed active environment")
	}
	tt.Frame()

	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Workspace.ActiveEnvironment != active.id {
		t.Fatalf("persisted active environment = %q, want %q", loaded.Workspace.ActiveEnvironment, active.id)
	}
	modelEnv := workspaceEnvironment(&loaded.Workspace, active.id)
	if modelEnv == nil || modelEnv.Name != "本地" || len(modelEnv.Variables) != 1 {
		t.Fatalf("persisted environment = %+v", modelEnv)
	}
	if modelEnv.Variables[0].Name != "baseUrl" || modelEnv.Variables[0].Value != "https://api.example.com" {
		t.Fatalf("persisted variable = %+v", modelEnv.Variables[0])
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.env.Peek() != active.id {
		t.Fatalf("reloaded active environment = %q, want %q", reloaded.env.Peek(), active.id)
	}
	reloadedEnv := reloaded.environmentByID(active.id)
	if reloadedEnv == nil || reloadedEnv.name.Peek() != "本地" {
		t.Fatalf("reloaded environment = %+v", reloadedEnv)
	}
	reloadedVariable := reloadedEnv.variables.Peek()
	if len(reloadedVariable) != 1 || reloadedVariable[0].name.Peek() != "baseUrl" || reloadedVariable[0].value.Peek() != "https://api.example.com" {
		t.Fatalf("reloaded variables = %+v", reloadedVariable)
	}
}

func TestEnvironmentSecretVariableRoundTrip(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	env := app.activeEnvironment()

	if err := tt.Click("管理环境"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("添加变量"); err != nil {
		t.Fatal(err)
	}
	variable := env.variables.Peek()[0]
	typeEnvironmentField(t, tt, "变量名", "apiToken")
	toggleEnvironmentSecret(t, tt)
	if !variable.secret.Peek() {
		t.Fatal("variable is not marked secret")
	}
	typeEnvironmentField(t, tt, "变量值", "env-secret-value")
	tt.Advance(envSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	key := secrets.EnvironmentKey(env.id, variable.id)
	if got, err := store.Get(key); err != nil || got != "env-secret-value" {
		t.Fatalf("stored environment secret = %q, %v", got, err)
	}
	raw, err := os.ReadFile(filepath.Join(app.store.Dir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "env-secret-value") {
		t.Fatal("the workspace file contains the plaintext environment secret")
	}

	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	modelEnv := workspaceEnvironment(&loaded.Workspace, env.id)
	if modelEnv == nil || len(modelEnv.Variables) != 1 {
		t.Fatalf("persisted environment = %+v", modelEnv)
	}
	modelVariable := modelEnv.Variables[0]
	if !modelVariable.Secret || modelVariable.Value != "" || modelVariable.SecretRef != key {
		t.Fatalf("persisted secret variable = %+v", modelVariable)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	reloadedEnv := reloaded.environmentByID(env.id)
	if reloadedEnv == nil {
		t.Fatal("reloaded environment is missing")
	}
	reloadedVariable := reloadedEnv.findVariable(variable.id)
	if reloadedVariable == nil || !reloadedVariable.secret.Peek() || reloadedVariable.value.Peek() != "env-secret-value" {
		t.Fatalf("reloaded secret variable = %+v", reloadedVariable)
	}
	if got := reloaded.interpolationVars()["apiToken"]; got != "env-secret-value" {
		t.Fatalf("secret environment value for interpolation = %q", got)
	}

	toggleEnvironmentSecret(t, tt)
	if _, err := store.Get(key); err == nil {
		t.Fatal("secret environment value survived clearing the secret flag")
	}
}

func TestEnvironmentInterpolationInSentRequest(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	env := app.activeEnvironment()

	type captured struct {
		path          string
		query         url.Values
		authorization string
		accept        string
	}
	requests := make(chan captured, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- captured{
			path:          r.URL.Path,
			query:         r.URL.Query(),
			authorization: r.Header.Get("Authorization"),
			accept:        r.Header.Get("Accept"),
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)

	addRuntimeEnvironmentVariable(env, "origin", server.URL)
	addRuntimeEnvironmentVariable(env, "resource", "login")
	addRuntimeEnvironmentVariable(env, "qName", "source")
	addRuntimeEnvironmentVariable(env, "qVal", "web")
	addRuntimeEnvironmentVariable(env, "accept", "application/json")
	addRuntimeEnvironmentVariable(env, "token", "env-token")

	login := app.requests[testLoginID]
	login.url.Set("{{origin}}/v1/{{resource}}")
	params := login.params.rows.Peek()
	params[0].key.Set("q-{{qName}}")
	params[0].value.Set("{{qVal}}")
	headers := login.headers.rows.Peek()
	for _, row := range headers {
		if row.key.Peek() == "Accept" {
			row.value.Set("{{accept}}")
		}
	}
	login.authType.Set(authBearer)
	login.authToken.Set("{{token}}")
	tt.Frame()

	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "environment interpolation response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	got := <-requests
	if got.path != "/v1/login" {
		t.Errorf("request path = %q, want /v1/login", got.path)
	}
	if got.query.Get("q-source") != "web" || got.query.Get("remember") != "true" {
		t.Errorf("request query = %v", got.query)
	}
	if got.authorization != "Bearer env-token" {
		t.Errorf("Authorization = %q", got.authorization)
	}
	if got.accept != "application/json" {
		t.Errorf("Accept = %q", got.accept)
	}
}

func TestEnvironmentVariableDeleteRemovesSecret(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	env := app.activeEnvironment()
	variable := addRuntimeEnvironmentVariable(env, "temp", "temp-secret")
	variable.secret.Set(true)
	app.flushEnvSecrets(env)
	key := secrets.EnvironmentKey(env.id, variable.id)
	if _, err := store.Get(key); err != nil {
		t.Fatalf("setup secret is missing: %v", err)
	}

	if err := tt.Click("管理环境"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除变量"); err != nil {
		t.Fatal(err)
	}
	if got := len(env.variables.Peek()); got != 0 {
		t.Fatalf("variable count = %d, want 0", got)
	}
	if _, err := store.Get(key); err == nil {
		t.Fatal("variable secret survived deletion")
	}
}

func TestEnvironmentDeleteConfirmationAndSecretCleanup(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	env := app.activeEnvironment()
	variable := addRuntimeEnvironmentVariable(env, "temp", "temp-secret")
	variable.secret.Set(true)
	app.flushEnvSecrets(env)
	key := secrets.EnvironmentKey(env.id, variable.id)
	if _, err := store.Get(key); err != nil {
		t.Fatalf("setup secret is missing: %v", err)
	}

	if err := tt.Click("管理环境"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除环境"); err != nil {
		t.Fatal(err)
	}
	if !app.envDeleteOpen.Peek() {
		t.Fatal("delete confirmation did not open")
	}
	if !tt.HasText("删除环境“dev”？") {
		t.Fatal("delete confirmation does not name the environment")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if got := len(app.envs.Peek()); got != 2 {
		t.Fatalf("environment count after cancel = %d, want 2", got)
	}

	if err := tt.Click("删除环境"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if got := len(app.envs.Peek()); got != 1 {
		t.Fatalf("environment count after delete = %d, want 1", got)
	}
	if got := app.env.Peek(); got != testStagingEnvID {
		t.Errorf("active environment after delete = %q, want staging", got)
	}
	if _, err := store.Get(key); err == nil {
		t.Error("environment secret survived deletion")
	}
	if !app.envManagerOpen.Peek() {
		t.Error("environment manager closed when the environment was deleted")
	}
}
