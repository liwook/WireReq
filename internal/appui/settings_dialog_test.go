package appui

import "testing"

func TestSettingsDialogNavigation(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog did not open")
	}
	if app.settingsPage.Peek() != settingsPageAppearance {
		t.Fatalf("initial settings page = %q", app.settingsPage.Peek())
	}
	if err := tt.Click("通用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.settingsPage.Peek() != settingsPageGeneral {
		t.Fatalf("settings page = %q", app.settingsPage.Peek())
	}
	for _, want := range []string{"请求", "Headers", "其他", "请求超时时间", "自动跟随重定向"} {
		if !tt.HasText(want) {
			t.Errorf("general page missing %q", want)
		}
	}
}
