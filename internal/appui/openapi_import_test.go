package appui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const importTestSpec = `{
  "openapi": "3.1.0",
  "info": {"title": "Imported Demo API"},
  "servers": [{"url": "https://import.example.com/v1"}],
  "paths": {
    "/things/{id}": {
      "get": {
        "summary": "Get thing",
        "parameters": [{"name": "id", "in": "path", "schema": {"type": "string"}}]
      }
    },
    "/things": {
      "post": {
        "summary": "Create thing",
        "requestBody": {
          "content": {
            "application/json": {
              "schema": {"$ref": "#/components/schemas/Thing"}
            }
          }
        }
      }
    }
  },
  "components": {
    "schemas": {
      "Thing": {"type": "object", "properties": {"name": {"type": "string"}}}
    }
  }
}`

func TestOpenAPIImportDropFile(t *testing.T) {
	app, tt := newTestApp(t)
	before := len(app.collections)
	path := filepath.Join(t.TempDir(), "dropped.yaml")
	if err := os.WriteFile(path, []byte(importTestSpec), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入集合"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("也可以把 OpenAPI 或 Postman 文件拖到这里") {
		t.Fatal("drop target hint is not shown")
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "OpenAPI 或 Postman 文件或 URL")
	if !ok {
		t.Fatal("source field not found")
	}
	at := ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2}

	if !tt.DropFiles(at, path, path) {
		t.Fatal("dialog did not accept multiple dropped files")
	}
	if got := app.importError.Peek(); got != "一次只能拖入一个导入文件" {
		t.Fatalf("multi-file error = %q", got)
	}
	if got := app.importSource.Peek(); got != "" {
		t.Fatalf("source after multi-file drop = %q, want empty", got)
	}

	if !tt.DropFiles(at, path) {
		t.Fatal("dialog did not accept the dropped file")
	}
	if got := app.importSource.Peek(); got != path {
		t.Fatalf("source after drop = %q, want %q", got, path)
	}
	if got := app.importError.Peek(); got != "" {
		t.Fatalf("import error after drop = %q", got)
	}

	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "dropped OpenAPI imported", func() bool {
		return len(app.collections) == before+1 && !app.importOpen.Peek()
	})
}

func TestOpenAPIImportDialog(t *testing.T) {
	app, tt := newTestApp(t)
	before := len(app.collections)
	path := filepath.Join(t.TempDir(), "api.json")
	if err := os.WriteFile(path, []byte(importTestSpec), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入集合"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("导入 API 文档") {
		t.Fatal("import dialog is not shown")
	}
	assertFieldInsideDialog(t, tt, "OpenAPI 或 Postman 文件或 URL")
	app.importSource.Set(path)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTextField, "OpenAPI 或 Postman 文件或 URL"); !ok || info.Value != path {
		t.Fatalf("source field = %+v, ok=%v", info, ok)
	}
	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "OpenAPI collection imported", func() bool {
		return len(app.collections) == before+1 && !app.importOpen.Peek()
	})
	imported := app.collections[len(app.collections)-1]
	if imported.name.Peek() != "Imported Demo API" {
		t.Fatalf("imported collection = %q", imported.name.Peek())
	}
	if len(imported.children) != 2 {
		t.Fatalf("imported request count = %d", len(imported.children))
	}
	if app.treeSelected.Peek() != imported.id {
		t.Fatalf("selected node = %q, want collection %q", app.treeSelected.Peek(), imported.id)
	}
	if !tt.HasText("Imported Demo API") || !tt.HasText("Create thing") {
		t.Fatal("imported collection is not shown in the tree")
	}
	if got := app.notice.Peek(); got != "已导入“Imported Demo API”，2 个请求" {
		t.Fatalf("notice = %q", got)
	}
	var created *request
	for _, request := range app.requests {
		if request.name.Peek() == "Create thing" {
			created = request
			break
		}
	}
	if created == nil {
		t.Fatal("imported request not added to the app")
	}
	if created.method.Peek() != "POST" || created.url.Peek() != "https://import.example.com/v1/things" {
		t.Fatalf("imported request = %s %s", created.method.Peek(), created.url.Peek())
	}
	if created.bodyMode.Peek() != bodyJSON || !strings.Contains(created.body.Buffer.String(), `"name": ""`) {
		t.Fatalf("imported body = %q, mode=%q", created.body.Buffer.String(), created.bodyMode.Peek())
	}
}

func assertFieldInsideDialog(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
	if !ok {
		t.Fatal("dialog panel not found")
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("dialog field %q not found", label)
	}
	if field.Bounds.X < dialog.Bounds.X ||
		field.Bounds.X+field.Bounds.W > dialog.Bounds.X+dialog.Bounds.W {
		t.Fatalf("dialog field %q is outside the panel: field=%+v dialog=%+v", label, field.Bounds, dialog.Bounds)
	}
	if field.Bounds.Y < dialog.Bounds.Y ||
		field.Bounds.Y+field.Bounds.H > dialog.Bounds.Y+dialog.Bounds.H {
		t.Fatalf("dialog field %q is outside the panel: field=%+v dialog=%+v", label, field.Bounds, dialog.Bounds)
	}
}

func TestOpenAPIImportErrorStaysInDialog(t *testing.T) {
	app, tt := newTestApp(t)
	path := filepath.Join(t.TempDir(), "api.yaml")
	if err := os.WriteFile(path, []byte("openapi: 2.0.0\ninfo:\n  title: Old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入集合"); err != nil {
		t.Fatal(err)
	}
	app.importSource.Set(path)
	tt.Frame()
	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "OpenAPI import error", func() bool {
		return app.importError.Peek() != "" && !app.importBusy.Peek()
	})
	if !app.importOpen.Peek() {
		t.Fatal("import dialog closed after an error")
	}
	if got := app.importError.Peek(); !strings.Contains(got, "仅支持 OpenAPI 3.0 和 3.1") {
		t.Fatalf("import error = %q", got)
	}
	if !tt.HasText(app.importError.Peek()) {
		t.Fatal("import error is not shown")
	}
}

func TestLoadImportSourceURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/spec.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(importTestSpec))
	}))
	t.Cleanup(server.Close)

	data, err := loadImportSource(server.URL + "/spec.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != importTestSpec {
		t.Fatal("downloaded spec does not match")
	}
	if _, err := loadImportSource(server.URL + "/missing"); err == nil {
		t.Fatal("missing URL did not fail")
	}
}
