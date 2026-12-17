package appui

import (
	"testing"

	"github.com/liwook/WireReq/internal/updatecheck"
)

func TestAboutDialogShowsVersionAndUpdateCheck(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("关于 WireReq"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.aboutOpen.Peek() {
		t.Fatal("about dialog did not open")
	}
	for _, want := range []string{"WireReq", "版本", "检查更新"} {
		if !tt.HasText(want) {
			t.Errorf("about dialog missing %q", want)
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if app.aboutOpen.Peek() {
		t.Fatal("about dialog did not close")
	}
}

func TestUpdateDialogShowsRelease(t *testing.T) {
	app, tt := newTestApp(t)
	app.updateInfo.Set(&updatecheck.Release{
		Version: "9.9.9",
		Notes:   "测试更新说明",
		URL:     "https://example.com/release",
	})
	app.updateOpen.Set(true)
	tt.Frame()
	for _, want := range []string{"发现新版本", "9.9.9", "测试更新说明", "去下载", "稍后"} {
		if !tt.HasText(want) {
			t.Errorf("update dialog missing %q", want)
		}
	}
	if err := tt.Click("稍后"); err != nil {
		t.Fatal(err)
	}
	if app.updateOpen.Peek() {
		t.Fatal("dialog did not close")
	}
}
