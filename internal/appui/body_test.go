package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func chooseBodyMode(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "Body 类型")
	if !ok {
		t.Fatal("body mode select not found")
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	if err := tt.Click(want); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func TestBodyTypePanelsAndPersistence(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}

	chooseBodyMode(t, tt, "表单")
	if req.bodyMode.Peek() != bodyForm {
		t.Fatalf("body mode = %q, want form", req.bodyMode.Peek())
	}
	if err := tt.Click("添加一行"); err != nil {
		t.Fatal(err)
	}
	rows := req.form.rows.Peek()
	if len(rows) != 1 {
		t.Fatalf("form rows = %d, want 1", len(rows))
	}
	rows[0].key.Set("name")
	rows[0].value.Set("Ada")

	chooseBodyMode(t, tt, "Multipart")
	if req.bodyMode.Peek() != bodyMultipart {
		t.Fatalf("body mode = %q, want multipart", req.bodyMode.Peek())
	}
	if err := tt.Click("添加文本字段"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("添加文件"); err != nil {
		t.Fatal(err)
	}
	parts := req.multipart.parts.Peek()
	if len(parts) != 2 {
		t.Fatalf("multipart parts = %d, want 2", len(parts))
	}
	if parts[0].kind.Peek() != multipartText || parts[1].kind.Peek() != multipartFile {
		t.Fatalf("multipart kinds = %q, %q", parts[0].kind.Peek(), parts[1].kind.Peek())
	}
	parts[0].name.Set("comment")
	parts[0].value.Set("hello")
	parts[1].name.Set("upload")
	parts[1].filePath.Set("/tmp/upload.txt")
	parts[1].contentType.Set("text/plain")

	chooseBodyMode(t, tt, "二进制")
	if req.bodyMode.Peek() != bodyBinary {
		t.Fatalf("body mode = %q, want binary", req.bodyMode.Peek())
	}
	req.binaryPath.Set("/tmp/payload.bin")
	tt.Frame()

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: newMemorySecrets()})
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.requests[req.id]
	if got == nil {
		t.Fatalf("request %q was not persisted", req.id)
	}
	if got.bodyMode.Peek() != bodyBinary {
		t.Errorf("reloaded body mode = %q", got.bodyMode.Peek())
	}
	formRows := got.form.rows.Peek()
	if len(formRows) != 1 || formRows[0].key.Peek() != "name" || formRows[0].value.Peek() != "Ada" {
		t.Errorf("persisted form rows = %+v", formRows)
	}
	mparts := got.multipart.parts.Peek()
	if len(mparts) != 2 {
		t.Fatalf("persisted multipart parts = %d, want 2", len(mparts))
	}
	if mparts[0].name.Peek() != "comment" || mparts[0].value.Peek() != "hello" || mparts[0].kind.Peek() != multipartText {
		t.Errorf("persisted text part = %+v", mparts[0])
	}
	if mparts[1].name.Peek() != "upload" || mparts[1].filePath.Peek() != "/tmp/upload.txt" || mparts[1].contentType.Peek() != "text/plain" || mparts[1].kind.Peek() != multipartFile {
		t.Errorf("persisted file part = %+v", mparts[1])
	}
	if got.binaryPath.Peek() != "/tmp/payload.bin" {
		t.Errorf("persisted binary path = %q", got.binaryPath.Peek())
	}
}
