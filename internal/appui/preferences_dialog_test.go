package appui

import (
	"testing"

	"github.com/liwook/WireReq/internal/i18n"
)

func TestEnglishUILabelsUpdateImmediately(t *testing.T) {
	old := i18n.Current.Peek()
	t.Cleanup(func() { i18n.SetLanguage(old) })

	app, tt := newEmptyTestApp(t)
	app.setLanguage("en-US")
	tt.Frame()
	tt.Frame()

	if !tt.HasText("No open requests") {
		t.Error("English empty state is missing")
	}
	if app.trs("保存文件") != "Save file" {
		t.Errorf("translated save title = %q", app.trs("保存文件"))
	}
}

func TestPreferencesDialogSwitchesLanguageAndTheme(t *testing.T) {
	old := i18n.Current.Peek()
	t.Cleanup(func() { i18n.SetLanguage(old) })

	app, tt := newEmptyTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("外观"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog did not open")
	}
	if app.settingsPage.Peek() != settingsPageAppearance {
		t.Fatalf("settings page = %q", app.settingsPage.Peek())
	}
	for _, want := range []string{"外观", "语言", "简体中文", "主题", "跟随系统"} {
		if !tt.HasText(want) {
			t.Errorf("preferences dialog missing %q", want)
		}
	}

	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.language.Peek() != i18n.English {
		t.Errorf("language = %q", app.language.Peek())
	}

	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.theme.Peek() != themeDark {
		t.Errorf("theme = %q", app.theme.Peek())
	}

	if err := tt.Click("Close settings"); err != nil {
		t.Fatal(err)
	}
	if app.settingsOpen.Peek() {
		t.Fatal("settings dialog did not close")
	}
}
