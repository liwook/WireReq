package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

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
	type savedResponse struct {
		name string
		data []byte
	}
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
