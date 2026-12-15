package appui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const postmanImportSpec = `{
  "info": {
    "name": "Postman 演示",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "variable": [
    {"key": "baseUrl", "value": "https://postman.example.com"}
  ],
  "item": [
    {"name": "用户", "item": [
      {"name": "获取用户", "request": {
        "method": "GET",
        "url": "{{baseUrl}}/v1/users",
        "header": [{"key": "Accept", "value": "application/json"}]
      }},
      {"name": "创建用户", "request": {
        "method": "POST",
        "url": "{{baseUrl}}/v1/users",
        "body": {"mode": "raw", "raw": "{\"name\":\"Ada\"}", "options": {"raw": {"language": "json"}}}
      }}
    ]}
  ]
}`

func TestPostmanImportPathAndEnvironment(t *testing.T) {
	app, tt := newTestApp(t)
	beforeCollections := len(app.collections)
	beforeEnvironments := len(app.envs.Peek())
	path := filepath.Join(t.TempDir(), "demo.postman.json")
	if err := os.WriteFile(path, []byte(postmanImportSpec), 0o600); err != nil {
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
	waitForUI(t, tt, "Postman collection imported", func() bool {
		return len(app.collections) == beforeCollections+1 && !app.importOpen.Peek()
	})

	imported := app.collections[len(app.collections)-1]
	if imported.name.Peek() != "Postman 演示" {
		t.Fatalf("imported collection = %q", imported.name.Peek())
	}
	if len(app.envs.Peek()) != beforeEnvironments+1 {
		t.Fatalf("environments = %d, want %d", len(app.envs.Peek()), beforeEnvironments+1)
	}
	env := app.activeEnvironment()
	if env == nil || env.name.Peek() != "Postman 演示" {
		t.Fatalf("active environment = %+v", env)
	}
	variables := env.variables.Peek()
	if len(variables) != 1 || variables[0].name.Peek() != "baseUrl" || variables[0].value.Peek() != "https://postman.example.com" {
		t.Fatalf("imported environment variables = %+v", variables)
	}

	var created *request
	for _, req := range app.requests {
		if req.name.Peek() == "创建用户" {
			created = req
			break
		}
	}
	if created == nil || created.method.Peek() != "POST" || created.bodyMode.Peek() != bodyJSON {
		t.Fatalf("created request = %+v", created)
	}
}

func TestPostmanImportDropAndWarnings(t *testing.T) {
	doc := strings.Replace(postmanImportSpec, `"method": "GET",`, `"method": "GET", "event": [{"listen":"test","script":{"exec":["pm.test('x',()=>{})"]}}],`, 1)
	path := filepath.Join(t.TempDir(), "warn.postman.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}

	app, tt := newTestApp(t)
	beforeCollections := len(app.collections)
	if err := tt.Click("导入集合"); err != nil {
		t.Fatal(err)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "OpenAPI 或 Postman 文件或 URL")
	if !ok {
		t.Fatal("import field not found")
	}
	at := ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2}
	if !tt.DropFiles(at, path) {
		t.Fatal("import dialog did not accept dropped Postman file")
	}
	if got := app.importSource.Peek(); got != path {
		t.Fatalf("import source = %q, want %q", got, path)
	}
	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "Postman import warnings", func() bool {
		return len(app.collections) == beforeCollections+1 && app.importDone.Peek()
	})
	if !app.importOpen.Peek() {
		t.Fatal("dialog closed despite warnings")
	}
	if !strings.Contains(app.importSummary.Peek(), "已导入") {
		t.Fatalf("import summary = %q", app.importSummary.Peek())
	}
	warnings := app.importWarnings.Peek()
	if warnings == "" || !strings.Contains(warnings, "脚本") {
		t.Fatalf("import warnings = %q", warnings)
	}
	if !tt.HasText("导入提示：") || !tt.HasText("脚本") {
		t.Fatal("warnings are not shown in the dialog")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "关闭"); !ok {
		t.Fatal("close button is not shown after importing with warnings")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.importOpen.Peek() {
		t.Fatal("dialog did not close after pressing 关闭")
	}
}
