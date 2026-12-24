package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/locales"
)

var (
	preferencesDialogStyle     = s.Of(s.Width(520), s.Gap(12), s.Padding(4))
	preferencesGroupStyle      = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 12), s.Radius(10), s.Gap(8), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1))
	preferencesGroupTitleStyle = s.Of(fontSize(14), s.FontWeight(s.Semibold))
	preferencesHintStyle       = s.Of(fontSize(12), s.TextColor(secondaryTextColor))
	preferencesRadioStyle      = s.Of(s.Height(30), s.Padding(0, 4))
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
