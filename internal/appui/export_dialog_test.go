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
		if strings.Contains(app.exports.summary.Peek(), want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("export summary = %q, want to contain %q", app.exports.summary.Peek(), want)
}

func TestExportDialogOpensFromContextMenu(t *testing.T) {
	app, tt := newTestAppWithExport(t, nil, nil)
	rightClickTreeItem(t, tt, "示例项目")
	if err := tt.ChooseMenuItem("导出…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.exports.open.Peek() {
		t.Fatal("export dialog did not open")
	}
	for _, want := range []string{"导出数据", "选择数据格式", "Postman v2.1", "导出范围", "导出全部", "导出部分接口", "导出文件"} {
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
	if !strings.Contains(app.exports.summary.Peek(), "跳过 1 个 WebSocket 请求") {
		t.Errorf("summary = %q", app.exports.summary.Peek())
	}
}

func TestExportPartialSelection(t *testing.T) {
	var savedData []byte
	app, tt := newTestAppWithExport(t, func(_ string, data []byte) (string, error) {
		savedData = data
		return "C:/downloads/partial.json", nil
	}, nil)
	app.openExportDialog("")
	app.exports.scopeMode.Set("partial")
	loginID := ""
	for _, option := range app.exports.requestOptions {
		if strings.HasSuffix(option.Label, "登录") {
			loginID = option.ID
			break
		}
	}
	if loginID == "" {
		t.Fatal("login request option not found")
	}
	app.exports.selectedIDs.Set([]string{loginID})
	tt.Frame()

	if err := tt.Click("导出文件"); err != nil {
		t.Fatal(err)
	}
	waitForExportSummary(t, app, tt, "已导出 1 个请求")
	if got := strings.Count(string(savedData), `"method":`); got != 1 {
		t.Errorf("exported request count = %d, want 1", got)
	}
}

func TestExportCURLToClipboard(t *testing.T) {
	var clipboard string
	app, tt := newTestAppWithExport(t, nil, &clipboard)
	app.openExportDialog("")
	app.exports.format.Set("cURL")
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
	if !app.exports.open.Peek() {
		t.Fatal("export dialog did not open")
	}
	if app.exports.scopeMode.Peek() != "partial" {
		t.Errorf("scope mode = %q", app.exports.scopeMode.Peek())
	}
	if app.exports.collection.Peek() == "" {
		t.Error("collection was not prefilled")
	}
	if len(app.exports.selectedIDs.Peek()) == 0 {
		t.Error("no requests were prefilled from the folder")
	}
	for _, option := range app.exports.requestOptions {
		if strings.Contains(option.Label, "[") || strings.Contains(option.ID, "req_") && strings.Contains(option.Label, option.ID) {
			t.Errorf("request option exposes internal id: %q", option.Label)
		}
	}
}

func TestExportRequestScopeShowsMethodBadge(t *testing.T) {
	app, tt := newTestAppWithExport(t, nil, nil)
	app.openExportDialog("")
	app.exports.scopeMode.Set("partial")
	app.exports.pickerOpen.Set(true)
	tt.Frame()
	method := ""
	for _, option := range app.exports.requestOptions {
		if strings.HasSuffix(option.Label, "登录") {
			method = option.Method
			break
		}
	}
	if method == "" {
		t.Fatal("request option has no method")
	}
	if !tt.HasText(method) {
		t.Errorf("request picker does not show method %q", method)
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
		if strings.Contains(app.exports.error.Peek(), "保存失败") {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("export error = %q", app.exports.error.Peek())
}
