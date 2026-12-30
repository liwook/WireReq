package appui

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestFormatJSONBody(t *testing.T) {
	in := `{"a":1,"b":[true]}`
	want := "{\n  \"a\": 1,\n  \"b\": [\n    true\n  ]\n}"
	got, ok := formatJSONBody(in)
	if !ok {
		t.Fatal("formatJSONBody rejected valid JSON")
	}
	if got != want {
		t.Errorf("formatted JSON = %q, want %q", got, want)
	}
	if _, ok := formatJSONBody("{bad"); ok {
		t.Error("formatJSONBody accepted invalid JSON")
	}
}

func TestIsImageResponse(t *testing.T) {
	cases := []struct {
		contentType string
		want        bool
	}{
		{"image/png", true},
		{"image/jpeg; charset=binary", true},
		{"image/svg+xml", true},
		{"application/json", false},
		{"text/html", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isImageResponse(tc.contentType); got != tc.want {
			t.Errorf("isImageResponse(%q) = %v, want %v", tc.contentType, got, tc.want)
		}
	}
}

func TestIsJSONResponse(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		body        string
		want        bool
	}{
		{name: "json content type", contentType: "application/json; charset=utf-8", body: "{}", want: true},
		{name: "vendor json content type", contentType: "application/vnd.api+json", body: `{"a":1}`, want: true},
		{name: "json body without content type", contentType: "text/plain", body: `{"a":1}`, want: true},
		{name: "invalid json body", contentType: "text/plain", body: `{"a":`, want: false},
		{name: "text response", contentType: "text/plain", body: "hello", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isJSONResponse(tc.contentType, tc.body); got != tc.want {
				t.Errorf("isJSONResponse = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVariantDisplayAvoidsDuplicateStatus(t *testing.T) {
	cases := []struct {
		name   string
		status int
		raw    string
		label  string
		note   string
	}{
		{name: "status name", status: 200, raw: "200 OK", label: "200 OK", note: ""},
		{name: "numbered status name", status: 200, raw: "200 OK (2)", label: "200 OK (2)", note: "(2)"},
		{name: "custom name", status: 200, raw: "成功", label: "成功", note: "成功"},
		{name: "empty name", status: 201, raw: "", label: "201 Created", note: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := &responseVariant{status: tc.status, name: tc.raw}
			if got := variantDisplayName(v); got != tc.label {
				t.Errorf("variantDisplayName = %q, want %q", got, tc.label)
			}
			if got := variantNameNote(v); got != tc.note {
				t.Errorf("variantNameNote = %q, want %q", got, tc.note)
			}
		})
	}
}

func TestResponseMetaTextOmitsUnknownContentType(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		want        string
	}{
		{name: "empty", contentType: "", want: "10 ms · 128 B"},
		{name: "blank", contentType: "   ", want: "10 ms · 128 B"},
		{name: "json", contentType: "application/json", want: "10 ms · 128 B · JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := responseMetaText(tc.contentType, "10 ms", "128 B"); got != tc.want {
				t.Errorf("responseMetaText = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResponseFormatSelector(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	variant := newResponseVariant(workspace.ResponseVariant{
		ID: "fmt", Name: "格式测试", Status: 200, ContentType: "application/json",
		Body: `{"a":1}`,
	})
	login.showLive.Set(false)
	login.selected.Set(variant)
	tt.Frame()

	if err := tt.Click("响应格式"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("HTML"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := variant.formatKind.Peek(); got != "html" {
		t.Fatalf("format kind = %q, want html", got)
	}

	if err := tt.Click("响应格式"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("显示原文"); err != nil {
		t.Fatal(err)
	}
	if variant.jsonFormatted.Peek() {
		t.Fatal("raw view was not selected")
	}
}

func TestJSONFormatToggleUI(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "compact-json",
		Name:        "紧凑 JSON",
		Status:      200,
		ContentType: "application/json",
		Body:        `{"a":1,"b":[true]}`,
	})
	login.showLive.Set(false)
	login.selected.Set(variant)
	tt.Frame()
	if !variant.canFormatJSON {
		t.Fatal("selected response is not marked as JSON")
	}
	raw := variant.body

	if !variant.jsonFormatted.Get() {
		t.Fatal("formatting should be enabled by default")
	}
	formatted := variant.formattedEditor(true).Buffer.String()
	if formatted == raw {
		t.Error("formatted editor still shows the raw body")
	}
	if variant.body != raw {
		t.Errorf("formatting changed the raw body: %q", variant.body)
	}

	if err := tt.Click("复制响应正文"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != raw {
		t.Errorf("clipboard after formatting = %q, want raw body %q", got, raw)
	}
}
func TestResponseTruncationUI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("0123456789abcdef0123456789abcdef"))
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	app.httpClient = httpengine.New(httpengine.Options{UserAgent: "WireReq", MaxResponseBytes: 8})
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
	req.url.Set(server.URL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "truncated response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})
	live := req.live.Peek()
	if !live.truncated || live.size != 8 || live.body != "01234567" {
		t.Fatalf("live truncated response = %+v", live)
	}
	if !tt.HasText("响应内容超过上限，已截断显示。") {
		t.Fatal("truncation notice is not shown")
	}
	if !tt.HasText("已截断") {
		t.Fatal("truncation status tag is not shown")
	}

	if err := tt.Click("保存当前响应"); err != nil {
		t.Fatal(err)
	}
	saved := req.variants.Peek()
	if len(saved) != 1 || !saved[0].truncated || saved[0].body != "01234567" {
		t.Fatalf("saved truncated variant = %+v", saved)
	}
	tt.Frame()
	app.flushSave()
	loaded, err := app.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	model := workspaceRequest(&loaded.Workspace, req.id)
	if model == nil || len(model.ResponseVariants) != 1 || !model.ResponseVariants[0].Truncated {
		t.Fatalf("persisted truncated variant = %+v", model)
	}
}

func TestBinaryResponsePreview(t *testing.T) {
	payload := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x01, 0x02}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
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
	waitForUI(t, tt, "binary response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})
	live := req.live.Peek()
	if !live.binary || live.ed != nil || live.body != string(payload) {
		t.Fatalf("binary response = %+v", live)
	}
	if !tt.HasText("二进制响应") {
		t.Fatal("binary response panel is not shown")
	}
	if !tt.HasText("以下为前 11 字节的十六进制预览。") {
		t.Fatal("binary hex preview hint is not shown")
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "保存当前响应")
	if !ok || !info.Disabled {
		t.Fatalf("binary response save button = %+v, want disabled", info)
	}
}

func TestBinaryResponseDetection(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		body        string
		binary      bool
	}{
		{"json", "application/json; charset=utf-8", `{"ok":true}`, false},
		{"text", "text/plain", "hello", false},
		{"svg", "image/svg+xml", "<svg></svg>", false},
		{"octet stream", "application/octet-stream", "hello", true},
		{"png", "image/png", "\x89PNG\r\n\x1a\n", true},
		{"unknown text", "", "hello", false},
		{"unknown binary", "", "a\x00b", true},
		{"unknown control bytes", "application/x-custom", "\x00\x01\x02", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isBinaryResponse(tc.contentType, tc.body); got != tc.binary {
				t.Fatalf("isBinaryResponse = %v, want %v", got, tc.binary)
			}
		})
	}
}

func TestFormatSendErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"incomplete auth", httpengine.ErrIncompleteAuth, "鉴权信息不完整"},
		{"unresolved secret", httpengine.ErrUnresolvedSecret, "请求包含未解析的凭据"},
		{"unsupported auth", httpengine.ErrUnsupportedAuth, "暂不支持该鉴权方式"},
		{"unsupported body", httpengine.ErrUnsupportedBody, "暂不支持该请求体类型"},
		{"missing file", fmt.Errorf("open body: %w", fs.ErrNotExist), "请求体文件不存在"},
		{"missing file path", errors.New("httpengine: binary body has no file path"), "请选择请求体文件"},
		{"prefix", errors.New("httpengine: send request: connection refused"), "请求失败：connection refused"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatSendError(tc.err); !strings.Contains(got, tc.want) {
				t.Fatalf("formatSendError = %q, want it to contain %q", got, tc.want)
			}
		})
	}
}

type savedResponse struct {
	name string
	data []byte
}

func newTestAppWithSaveFile(t *testing.T, saveFile func(string, []byte) (string, error)) (*App, *ui.Tester) {
	t.Helper()
	dir := writeTestWorkspace(t, testWorkspaceData())
	app, err := New(Options{DataDir: dir, Secrets: newMemorySecrets(), SaveFile: saveFile})
	if err != nil {
		t.Fatal(err)
	}
	openInitialTabs(app)
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	return app, tt
}

func TestResponseCopyAndSaveActions(t *testing.T) {
	saved := make(chan savedResponse, 1)
	app, tt := newTestAppWithSaveFile(t, func(name string, data []byte) (string, error) {
		saved <- savedResponse{name: name, data: append([]byte(nil), data...)}
		return "/tmp/" + name, nil
	})
	login := app.requests[testLoginID]
	variant := login.selected.Peek()
	if variant == nil {
		t.Fatal("no response variant is selected")
	}

	if err := tt.Click("复制响应正文"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != variant.body {
		t.Fatalf("clipboard = %q, want the response body", got)
	}
	if err := tt.Click("保存响应正文"); err != nil {
		t.Fatal(err)
	}
	got := <-saved
	if got.name != "response-200.json" {
		t.Fatalf("suggested file name = %q", got.name)
	}
	if string(got.data) != variant.body {
		t.Fatalf("saved data = %q, want the response body", got.data)
	}
	waitForUI(t, tt, "save notice", func() bool {
		return tt.HasText("响应已保存到")
	})
}

func TestBinaryResponseCopyBase64AndSaveRawBytes(t *testing.T) {
	payload := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x01, 0x02}
	saved := make(chan savedResponse, 1)
	app, tt := newTestAppWithSaveFile(t, func(name string, data []byte) (string, error) {
		saved <- savedResponse{name: name, data: append([]byte(nil), data...)}
		return "/tmp/" + name, nil
	})
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "binary",
		Name:        "二进制",
		Status:      200,
		Size:        len(payload),
		ContentType: "image/png",
		Body:        string(payload),
	})
	if !variant.binary {
		t.Fatal("test variant was not detected as binary")
	}
	req := app.requests[testLoginID]
	req.showLive.Set(false)
	req.selected.Set(variant)
	tt.Frame()

	if err := tt.Click("复制响应正文"); err != nil {
		t.Fatal(err)
	}
	if got, want := tt.Clipboard(), base64.StdEncoding.EncodeToString(payload); got != want {
		t.Fatalf("clipboard = %q, want Base64 %q", got, want)
	}
	waitForUI(t, tt, "base64 copy notice", func() bool {
		return tt.HasText("已复制二进制响应的 Base64 文本")
	})

	if err := tt.Click("保存响应正文"); err != nil {
		t.Fatal(err)
	}
	got := <-saved
	if got.name != "response-200.png" {
		t.Fatalf("suggested file name = %q, want response-200.png", got.name)
	}
	if !bytes.Equal(got.data, payload) {
		t.Fatalf("saved bytes = %v, want %v", got.data, payload)
	}
}
func TestNewLiveResponseRedirectMetadata(t *testing.T) {
	resp := &httpengine.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Headers:    http.Header{},
		Body:       []byte("ok"),
		Duration:   time.Millisecond,
		FinalURL:   "http://example.test/final",
		Redirects:  []string{"http://example.test/one", "http://example.test/final"},
	}
	live := newLiveResponse(resp, 7)
	if live.finalURL != resp.FinalURL {
		t.Errorf("final URL = %q, want %q", live.finalURL, resp.FinalURL)
	}
	if !reflect.DeepEqual(live.redirects, resp.Redirects) {
		t.Errorf("redirects = %v, want %v", live.redirects, resp.Redirects)
	}
}

func TestResponseVariantRedirectMetadataRoundTrip(t *testing.T) {
	model := workspace.ResponseVariant{
		ID:        "v1",
		Name:      "成功",
		Status:    http.StatusOK,
		FinalURL:  "http://example.test/final",
		Redirects: []string{"http://example.test/one", "http://example.test/final"},
	}
	variant := newResponseVariant(model)
	if variant.finalURL != model.FinalURL {
		t.Errorf("runtime final URL = %q, want %q", variant.finalURL, model.FinalURL)
	}
	if !reflect.DeepEqual(variant.redirects, model.Redirects) {
		t.Errorf("runtime redirects = %v, want %v", variant.redirects, model.Redirects)
	}
	back := variant.toWorkspace()
	if back.FinalURL != model.FinalURL {
		t.Errorf("persisted final URL = %q, want %q", back.FinalURL, model.FinalURL)
	}
	if !reflect.DeepEqual(back.Redirects, model.Redirects) {
		t.Errorf("persisted redirects = %v, want %v", back.Redirects, model.Redirects)
	}
}

func TestRedirectInfoLines(t *testing.T) {
	cases := []struct {
		name    string
		variant *responseVariant
		want    []string
	}{
		{name: "nil variant", variant: nil, want: nil},
		{name: "no metadata", variant: &responseVariant{}, want: nil},
		{
			name: "final URL only is not shown",
			variant: &responseVariant{
				finalURL: "http://example.test/final",
			},
			want: nil,
		},
		{
			name: "redirects without final URL",
			variant: &responseVariant{
				finalURL:  "http://example.test/final",
				redirects: []string{"http://example.test/one", "http://example.test/final"},
			},
			want: []string{
				"重定向 1: http://example.test/one",
				"重定向 2: http://example.test/final",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := redirectInfoLines(tc.variant)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("redirectInfoLines = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRedirectMetadataShownInHeadersPanel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("done"))
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
	req.url.Set(server.URL + "/old")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "redirect response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})

	req.responseTab.Set(1)
	tt.Frame()
	for _, want := range []string{
		"重定向 1: " + server.URL + "/new",
	} {
		if !tt.HasText(want) {
			t.Errorf("Headers panel does not show %q", want)
		}
	}
	if tt.HasText("最终 URL:") {
		t.Error("Headers panel still shows the final URL line")
	}
}
func TestUIStreamingRawResponse(t *testing.T) {
	firstReceived := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("one"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		<-firstReceived
		_, _ = w.Write([]byte("two"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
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

	waitForUI(t, tt, "first stream chunk", func() bool {
		live := req.live.Peek()
		return live != nil && live.ed != nil && live.ed.Buffer.String() == "one"
	})
	close(firstReceived)
	waitForUI(t, tt, "final stream response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil && req.live.Peek().body == "onetwo"
	})

	live := req.live.Peek()
	if live == nil || live.body != "onetwo" || live.ed.Buffer.String() != "onetwo" {
		t.Fatalf("final stream live response = %+v", live)
	}
	if len(app.history.Peek()) != 1 || app.history.Peek()[0].Status != http.StatusOK {
		t.Fatalf("streaming history = %+v", app.history.Peek())
	}
}

func TestUIStreamingCancel(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startOnce.Do(func() { close(started) })
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		server.Close()
	})

	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
	req.url.Set(server.URL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("streaming request did not reach the server")
	}
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if req.sending.Peek() || req.live.Peek() != nil {
		t.Fatalf("state after cancel = sending %v live %+v", req.sending.Peek(), req.live.Peek())
	}
	if got := req.sendErr.Peek(); got != "请求已取消" {
		t.Errorf("send error = %q, want 请求已取消", got)
	}
}
