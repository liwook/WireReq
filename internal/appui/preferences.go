package appui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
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

// StartupPreferences is the persisted state needed before the window opens:
// theme, language and window-close behavior.
type StartupPreferences struct {
	Theme         mygo.ThemeSource
	Language      i18n.Language
	OnWindowClose string
}

// Prepared is the workspace read once before the window opens. Passing it to
// New avoids reading workspace.json a second time during startup.
type Prepared struct {
	store  *store.Store
	loaded store.LoadResult
}

// Prepare reads the persisted workspace once. The returned preferences drive
// the first window; the Prepared value lets New reuse the loaded workspace.
func Prepare(dataDir string) (*Prepared, StartupPreferences) {
	def := StartupPreferences{
		Theme:         mygo.ThemeSystem,
		Language:      i18n.Chinese,
		OnWindowClose: closeExit,
	}
	st, err := store.Open(dataDir)
	if err != nil {
		return &Prepared{}, def
	}
	loaded, err := st.Load()
	if err != nil {
		return &Prepared{}, def
	}
	prefs := loaded.Workspace.Preferences
	return &Prepared{store: st, loaded: loaded}, StartupPreferences{
		Theme:         themeSource(normalizeTheme(prefs.Theme)),
		Language:      i18n.ParseLanguage(prefs.Language),
		OnWindowClose: normalizeOnWindowClose(prefs.OnWindowClose),
	}
}

// preferencesSnapshot reads the current preferences. Non-width fields use Get
// so the autosave watcher follows them; panel widths are read once with Peek
// and saved by their own debounced watcher, because they change on every
// pointer move while a divider is dragged.
func (a *App) preferencesSnapshot() workspace.Preferences {
	return workspace.Preferences{
		Language:         string(a.language.Get()),
		Theme:            a.theme.Get(),
		Accent:           a.accent.Get(),
		Background:       a.background.Get(),
		FontScale:        a.fontScale.Get(),
		RequestTimeoutMs: int64Pointer(a.requestTimeoutMs.Get()),
		FollowRedirects:  boolPointer(a.followRedirects.Get()),
		NoCacheHeaders:   a.noCacheHeaders.Get(),
		OnWindowClose:    a.onWindowClose.Get(),
		Density:          a.density.Get(),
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
	prefs := ui.Untrack(a.preferencesSnapshot)
	setFontScale(prefs.FontScale)
	setDensity(prefs.Density)
	light, dark := buildThemes(prefs)
	ui.Current().SetThemes(light, dark)
	applyThemePreference(prefs.Theme)
	a.applyFontScaleToEditors()
}

// panelSaveDelay debounces panel width saves while a divider is dragged.
const panelSaveDelay = 400 * time.Millisecond

func (a *App) installThemeWatcher() {
	ctx := ui.Current()
	a.updateAppearance()
	ui.Watch(a.theme.Get, func(value, _ string) {
		if value == a.appliedTheme {
			return
		}
		a.appliedTheme = value
		ui.Current().After(0, func() { applyThemePreference(value) })
		a.updateAppearance()
	})
	ui.Watch(a.language.Get, func(value, _ i18n.Language) {
		if value == a.appliedLanguage {
			return
		}
		a.appliedLanguage = value
		i18n.SetLanguage(value)
	})
	onAppearanceChange := func() {
		key := a.appearanceKey()
		if key == a.appliedAppearance {
			return
		}
		a.appliedAppearance = key
		a.updateAppearance()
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
	ui.Watch(a.density.Get, func(value, _ string) {
		a.updateAppearance()
	})
	// Panel widths change on every pointer move while a divider is dragged:
	// debounce a save with the context captured while installing the watcher.
	var panelSaveCancel func()
	ui.Watch(func() string {
		return strconv.FormatFloat(float64(a.sidebarWidth.Get()), 'f', 1, 32) + "/" +
			strconv.FormatFloat(float64(a.requestHeight.Get()), 'f', 1, 32)
	}, func(_, _ string) {
		if panelSaveCancel != nil {
			panelSaveCancel()
		}
		panelSaveCancel = ctx.After(panelSaveDelay, func() {
			panelSaveCancel = nil
			a.saveAsync(ctx)
		})
	})
	ui.OnCleanup(func() {
		if panelSaveCancel != nil {
			panelSaveCancel()
			panelSaveCancel = nil
			a.flushSave()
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

var (
	preferencesDialogStyle = s.Of(s.Width(520), s.Gap(12), s.Padding(4))
)

func segmentedChoice[T comparable](values []T, labels []string, current *ui.Signal[T], label string) *ui.ChoiceElement {
	indexOf := func(v T) int {
		for i := range values {
			if values[i] == v {
				return i
			}
		}
		return 0
	}
	idx := ui.NewSignal(indexOf(current.Peek()))
	ui.Watch(idx.Get, func(i, _ int) {
		if i >= 0 && i < len(values) {
			current.Set(values[i])
		}
	})
	ui.Watch(func() int { return indexOf(current.Get()) }, func(i, _ int) {
		if i != idx.Peek() {
			idx.Set(i)
		}
	})
	ch := ui.Segmented(idx, labels...)
	ch.Label(label)
	return ch
}

func settingsChoiceRows[T any](items []T, perRow int, makeChoice func(T) ui.Element) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		for start := 0; start < len(items); start += perRow {
			end := min(start+perRow, len(items))
			ui.Row().Style(s.Gap(6)).Children(func() {
				for _, item := range items[start:end] {
					makeChoice(item)
				}
			})
		}
	})
}

func (a *App) appearanceSettingsPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		a.settingsRow("界面语言", "选择应用显示语言。", func() {
			segmentedChoice(
				[]i18n.Language{i18n.Chinese, i18n.English},
				[]string{locales.Msg0418(), "English"},
				a.language,
				locales.Msg0419(),
			)
		})
		a.settingsRow("主题", "跟随系统会自动响应系统外观变化。", func() {
			segmentedChoice(
				[]string{themeSystem, themeLight, themeDark},
				[]string{locales.Msg0423(), locales.Msg0421(), locales.Msg0422()},
				a.theme,
				locales.Msg0420(),
			)
		})
		a.settingsRow("背景", "选择界面背景。", func() {
			a.backgroundSettings()
		})
		a.settingsRow("主色", "选择按钮和选中态颜色。", func() {
			a.accentSettings()
		})
		a.settingsRow("字体大小", "调整界面文字大小。", func() {
			a.fontSizeSettings()
		})
		a.settingsRow("密度", "调整列表和间距。", func() {
			a.densitySettings()
		})
		a.settingsRow("面板宽度", "恢复默认侧栏和分隔位置。", func() {
			a.panelSettings()
		})
	})
}

func (a *App) backgroundSettings() {
	items := []struct{ key, label string }{
		{backgroundStandard, "标准"}, {backgroundCharcoal, "深灰"},
		{backgroundBlack, "纯黑"}, {backgroundLight, "浅色"}, {backgroundSepia, "米色"},
	}
	settingsChoiceRows(items, 5, func(item struct{ key, label string }) ui.Element {
		key := item.key
		return ui.Button("").Label(locales.BySource(item.label)).Tooltip(locales.BySource(item.label)).
			OnClick(func() { a.setBackground(key) }).
			Style(settingsChoiceStyle(func() bool { return a.background.Get() == key }), s.Width(56), s.Height(50), s.Padding(5)).
			Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(3)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(14), s.Radius(4), s.Background(backgroundPreview(key)))
					ui.Text(locales.BySource(item.label)).Style(s.FontSize(10), s.SingleLine(true))
				})
			})
	})
}

func (a *App) accentSettings() {
	items := []struct{ key, label string }{
		{accentPurple, "紫"}, {accentBlue, "蓝"}, {accentCyan, "青"},
		{accentGreen, "绿"}, {accentOrange, "橙"}, {accentPink, "粉"},
	}
	settingsChoiceRows(items, 6, func(item struct{ key, label string }) ui.Element {
		key := item.key
		return ui.Button("").Label(locales.BySource(item.label)).Tooltip(locales.BySource(item.label)).
			OnClick(func() { a.setAccent(key) }).
			Style(settingsChoiceStyle(func() bool { return a.accent.Get() == key }), s.Width(22), s.Height(22), s.Radius(11), s.Padding(0)).
			Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(10), s.Background(accentPreview(key)))
			})
	})
}

func (a *App) fontSizeSettings() {
	ui.Row().Style(settingsControlStyle).Children(func() {
		ui.StepSlider(a.fontScale, fontScaleMin, fontScaleMax, 0.1).Label(locales.Msg0450).Style(s.Width(150), s.MinWidth(120))
		ui.DynamicOn(a.fontScale.Get, func(value float64) {
			ui.Text(fmt.Sprintf("%.0f%%", value*100)).Style(s.Width(42), s.Align(s.End))
		})
		ui.Button(locales.Msg0451).OnClick(func() { a.setFontScale(defaultFontScale) }).Style(settingsCompactButtonStyle)
	})
}

func (a *App) densitySettings() {
	segmentedChoice(
		[]string{densityStandard, densityCompact},
		[]string{locales.Msg0439(), locales.Msg0468()},
		a.density,
		locales.Msg0467(),
	)
}

func (a *App) panelSettings() {
	ui.Button(locales.Msg0471).OnClick(func() {
		a.sidebarWidth.Set(sidebarWidthDefault)
		a.requestHeight.Set(requestHeightDefault)
	}).Style(settingsCompactButtonStyle)
}

// preferencesDialog keeps the legacy entry point working; the settings center
// now renders the same appearance controls in row layout.
func (a *App) preferencesDialog() {
	ui.Dialog(a.preferencesOpen, func(_ ui.Element) {
		ui.Column().Style(preferencesDialogStyle).Children(func() {
			a.appearanceSettingsPage()
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(locales.Msg0425).Label(locales.Msg0426).
					OnClick(func() { a.preferencesOpen.Set(false) }).
					Style(responseLiveButtonStyle)
			})
		})
	})
}
