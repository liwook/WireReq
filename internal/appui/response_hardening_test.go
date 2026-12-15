package appui

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
)

func TestResponseTruncationUI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("0123456789abcdef0123456789abcdef"))
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	app.httpClient = httpengine.New(httpengine.Options{UserAgent: "WireReq", MaxResponseBytes: 8})
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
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
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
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
