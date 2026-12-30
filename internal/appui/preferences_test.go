package appui

import (
	"testing"

	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

func TestPreferencesDefaultAndNormalize(t *testing.T) {
	app, _ := newEmptyTestApp(t)
	if app.language.Peek() != i18n.Chinese {
		t.Errorf("default language = %q", app.language.Peek())
	}
	if app.theme.Peek() != themeSystem {
		t.Errorf("default theme = %q", app.theme.Peek())
	}

	ws := testWorkspaceData()
	ws.Preferences = workspace.Preferences{Language: "fr-FR", Theme: "neon"}
	dir := writeTestWorkspace(t, ws)
	app, _ = newTestAppAt(t, dir, false)
	if app.language.Peek() != i18n.Chinese {
		t.Errorf("invalid language = %q", app.language.Peek())
	}
	if app.theme.Peek() != themeSystem {
		t.Errorf("invalid theme = %q", app.theme.Peek())
	}

	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	prefs := loaded.Workspace.Preferences
	if prefs.Language != "zh-CN" || prefs.Theme != "system" || prefs.Accent != accentPurple ||
		prefs.Background != backgroundStandard || prefs.FontScale != defaultFontScale ||
		prefs.RequestTimeoutMs == nil || *prefs.RequestTimeoutMs != defaultRequestTimeoutMs ||
		prefs.FollowRedirects == nil || !*prefs.FollowRedirects ||
		prefs.OnWindowClose != closeExit || prefs.Density != densityStandard {
		t.Errorf("normalized preferences = %+v", prefs)
	}
}

func TestPreferencesApplyAndPersist(t *testing.T) {
	old := i18n.Current()
	t.Cleanup(func() { i18n.SetLanguage(old) })

	app, tt := newEmptyTestApp(t)
	app.setLanguage("en-US")
	app.setTheme("dark")
	tt.Frame()
	tt.Frame()

	if app.language.Peek() != i18n.English {
		t.Errorf("language = %q", app.language.Peek())
	}
	if app.theme.Peek() != themeDark {
		t.Errorf("theme = %q", app.theme.Peek())
	}
	if got := locales.Msg0001(); got != "Save file" {
		t.Errorf("translated title = %q", got)
	}

	st, err := store.Open(app.store.Dir())
	if err != nil {
		t.Fatal(err)
	}
	app.flushSave()
	loaded, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	prefs := loaded.Workspace.Preferences
	if prefs.Language != "en-US" || prefs.Theme != "dark" {
		t.Errorf("persisted preferences = %+v", prefs)
	}
}

func TestThemeSourceMapping(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", "system"},
		{"system", "system"},
		{"light", "light"},
		{"dark", "dark"},
		{"neon", "system"},
	}
	for _, tt := range tests {
		if got := string(themeSource(tt.in)); got != tt.want {
			t.Errorf("themeSource(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPrepareReadsStartupPreferences(t *testing.T) {
	old := i18n.Current()
	t.Cleanup(func() { i18n.SetLanguage(old) })

	ws := testWorkspaceData()
	ws.Preferences = workspace.Preferences{Language: string(i18n.English), Theme: themeDark, OnWindowClose: closeAsk}
	dir := writeTestWorkspace(t, ws)

	prepared, startup := Prepare(dir)
	if string(startup.Theme) != themeDark || startup.Language != i18n.English || startup.OnWindowClose != closeAsk {
		t.Fatalf("startup = %+v", startup)
	}
	app, err := New(Options{Prepared: prepared, Secrets: newMemorySecrets()})
	if err != nil {
		t.Fatal(err)
	}
	if len(app.requests) != 5 {
		t.Errorf("loaded requests = %d, want 5", len(app.requests))
	}
	if app.theme.Peek() != themeDark || app.language.Peek() != i18n.English {
		t.Errorf("app preferences = %q/%q", app.theme.Peek(), app.language.Peek())
	}
}
func TestEnglishUILabelsUpdateImmediately(t *testing.T) {
	old := i18n.Current()
	t.Cleanup(func() { i18n.SetLanguage(old) })

	app, tt := newEmptyTestApp(t)
	app.setLanguage("en-US")
	tt.Frame()
	tt.Frame()

	if !tt.HasText("No open requests") {
		t.Error("English empty state is missing")
	}
	if locales.Msg0001() != "Save file" {
		t.Errorf("translated save title = %q", locales.Msg0001())
	}
}

func TestPreferencesDialogSwitchesLanguageAndTheme(t *testing.T) {
	old := i18n.Current()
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

	if err := tt.Click("Dark"); err != nil {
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
