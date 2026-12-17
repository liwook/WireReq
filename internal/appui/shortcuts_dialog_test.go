package appui

import (
	"testing"
)

func TestShortcutsDialogFromSettings(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("快捷键说明"); err != nil {
		t.Fatal(err)
	}
	if !app.shortcutsOpen.Peek() {
		t.Fatal("shortcut dialog did not open")
	}
	for _, want := range []string{"快捷键", "Ctrl/Cmd + N", "新建请求", "导入集合"} {
		if !tt.HasText(want) {
			t.Errorf("shortcut dialog missing %q", want)
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if app.shortcutsOpen.Peek() {
		t.Fatal("shortcut dialog did not close")
	}
}
