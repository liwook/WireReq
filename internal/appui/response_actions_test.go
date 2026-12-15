package appui

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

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
