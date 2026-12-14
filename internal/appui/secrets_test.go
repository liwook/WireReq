package appui

import (
	"errors"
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
	info, ok := tt.AccessByRole(ui.RoleTextField, "Token")
	if !ok {
		t.Fatal("token field not found")
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	tt.Type(token)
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
	if got := login.authValue.Peek(); got != token {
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
	if got == nil || got.authType.Peek() != authBearer || got.authValue.Peek() != token {
		t.Fatalf("reloaded auth = %+v", got)
	}
	if got.authError.Peek() != "" {
		t.Errorf("reloaded auth error = %q", got.authError.Peek())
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
	if got := reloaded.requests[testLoginID]; got == nil || got.authValue.Peek() != token || got.authError.Peek() != "" {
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

	if got := login.authValue.Peek(); got != "" {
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
