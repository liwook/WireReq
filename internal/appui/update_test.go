package appui

import (
	"testing"

	"github.com/liwook/WireReq/internal/updatecheck"
)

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
