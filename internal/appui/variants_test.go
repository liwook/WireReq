package appui

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCanSaveCurrentResponseStates(t *testing.T) {
	req := &request{
		live:     ui.NewSignal[*responseVariant](nil),
		sending:  ui.NewSignal(false),
		sendErr:  ui.NewSignal(""),
		selected: ui.NewSignal[*responseVariant](nil),
		showLive: ui.NewSignal(false),
	}
	if canSaveCurrentResponse(req) {
		t.Fatal("empty response state must not be saveable")
	}
	live := &responseVariant{status: 200, body: "ok"}
	req.live.Set(live)
	if !canSaveCurrentResponse(req) {
		t.Fatal("live response must be saveable")
	}
	req.showLive.Set(false)
	req.selected.Set(live)
	if canSaveCurrentResponse(req) {
		t.Fatal("saved variant view must not be saveable")
	}
	req.showLive.Set(true)
	live.binary = true
	if canSaveCurrentResponse(req) {
		t.Fatal("binary response must not be saveable")
	}
}

func TestSaveCurrentResponseAsVariant(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace", "variant-test")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}
	req.url.Set(server.URL + "/things")
	req.method.Set("POST")
	tt.Frame()

	saveButton := func() ui.AccessInfo {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, "保存当前响应")
		if !ok {
			t.Fatal("save response button not found")
		}
		return info
	}
	if !saveButton().Disabled {
		t.Fatal("save button is enabled before any live response")
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "live response for saving", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})
	if saveButton().Disabled {
		t.Fatal("save button is disabled while a live response is shown")
	}
	if len(req.variants.Peek()) != 0 {
		t.Fatalf("initial variants = %d, want 0", len(req.variants.Peek()))
	}
	if err := tt.Click("保存当前响应"); err != nil {
		t.Fatal(err)
	}

	variants := req.variants.Peek()
	if len(variants) != 1 {
		t.Fatalf("variants after save = %d, want 1", len(variants))
	}
	saved := variants[0]
	if saved.name != "201 Created" || saved.status != http.StatusCreated {
		t.Fatalf("saved variant = %+v", saved)
	}
	if saved.body != `{"id":1}` || saved.contentType != "application/json" || saved.live {
		t.Fatalf("saved response content = %+v", saved)
	}
	if saved.savedAt.IsZero() || saved.id == "" || saved.id == req.live.Peek().id {
		t.Fatalf("saved variant identity = %+v", saved)
	}
	foundTrace := false
	for _, header := range saved.headers {
		if header.Key == "X-Trace" && header.Value == "variant-test" {
			foundTrace = true
		}
	}
	if !foundTrace {
		t.Fatalf("saved headers = %+v", saved.headers)
	}
	if req.selected.Peek() != saved || req.showLive.Peek() {
		t.Fatalf("selection after save = %+v, showLive = %v", req.selected.Peek(), req.showLive.Peek())
	}
	if responseState(req).view != responseSavedView {
		t.Fatalf("response view after save = %d, want saved", responseState(req).view)
	}
	if !tt.HasText("示例") || tt.HasText("还没有响应变体") {
		t.Fatal("saved variant is not shown in the variant panel")
	}
	if !saveButton().Disabled {
		t.Fatal("save button is enabled while a saved variant is shown")
	}

	if err := tt.Click("查看实时响应"); err != nil {
		t.Fatal(err)
	}
	if !req.showLive.Peek() || responseState(req).view != responseLiveView {
		t.Fatal("saved variant did not switch back to the live response")
	}
	if saveButton().Disabled {
		t.Fatal("save button is disabled after returning to the live response")
	}
	if err := tt.Click("保存当前响应"); err != nil {
		t.Fatal(err)
	}
	variants = req.variants.Peek()
	if len(variants) != 2 || variants[1].name != "201 Created (2)" {
		t.Fatalf("variants after second save = %+v", variants)
	}
	if req.selected.Peek() != variants[1] {
		t.Fatalf("selected variant = %+v, want the second saved variant", req.selected.Peek())
	}
	tt.Frame()

	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	model := workspaceRequest(&loaded.Workspace, req.id)
	if model == nil || len(model.ResponseVariants) != 2 {
		t.Fatalf("persisted variants = %+v", model)
	}
	if model.ResponseVariants[0].Name != "201 Created" || model.ResponseVariants[1].Name != "201 Created (2)" {
		t.Fatalf("persisted variant names = %q, %q", model.ResponseVariants[0].Name, model.ResponseVariants[1].Name)
	}
	if model.ResponseVariants[0].Body != `{"id":1}` || model.ResponseVariants[0].Status != http.StatusCreated || model.ResponseVariants[0].SavedAt.IsZero() {
		t.Fatalf("persisted variant = %+v", model.ResponseVariants[0])
	}

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: newMemorySecrets()})
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.requests[req.id]
	if got == nil || len(got.variants.Peek()) != 2 {
		t.Fatalf("reloaded variants = %+v", got)
	}
	if got.selected.Peek() == nil || got.selected.Peek().name != "201 Created" {
		t.Fatalf("reloaded selected variant = %+v", got.selected.Peek())
	}
	if got.variants.Peek()[1].name != "201 Created (2)" || got.variants.Peek()[1].status != http.StatusCreated {
		t.Fatalf("reloaded second variant = %+v", got.variants.Peek()[1])
	}
}
