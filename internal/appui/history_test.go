package appui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestHistoryOpensEphemeralClone(t *testing.T) {
	app, _ := newTestApp(t)
	original := app.requests[testLoginID]
	original.url.Set("https://example.com/changed")
	entry := &historyEntry{
		HistoryEntry: workspace.HistoryEntry{
			ID: "h1", RequestID: testLoginID, Name: "登录（历史）",
			Method: "POST", URL: "https://example.com/original", Status: 200,
		},
		req: original,
	}

	app.openHistoryEntry(entry)
	clone := app.tabs[modeHTTP].active.Peek()
	if clone == nil || clone == original {
		t.Fatal("history did not open an independent clone")
	}
	if !clone.ephemeral || app.requests[clone.id] != nil {
		t.Fatal("history tab must be ephemeral and outside the workspace")
	}
	if clone.id == original.id || clone.url.Peek() != "https://example.com/changed" {
		t.Fatalf("clone id/url = %q/%q", clone.id, clone.url.Peek())
	}
	if original.url.Peek() != "https://example.com/changed" {
		t.Fatal("opening history modified the original request")
	}
	countBefore := len(app.tabs[modeHTTP].tabs.Peek())
	app.closeTab(modeHTTP, app.tabs[modeHTTP].selected.Peek())
	if len(app.tabs[modeHTTP].tabs.Peek()) != countBefore-1 {
		t.Fatal("closing the history tab did not remove it")
	}
}

func TestHistoryRecordsSentRequestsAndPersists(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := http.StatusAccepted
		if strings.HasSuffix(r.URL.Path, "/second") {
			status = http.StatusInternalServerError
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)

	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]
	firstURL := server.URL + "/v1/login"
	secondURL := server.URL + "/v1/second"
	login.url.Set(firstURL)
	tt.Frame()

	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "first history entry", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil && len(app.history.Peek()) == 1
	})
	history := app.history.Peek()
	first := history[0]
	if first.RequestID != testLoginID || first.Name != "登录" || first.Method != "POST" || first.URL != firstURL {
		t.Fatalf("first history entry = %+v", first.HistoryEntry)
	}
	if first.Status != http.StatusAccepted || first.DurationMS < 0 || first.At.IsZero() || first.req != login {
		t.Fatalf("first history result = %+v", first)
	}

	login.url.Set(secondURL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "second history entry", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil && login.live.Peek().status == http.StatusInternalServerError && len(app.history.Peek()) == 2
	})
	history = app.history.Peek()
	if history[0].URL != secondURL || history[0].Status != http.StatusInternalServerError {
		t.Fatalf("newest history entry = %+v", history[0].HistoryEntry)
	}
	if history[1].URL != firstURL || history[1].Status != http.StatusAccepted {
		t.Fatalf("older history entry = %+v", history[1].HistoryEntry)
	}

	if err := tt.Click("获取用户"); err != nil {
		t.Fatal(err)
	}
	if got := app.tabs[modeHTTP].active.Peek(); got == nil || got.id != testUserID {
		t.Fatalf("active request = %+v, want the user request", got)
	}
	if err := tt.Click("历史"); err != nil {
		t.Fatal(err)
	}
	if app.sidebarTab.Peek() != sidebarHistory {
		t.Fatal("history tab did not open")
	}
	if tt.HasText("还没有历史记录") {
		t.Fatal("history still shows the empty state")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "POST 登录 202"); !ok {
		t.Fatal("history card is not shown")
	}

	if err := tt.Click("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("no-such-request")
	tt.Frame()
	if !tt.HasText("没有匹配的历史记录") {
		t.Fatal("history filter empty state is not shown")
	}
	app.query.Set("")
	tt.Frame()
	if err := tt.Click("POST 登录 202"); err != nil {
		t.Fatal(err)
	}
	if got := app.tabs[modeHTTP].active.Peek(); got == nil || !got.ephemeral || got.id == testLoginID {
		t.Fatalf("history click did not open an ephemeral clone: %+v", got)
	}
	tt.Frame()

	app.flushSave()
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Workspace.History) != 2 {
		t.Fatalf("persisted history = %+v", loaded.Workspace.History)
	}
	if loaded.Workspace.History[0].URL != secondURL || loaded.Workspace.History[1].URL != firstURL {
		t.Fatalf("persisted history order = %+v", loaded.Workspace.History)
	}
	if loaded.Workspace.History[0].RequestID != testLoginID || loaded.Workspace.History[0].Status != http.StatusInternalServerError {
		t.Fatalf("persisted history entry = %+v", loaded.Workspace.History[0])
	}

	reloaded := reopenApp(t, app, newMemorySecrets())
	if len(reloaded.history.Peek()) != 2 {
		t.Fatalf("reloaded history = %+v", reloaded.history.Peek())
	}
	reloadedLogin := reloaded.requests[testLoginID]
	if reloadedLogin == nil || reloaded.history.Peek()[0].req != reloadedLogin || reloaded.history.Peek()[1].req != reloadedLogin {
		t.Fatalf("reloaded history request links = %+v", reloaded.history.Peek())
	}
}

func TestHistoryKeepsNewestEntries(t *testing.T) {
	app, _ := newTestAppWithSecrets(t, newMemorySecrets())
	for i := 0; i < maxHistoryEntries+5; i++ {
		app.recordHistory(historySnapshot{
			requestID: testLoginID,
			name:      "登录",
			method:    "GET",
			url:       fmt.Sprintf("https://example.com/%d", i),
			at:        time.Unix(int64(i), 0),
		}, &httpengine.Response{StatusCode: http.StatusOK, Duration: time.Millisecond})
	}
	entries := app.history.Peek()
	if len(entries) != maxHistoryEntries {
		t.Fatalf("history entries = %d, want %d", len(entries), maxHistoryEntries)
	}
	if entries[0].URL != fmt.Sprintf("https://example.com/%d", maxHistoryEntries+4) {
		t.Fatalf("newest history entry = %q", entries[0].URL)
	}
	if entries[len(entries)-1].URL != "https://example.com/5" {
		t.Fatalf("oldest retained history entry = %q", entries[len(entries)-1].URL)
	}
}

func TestHistoryDoesNotPersistSecrets(t *testing.T) {
	type sent struct {
		apiKey       string
		headerSecret string
		body         string
	}
	requests := make(chan sent, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- sent{
			apiKey:       r.URL.Query().Get("api_key"),
			headerSecret: r.Header.Get("X-Header-Secret"),
			body:         string(body),
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)

	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	env := app.activeEnvironment()
	base := addRuntimeEnvironmentVariable(env, "apiBase", server.URL)
	base.secret.Set(true)
	app.flushEnvSecrets(env)

	login := app.requests[testLoginID]
	login.url.Set("{{apiBase}}/v1/login")
	login.authType.Set(authAPIKey)
	login.authAPIKeyName.Set("api_key")
	login.authAPIKeyValue.Set("history-api-key-secret")
	login.authAPIKeyIn.Set(apiKeyQuery)
	login.headers.add()
	headerRow := login.headers.rows.Peek()[len(login.headers.rows.Peek())-1]
	headerRow.key.Set("X-Header-Secret")
	headerRow.value.Set("header-secret-value")
	login.body.Buffer.Set(`{"secret":"body-secret-value"}`)
	tt.Frame()

	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "history without secrets", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil && len(app.history.Peek()) == 1
	})
	got := <-requests
	if got.apiKey != "history-api-key-secret" || got.headerSecret != "header-secret-value" || !strings.Contains(got.body, "body-secret-value") {
		t.Fatalf("server did not receive the send: %+v", got)
	}

	history := app.history.Peek()
	if len(history) != 1 || history[0].URL != "{{apiBase}}/v1/login" {
		t.Fatalf("history entry = %+v", history)
	}
	app.flushSave()
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	rawHistory, err := json.Marshal(loaded.Workspace.History)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{
		"history-api-key-secret",
		"header-secret-value",
		"body-secret-value",
		server.URL,
	} {
		if strings.Contains(string(rawHistory), secret) {
			t.Fatalf("persisted history contains %q: %s", secret, rawHistory)
		}
	}
}

func TestSanitizeHistoryURL(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "absolute URL secrets",
			in:   "https://user:pass@api.example.test:8443/v1/items?token=abc&x=1#frag",
			want: "https://api.example.test:8443/v1/items",
		},
		{
			name: "template URL unchanged",
			in:   "{{apiBase}}/v1/login",
			want: "{{apiBase}}/v1/login",
		},
		{
			name: "template URL query and fragment",
			in:   "{{apiBase}}/v1/login?token=abc#frag",
			want: "{{apiBase}}/v1/login",
		},
		{
			name: "empty URL",
			in:   "",
			want: "",
		},
		{
			name: "malformed URL with query",
			in:   "http://[::1?token=abc",
			want: "http://[::1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sanitizeHistoryURL(tc.in); got != tc.want {
				t.Errorf("sanitizeHistoryURL(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHistoryRedactsURLSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)

	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]
	login.url.Set(server.URL + "/v1/login?token=supersecret#frag")
	tt.Frame()

	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "redacted history entry", func() bool {
		return !login.sending.Peek() && len(app.history.Peek()) == 1
	})

	wantURL := server.URL + "/v1/login"
	history := app.history.Peek()
	if history[0].URL != wantURL {
		t.Fatalf("history URL = %q, want %q", history[0].URL, wantURL)
	}

	app.flushSave()
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Workspace.History) != 1 || loaded.Workspace.History[0].URL != wantURL {
		t.Fatalf("persisted history = %+v, want URL %q", loaded.Workspace.History, wantURL)
	}
	raw, err := json.Marshal(loaded.Workspace.History)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"supersecret", "#frag"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("persisted workspace contains %q: %s", secret, raw)
		}
	}
}
