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
