package appui

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
)

func chooseAuthType(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "鉴权类型")
	if !ok {
		t.Fatal("auth type select not found")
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

func typeAuthToken(t *testing.T, tt *ui.Tester, token string) {
	t.Helper()
	typeAuthField(t, tt, "Token", token)
}

func typeAuthField(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("auth field %q not found", label)
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	tt.Type(value)
	tt.Frame()
}

func chooseAPIKeyLocation(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "发送位置")
	if !ok {
		t.Fatal("API key location select not found")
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

func TestAuthSecretRoundTripAndNoPlaintext(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Bearer Token")
	if login.authType.Peek() != authBearer {
		t.Fatalf("auth type = %q, want bearer", login.authType.Peek())
	}
	const token = "test-secret-token-a1b2c3"
	typeAuthToken(t, tt, token)
	if got := login.authToken.Peek(); got != token {
		t.Fatalf("token field = %q", got)
	}

	key := secrets.AuthKey(testLoginID, secrets.AuthTokenField)
	if _, err := store.Get(key); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("secret was written before the debounce: %v", err)
	}
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()
	if got, err := store.Get(key); err != nil || got != token {
		t.Fatalf("stored secret = %q, %v; want %q", got, err, token)
	}

	raw, err := os.ReadFile(filepath.Join(app.store.Dir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), token) {
		t.Fatal("the workspace file contains the plaintext token")
	}
	if !strings.Contains(string(raw), key) {
		t.Fatalf("the workspace file does not reference %q", key)
	}
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	model := workspaceRequest(&loaded.Workspace, testLoginID)
	if model == nil || model.Auth.Type != workspace.AuthBearer || model.Auth.Token.SecretRef != key || model.Auth.Token.Value != "" {
		t.Fatalf("persisted auth = %+v", model)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.requests[testLoginID]
	if got == nil || got.authType.Peek() != authBearer || got.authToken.Peek() != token {
		t.Fatalf("reloaded auth = %+v", got)
	}
	if got.authError.Peek() != "" {
		t.Errorf("reloaded auth error = %q", got.authError.Peek())
	}
}

func TestBasicAuthSecretRoundTrip(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Basic Auth")
	if login.authType.Peek() != authBasic {
		t.Fatalf("auth type = %q, want basic", login.authType.Peek())
	}
	typeAuthField(t, tt, "用户名", "Ada")
	typeAuthField(t, tt, "密码", "basic-secret-password")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	key := secrets.AuthKey(testLoginID, secrets.AuthPasswordField)
	if got, err := store.Get(key); err != nil || got != "basic-secret-password" {
		t.Fatalf("stored password = %q, %v", got, err)
	}
	if _, err := store.Get(secrets.AuthKey(testLoginID, secrets.AuthTokenField)); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("inactive token secret exists: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(app.store.Dir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "basic-secret-password") {
		t.Fatal("the workspace file contains the plaintext password")
	}
	if !strings.Contains(string(raw), key) {
		t.Fatalf("the workspace file does not reference %q", key)
	}
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	model := workspaceRequest(&loaded.Workspace, testLoginID)
	if model == nil || model.Auth.Type != workspace.AuthBasic || model.Auth.Username != "Ada" || model.Auth.Password.SecretRef != key {
		t.Fatalf("persisted basic auth = %+v", model)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.requests[testLoginID]
	if got == nil || got.authType.Peek() != authBasic || got.authUsername.Peek() != "Ada" || got.authPassword.Peek() != "basic-secret-password" {
		t.Fatalf("reloaded basic auth = %+v", got)
	}
}

func TestAPIKeyAuthSecretRoundTripAndCleanup(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "API Key")
	if login.authType.Peek() != authAPIKey {
		t.Fatalf("auth type = %q, want API key", login.authType.Peek())
	}
	typeAuthField(t, tt, "API Key 名称", "X-API-Key")
	typeAuthField(t, tt, "API Key 值", "api-key-value")
	chooseAPIKeyLocation(t, tt, "查询参数")
	if login.authAPIKeyIn.Peek() != apiKeyQuery {
		t.Fatalf("API key location = %q, want query", login.authAPIKeyIn.Peek())
	}
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	key := secrets.AuthKey(testLoginID, secrets.AuthAPIKeyField)
	if got, err := store.Get(key); err != nil || got != "api-key-value" {
		t.Fatalf("stored API key = %q, %v", got, err)
	}
	raw, err := os.ReadFile(filepath.Join(app.store.Dir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "api-key-value") {
		t.Fatal("the workspace file contains the plaintext API key")
	}
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	model := workspaceRequest(&loaded.Workspace, testLoginID)
	if model == nil || model.Auth.Type != workspace.AuthAPIKey || model.Auth.APIKeyName != "X-API-Key" ||
		model.Auth.APIKeyIn != workspace.APIKeyQuery || model.Auth.APIKeyValue.SecretRef != key {
		t.Fatalf("persisted API key auth = %+v", model)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.requests[testLoginID]
	if got == nil || got.authType.Peek() != authAPIKey || got.authAPIKeyName.Peek() != "X-API-Key" ||
		got.authAPIKeyValue.Peek() != "api-key-value" || got.authAPIKeyIn.Peek() != apiKeyQuery {
		t.Fatalf("reloaded API key auth = %+v", got)
	}

	chooseAuthType(t, tt, "无鉴权")
	for _, field := range []string{secrets.AuthTokenField, secrets.AuthPasswordField, secrets.AuthAPIKeyField} {
		if _, err := store.Get(secrets.AuthKey(testLoginID, field)); !errors.Is(err, secrets.ErrNotFound) {
			t.Fatalf("secret %s survived switching auth off: %v", field, err)
		}
	}
}

func TestBearerAuthUIAndSend(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Bearer Token")
	typeAuthToken(t, tt, "ui-bearer-token")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	authorization := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization <- r.Header.Get("Authorization")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/profile")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "authenticated response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	if got := <-authorization; got != "Bearer ui-bearer-token" {
		t.Errorf("Authorization = %q, want Bearer ui-bearer-token", got)
	}
}

func TestAuthSecretTemplateStaysInWorkspace(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Bearer Token")
	const token = "{{token}}"
	typeAuthToken(t, tt, token)
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	key := secrets.AuthKey(testLoginID, secrets.AuthTokenField)
	if _, err := store.Get(key); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("template was stored as a secret: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(app.store.Dir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), token) {
		t.Fatal("the workspace file does not contain the template")
	}
	if strings.Contains(string(raw), key) {
		t.Fatal("the workspace file contains a secret reference for a template")
	}
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	model := workspaceRequest(&loaded.Workspace, testLoginID)
	if model == nil || model.Auth.Token.Value != token || model.Auth.Token.SecretRef != "" {
		t.Fatalf("persisted auth = %+v", model)
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: store})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.requests[testLoginID]; got == nil || got.authToken.Peek() != token || got.authError.Peek() != "" {
		t.Fatalf("reloaded template auth = %+v", got)
	}
}

func TestAuthSecretSaveFailureDoesNotFallBackToPlaintext(t *testing.T) {
	store := newMemorySecrets()
	store.setErr = errors.New("keyring locked")
	app, tt := newTestAppWithSecrets(t, store)
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Bearer Token")
	const token = "test-secret-token-should-not-leak"
	typeAuthToken(t, tt, token)
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	if got := login.authError.Peek(); !strings.Contains(got, "keyring locked") {
		t.Fatalf("auth error = %q, want the store error", got)
	}
	if !tt.HasText(login.authError.Peek()) {
		t.Errorf("auth error %q is not shown in the auth panel", login.authError.Peek())
	}
	raw, err := os.ReadFile(filepath.Join(app.store.Dir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), token) {
		t.Fatal("the workspace file contains the plaintext token after a store failure")
	}
	key := secrets.AuthKey(testLoginID, secrets.AuthTokenField)
	if _, err := store.Get(key); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("secret unexpectedly stored: %v", err)
	}
}

func TestAuthSecretLoadFailureIsVisible(t *testing.T) {
	store := newMemorySecrets()
	store.getErr = errors.New("keyring locked")
	ws := testWorkspaceData()
	model := workspaceRequest(&ws, testLoginID)
	model.Auth = workspace.Auth{
		Type:  workspace.AuthBearer,
		Token: workspace.SensitiveValue{SecretRef: secrets.AuthKey(testLoginID, secrets.AuthTokenField)},
	}
	dir := writeTestWorkspace(t, ws)
	app, tt := newTestAppAtWithSecrets(t, dir, true, store)
	login := app.requests[testLoginID]

	if got := login.authToken.Peek(); got != "" {
		t.Fatalf("token loaded despite store error: %q", got)
	}
	if got := login.authError.Peek(); !strings.Contains(got, "keyring locked") {
		t.Fatalf("auth error = %q", got)
	}
	if got := app.notice.Peek(); got == "" {
		t.Fatal("no startup notice for unreadable credentials")
	}
	tt.Frame()
	if !tt.HasText(app.notice.Peek()) {
		t.Error("startup notice is not shown as a toast")
	}
	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(login.authError.Peek()) {
		t.Errorf("auth error %q is not shown", login.authError.Peek())
	}
}

func TestDeletingRequestRemovesCredential(t *testing.T) {
	store := newMemorySecrets()
	app, tt := newTestAppWithSecrets(t, store)

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Bearer Token")
	const token = "test-secret-token-delete"
	typeAuthToken(t, tt, token)
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	key := secrets.AuthKey(testLoginID, secrets.AuthTokenField)
	if got, err := store.Get(key); err != nil || got != token {
		t.Fatalf("stored secret = %q, %v", got, err)
	}

	rightClickTreeItem(t, tt, "登录")
	if err := tt.ChooseMenuItem("删除请求"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if app.requests[testLoginID] != nil {
		t.Error("request was not deleted")
	}
	if _, err := store.Get(key); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("credential survived request deletion: %v", err)
	}
}
