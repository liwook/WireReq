package appui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func newTestAppWithExport(t *testing.T, saveFile func(string, []byte) (string, error), clipboard *string) (*App, *ui.Tester) {
	t.Helper()
	app, err := New(Options{
		DataDir:  writeTestWorkspace(t, testWorkspaceData()),
		Secrets:  newMemorySecrets(),
		SaveFile: saveFile,
		WriteClipboard: func(text string) error {
			if clipboard != nil {
				*clipboard = text
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	return app, tt
}

func waitForExportSummary(t *testing.T, app *App, tt *ui.Tester, want string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		tt.Frame()
		if strings.Contains(app.exportSummary.Peek(), want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("export summary = %q, want to contain %q", app.exportSummary.Peek(), want)
}

func TestExportDialogOpensFromContextMenu(t *testing.T) {
	app, tt := newTestAppWithExport(t, nil, nil)
	rightClickTreeItem(t, tt, "示例项目")
	if err := tt.ChooseMenuItem("导出…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.exportOpen.Peek() {
		t.Fatal("export dialog did not open")
	}
	for _, want := range []string{"导出", "范围", "格式", "导出文件"} {
		if !tt.HasText(want) {
			t.Errorf("export dialog missing %q", want)
		}
	}
}

func TestExportPostmanFile(t *testing.T) {
	var savedName string
	var savedData []byte
	app, tt := newTestAppWithExport(t, func(name string, data []byte) (string, error) {
		savedName, savedData = name, data
		return "C:/downloads/" + name, nil
	}, nil)
	app.openExportDialog("")
	tt.Frame()

	if err := tt.Click("导出文件"); err != nil {
		t.Fatal(err)
	}
	waitForExportSummary(t, app, tt, "已导出")
	if !strings.HasSuffix(savedName, ".postman_collection.json") {
		t.Errorf("saved name = %q", savedName)
	}
	if !strings.Contains(string(savedData), "v2.1.0/collection.json") {
		t.Errorf("saved data is not a Postman collection")
	}
	if !strings.Contains(app.exportSummary.Peek(), "跳过 1 个 WebSocket 请求") {
		t.Errorf("summary = %q", app.exportSummary.Peek())
	}
}

func TestExportCURLToClipboard(t *testing.T) {
	var clipboard string
	app, tt := newTestAppWithExport(t, nil, &clipboard)
	app.openExportDialog("")
	app.exportFormat.Set("cURL")
	tt.Frame()

	if err := tt.Click("复制 cURL"); err != nil {
		t.Fatal(err)
	}
	waitForExportSummary(t, app, tt, "剪贴板")
	if !strings.Contains(clipboard, "curl -g -X 'POST'") {
		t.Errorf("clipboard = %q", clipboard)
	}
	if strings.Contains(clipboard, "wss://") {
		t.Error("clipboard contains a WebSocket request")
	}
}

func TestExportContextMenuPrefillsFolder(t *testing.T) {
	app, tt := newTestAppWithExport(t, nil, nil)
	rightClickTreeItem(t, tt, "用户模块")
	if err := tt.ChooseMenuItem("导出…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.exportOpen.Peek() {
		t.Fatal("export dialog did not open")
	}
	scope := app.exportScope.Peek()
	if !strings.Contains(scope, "用户模块") {
		t.Errorf("scope = %q", scope)
	}
	if strings.Contains(scope, "[") || strings.Contains(scope, "req_") || strings.Contains(scope, "folder_") {
		t.Errorf("scope label exposes internal id: %q", scope)
	}
}

func TestExportRequestScopeShowsMethodBadge(t *testing.T) {
	app, tt := newTestAppWithExport(t, nil, nil)
	app.openExportDialog("")
	method := ""
	for _, label := range app.exportScopes.Peek() {
		if strings.HasPrefix(label, "请求：") {
			app.exportScope.Set(label)
			method = app.exportScopeMeta[label].Method
			break
		}
	}
	tt.Frame()
	if method == "" {
		t.Fatal("request scope has no method metadata")
	}
	if !tt.HasText(method) {
		t.Errorf("request scope trigger does not show method %q", method)
	}
}

func TestExportSaveFailureShowsError(t *testing.T) {
	app, tt := newTestAppWithExport(t, func(string, []byte) (string, error) {
		return "", errors.New("disk full")
	}, nil)
	app.openExportDialog("")
	tt.Frame()

	if err := tt.Click("导出文件"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		tt.Frame()
		if strings.Contains(app.exportError.Peek(), "保存失败") {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("export error = %q", app.exportError.Peek())
}
