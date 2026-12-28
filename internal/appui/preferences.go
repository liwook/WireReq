package appui

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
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

func loadInitialPreferences(dataDir string) (workspace.Preferences, bool) {
	st, err := store.Open(dataDir)
	if err != nil {
		return workspace.Preferences{}, false
	}
	loaded, err := st.Load()
	if err != nil {
		return workspace.Preferences{}, false
	}
	return loaded.Workspace.Preferences, true
}

// InitialThemeSource reads the persisted theme before App.Run so the first
// window opens in the right appearance.
func InitialThemeSource(dataDir string) mygo.ThemeSource {
	prefs, ok := loadInitialPreferences(dataDir)
	if !ok {
		return mygo.ThemeSystem
	}
	return themeSource(normalizeTheme(prefs.Theme))
}

func InitialLanguage(dataDir string) i18n.Language {
	prefs, ok := loadInitialPreferences(dataDir)
	if !ok {
		return i18n.Chinese
	}
	return i18n.ParseLanguage(prefs.Language)
}

func InitialOnWindowClose(dataDir string) string {
	prefs, ok := loadInitialPreferences(dataDir)
	if !ok {
		return closeExit
	}
	return normalizeOnWindowClose(prefs.OnWindowClose)
}

func (a *App) preferencesSnapshot() workspace.Preferences {
	return workspace.Preferences{
		Language:         string(a.language.Peek()),
		Theme:            a.theme.Peek(),
		Accent:           a.accent.Peek(),
		Background:       a.background.Peek(),
		FontScale:        a.fontScale.Peek(),
		RequestTimeoutMs: int64Pointer(a.requestTimeoutMs.Peek()),
		FollowRedirects:  boolPointer(a.followRedirects.Peek()),
		NoCacheHeaders:   a.noCacheHeaders.Peek(),
		OnWindowClose:    a.onWindowClose.Peek(),
		Density:          a.density.Peek(),
		PanelWidths: workspace.PanelWidths{
			Sidebar:       a.sidebarWidth.Peek(),
			RequestHeight: a.requestHeight.Peek(),
		},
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

func (a *App) setAccent(value string) {
	accent := normalizeAccent(value)
	if a.accent.Peek() != accent {
		a.accent.Set(accent)
	}
}

func (a *App) setBackground(value string) {
	background := normalizeBackground(value)
	if a.background.Peek() != background {
		a.background.Set(background)
	}
}

func (a *App) setFontScale(value float64) {
	scale := clampFontScale(value)
	if a.fontScale.Peek() != scale {
		a.fontScale.Set(scale)
	}
}

func (a *App) setDensity(value string) {
	density := normalizeDensity(value)
	if a.density.Peek() != density {
		a.density.Set(density)
	}
}

func (a *App) setRequestTimeoutMs(value int64) {
	if value < 0 {
		value = 0
	}
	if a.requestTimeoutMs.Peek() != value {
		a.requestTimeoutMs.Set(value)
	}
	if a.timeoutDraft.Peek() != strconv.FormatInt(value, 10) {
		a.timeoutDraft.Set(strconv.FormatInt(value, 10))
	}
}

func (a *App) setOnWindowClose(value string) {
	close := normalizeOnWindowClose(value)
	if a.onWindowClose.Peek() != close {
		a.onWindowClose.Set(close)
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
}

func httpOptionsFromPreferences(prefs workspace.Preferences) httpengine.Options {
	timeout := time.Duration(*prefs.RequestTimeoutMs) * time.Millisecond
	if timeout == 0 {
		timeout = -1
	}
	return httpengine.Options{
		UserAgent:       "WireReq",
		Timeout:         timeout,
		FollowRedirects: prefs.FollowRedirects,
		NoCacheHeaders:  prefs.NoCacheHeaders,
	}
}

func (a *App) rebuildHTTPClient() {
	jar := a.httpClient.Jar()
	a.httpClient.CloseIdleConnections()
	opts := httpOptionsFromPreferences(a.preferencesSnapshot())
	opts.Jar = jar
	a.httpClient = httpengine.New(opts)
}

func (a *App) applyFontScaleToEditors() {
	size := editorFontSize()
	for _, req := range a.requests {
		if req.body != nil {
			req.body.Font.Size = size
		}
		for _, variant := range req.variants.Peek() {
			if variant != nil && variant.ed != nil {
				variant.ed.Font.Size = size
			}
		}
		if live := req.live.Peek(); live != nil && live.ed != nil {
			live.ed.Font.Size = size
		}
		if selected := req.selected.Peek(); selected != nil && selected.ed != nil {
			selected.ed.Font.Size = size
		}
	}
}

func (a *App) updateAppearance() {
	prefs := a.preferencesSnapshot()
	setFontScale(prefs.FontScale)
	setDensity(prefs.Density)
	light, dark := buildThemes(prefs)
	ui.Current().SetThemes(light, dark)
	applyThemePreference(prefs.Theme)
	a.applyFontScaleToEditors()
}

func (a *App) installThemeWatcher() {
	a.updateAppearance()
	ui.Watch(a.theme.Get, func(value, _ string) {
		if value == a.appliedTheme {
			return
		}
		a.appliedTheme = value
		ui.Current().After(0, func() { applyThemePreference(value) })
		a.updateAppearance()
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
	onAppearanceChange := func() {
		key := a.appearanceKey()
		if key == a.appliedAppearance {
			return
		}
		a.appliedAppearance = key
		a.updateAppearance()
		a.savePreferencesNow()
	}
	ui.Watch(a.accent.Get, func(string, string) { onAppearanceChange() })
	ui.Watch(a.background.Get, func(string, string) { onAppearanceChange() })
	ui.Watch(a.fontScale.Get, func(float64, float64) { onAppearanceChange() })
	ui.Watch(func() string {
		return strconv.FormatInt(a.requestTimeoutMs.Get(), 10) + "/" +
			strconv.FormatBool(a.followRedirects.Get()) + "/" +
			strconv.FormatBool(a.noCacheHeaders.Get())
	}, func(_, _ string) {
		a.rebuildHTTPClient()
		a.savePreferencesNow()
	})
	ui.Watch(a.timeoutDraft.Get, func(value, _ string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		ms, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || ms < 0 {
			return
		}
		a.setRequestTimeoutMs(ms)
	})
	ui.Watch(a.onWindowClose.Get, func(value, _ string) {
		a.savePreferencesNow()
	})
	ui.Watch(a.density.Get, func(value, _ string) {
		a.updateAppearance()
		a.savePreferencesNow()
	})
	// Panel widths change on every pointer move while a divider is dragged.
	// Debounce the full workspace save so dragging stays smooth, and flush
	// the last size when the window closes.
	var panelSaveCancel func()
	ui.Watch(func() string {
		return strconv.FormatFloat(float64(a.sidebarWidth.Get()), 'f', 1, 32) + "/" +
			strconv.FormatFloat(float64(a.requestHeight.Get()), 'f', 1, 32)
	}, func(_, _ string) {
		if panelSaveCancel != nil {
			panelSaveCancel()
		}
		panelSaveCancel = ui.Current().After(400*time.Millisecond, func() {
			panelSaveCancel = nil
			a.savePreferencesNow()
		})
	})
	ui.OnCleanup(func() {
		if panelSaveCancel != nil {
			panelSaveCancel()
			panelSaveCancel = nil
			a.savePreferencesNow()
		}
	})
	off := mygo.Theme.OnUpdated(func() { a.updateAppearance() })
	ui.OnCleanup(off)
}

func (a *App) appearanceKey() string {
	prefs := a.preferencesSnapshot()
	return prefs.Accent + "/" + prefs.Background + "/" +
		strconv.FormatFloat(prefs.FontScale, 'f', 2, 64)
}
