package appui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestCanSaveCurrentResponseStates(t *testing.T) {
	req := &request{
		ephemeral: true,
		requestHTTP: requestHTTP{
			live:     ui.NewSignal[*responseVariant](nil),
			sending:  ui.NewSignal(false),
			sendErr:  ui.NewSignal(""),
			selected: ui.NewSignal[*responseVariant](nil),
			showLive: ui.NewSignal(false),
		},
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
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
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

	app.flushSave()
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

	reloaded := reopenApp(t, app, newMemorySecrets())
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
func TestFormatBodyByKind(t *testing.T) {
	jsonBody := `{"a":1,"b":[2,3]}`
	got, ok := formatBodyByKind(jsonBody, "json")
	if !ok || !strings.Contains(got, "\n") || !strings.Contains(got, `"a": 1`) {
		t.Fatalf("json formatting = %q, ok=%v", got, ok)
	}

	htmlBody := `<html><body><p>hi</p></body></html>`
	got, ok = formatBodyByKind(htmlBody, "html")
	if !ok || !strings.Contains(got, "\n  <body>") || !strings.Contains(got, "<p>") || !strings.Contains(got, "hi") {
		t.Fatalf("html formatting = %q, ok=%v", got, ok)
	}

	text := "line1\nline2"
	got, ok = formatBodyByKind(text, "text")
	if !ok || got != text {
		t.Fatalf("text formatting = %q, ok=%v", got, ok)
	}

	if _, ok := formatBodyByKind(jsonBody, "auto"); ok {
		t.Fatal("auto must be resolved before formatting")
	}
}

func TestFormatHTMLMalformedFallsBack(t *testing.T) {
	if _, ok := formatBodyByKind("just plain text", "html"); ok {
		t.Fatal("plain text should not be reported as formatted HTML")
	}
}

func TestTextResponseNeedsNoBackgroundFormat(t *testing.T) {
	v := &responseVariant{
		contentType: "text/plain",
		body:        strings.Repeat("x", asyncFormatThresholdBytes+1),
		variantFormatState: variantFormatState{
			formatKind: ui.NewSignal("auto"),
			formatBusy: ui.NewSignal(false),
		},
	}
	if got := v.effectiveFormat(); got != "text" {
		t.Fatalf("effective format = %q, want text", got)
	}
	if v.formatBusy.Peek() {
		t.Fatal("text response must not enter the formatting busy state")
	}
}

func TestSetFormattedEditorClearsBusyOnFailure(t *testing.T) {
	v := &responseVariant{
		contentType: "application/json",
		variantFormatState: variantFormatState{
			formatKind: ui.NewSignal("json"),
			formatBusy: ui.NewSignal(true),
		},
	}
	v.setFormattedEditor("", "json", false)
	if v.formatBusy.Peek() {
		t.Fatal("busy state was not cleared when formatting failed")
	}
}
func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImagePreviewDecodeAndCache(t *testing.T) {
	payload := testPNG(t)
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "image",
		Status:      http.StatusOK,
		ContentType: "image/png",
		Body:        string(payload),
	})
	if !variant.canPreviewImage {
		t.Fatal("PNG response was not marked previewable")
	}
	src, err := variant.imagePreview()
	if err != nil {
		t.Fatal(err)
	}
	if src == nil {
		t.Fatal("imagePreview returned nil source")
	}
	cached, err := variant.imagePreview()
	if err != nil || cached != src {
		t.Fatalf("cached preview = %v, %v; want the same source", cached, err)
	}
}

func TestImagePreviewInvalidDataFallsBack(t *testing.T) {
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "broken-image",
		Status:      http.StatusOK,
		ContentType: "image/png",
		Body:        "not an image",
	})
	if !variant.canPreviewImage {
		t.Fatal("image content type was not marked previewable")
	}
	if _, err := variant.imagePreview(); err == nil {
		t.Fatal("imagePreview accepted invalid image data")
	}
	if !variant.imageTried {
		t.Fatal("failed decode was not cached")
	}
}

func TestSVGPreview(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="red"/></svg>`
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "svg",
		Status:      http.StatusOK,
		ContentType: "image/svg+xml",
		Body:        svg,
	})
	if variant.binary {
		t.Fatal("SVG should remain text-editable")
	}
	if !variant.canPreviewImage {
		t.Fatal("SVG response was not marked previewable")
	}
	src, err := variant.imagePreview()
	if err != nil {
		t.Fatal(err)
	}
	if src == nil {
		t.Fatal("SVG preview returned nil source")
	}
}

func TestImagePreviewUIAndHexToggle(t *testing.T) {
	payload := testPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
	req.url.Set(server.URL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "image response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})
	live := req.live.Peek()
	if !live.canPreviewImage {
		t.Fatal("live image response is not previewable")
	}

	if err := tt.Click("Hex"); err != nil {
		t.Fatal(err)
	}
	if !live.showHex.Get() {
		t.Fatal("Hex toggle did not switch to hexadecimal view")
	}
	if !tt.HasText("十六进制预览") {
		t.Fatal("hexadecimal preview is not shown")
	}
	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if live.showHex.Get() {
		t.Fatal("image toggle did not switch back to image view")
	}
}
