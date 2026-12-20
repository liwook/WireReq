package appui

import (
	"testing"
)

func TestShortcutsShownDirectlyInSettings(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("快捷键说明"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed")
	}
	if app.shortcutsOpen.Peek() {
		t.Fatal("shortcut dialog should not open")
	}
	for _, want := range []string{"Ctrl/Cmd + N", "新建请求", "Ctrl/Cmd + I", "导入集合"} {
		if !tt.HasText(want) {
			t.Errorf("settings shortcut page missing %q", want)
		}
	}
}
