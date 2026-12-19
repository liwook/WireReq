package appui

import (
	"encoding/json"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
)

const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

func normalizeTheme(value string) string {
	switch value {
	case themeLight, themeDark:
		return value
	default:
		return themeSystem
	}
}

func themeSource(value string) mygo.ThemeSource {
	switch normalizeTheme(value) {
	case themeLight:
		return mygo.ThemeLight
	case themeDark:
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

var themeApplyEnabled bool

// EnableThemeApply lets the real app change MyGo's appearance. Headless UI
// tests keep it disabled because SetSource needs the native main loop.
func EnableThemeApply() {
	themeApplyEnabled = true
}

func applyThemePreference(value string) {
	if !themeApplyEnabled {
		return
	}
	mygo.Theme.SetSource(themeSource(value))
}

// InitialThemeSource reads the persisted theme before App.Run so the first
// window opens in the right appearance.
func InitialThemeSource(dataDir string) mygo.ThemeSource {
	st, err := store.Open(dataDir)
	if err != nil {
		return mygo.ThemeSystem
	}
	loaded, err := st.Load()
	if err != nil {
		return mygo.ThemeSystem
	}
	return themeSource(normalizeTheme(loaded.Workspace.Preferences.Theme))
}

func (a *App) tr(key string, args ...any) func() string {
	return i18n.L(key, args...)
}

func (a *App) trs(key string, args ...any) string {
	return i18n.S(key, args...)
}

func (a *App) preferencesSnapshot() workspace.Preferences {
	return workspace.Preferences{
		Language: string(a.language.Get()),
		Theme:    a.theme.Get(),
	}
}

func (a *App) setLanguage(value string) {
	lang := i18n.ParseLanguage(value)
	if a.language.Peek() != lang {
		a.language.Set(lang)
	}
}

func (a *App) setTheme(value string) {
	theme := normalizeTheme(value)
	if a.theme.Peek() != theme {
		a.theme.Set(theme)
	}
}

func (a *App) savePreferencesNow() {
	ws := a.snapshotWorkspace()
	raw, err := json.Marshal(ws)
	if err != nil {
		a.reportSaveError(err)
		return
	}
	if err := a.store.Save(ws); err != nil {
		a.reportSaveError(err)
		return
	}
	a.lastSaved = string(raw)
	a.lastSaveError = ""
	a.saveState.Set(i18n.S("已保存"))
}

func (a *App) installThemeWatcher() {
	light, dark := purpleThemes()
	ui.Current().SetThemes(light, dark)
	ui.Watch(a.theme.Get, func(value, _ string) {
		if value == a.appliedTheme {
			return
		}
		a.appliedTheme = value
		ui.Current().After(0, func() { applyThemePreference(value) })
		light, dark := purpleThemes()
		ui.Current().SetThemes(light, dark)
		a.savePreferencesNow()
	})
	ui.Watch(a.language.Get, func(value, _ i18n.Language) {
		if value == a.appliedLanguage {
			return
		}
		a.appliedLanguage = value
		i18n.SetLanguage(value)
		a.savePreferencesNow()
	})
	off := mygo.Theme.OnUpdated(func() {
		light, dark := purpleThemes()
		ui.Current().SetThemes(light, dark)
	})
	ui.OnCleanup(off)
}
