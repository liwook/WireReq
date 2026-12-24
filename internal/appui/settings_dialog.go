package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
)

const (
	settingsPageAppearance = "appearance"
	settingsPageGeneral    = "general"
	settingsPageShortcuts  = "shortcuts"
	settingsPageAbout      = "about"
	settingsPageImport     = "import"
	settingsPageAgent      = "agent"
)

type settingsNavItem struct {
	key   string
	label string
	icon  *ui.SVG
}

type settingsNavGroup struct {
	label string
	items []settingsNavItem
}

var settingsNavGroups = []settingsNavGroup{
	{"界面", []settingsNavItem{
		{settingsPageAppearance, "外观", appearanceIcon},
		{settingsPageGeneral, "通用", gearIcon},
	}},
	{"工具", []settingsNavItem{
		{settingsPageShortcuts, "快捷键说明", keyboardIcon},
		{settingsPageImport, "导入集合", importIcon},
		{settingsPageAgent, "Agent 集成", terminalIcon},
	}},
	{"应用", []settingsNavItem{
		{settingsPageAbout, "关于 WireReq", infoIcon},
	}},
}

var (
	settingsDialogStyle        = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0))
	settingsNavStyle           = s.Of(s.Width(190), s.NoShrink(true), s.Height(s.Fill), s.Padding(14, 10), s.Gap(6), s.Background(s.Palette.Surface))
	settingsContentStyle       = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(0, 24), s.Gap(0))
	settingsTitleStyle         = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	settingsSectionStyle       = s.Of(s.FontSize(14), s.FontWeight(s.Semibold))
	settingsHintStyle          = s.Of(s.FontSize(12), s.TextColor(secondaryTextColor))
	settingsCardStyle          = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Padding(12, 14), s.Radius(10), s.Gap(10), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1))
	settingsGroupStyle         = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(secondaryTextColor), s.Padding(8, 4, 2, 4))
	settingsNavButtonStyle     = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Height(34), s.Radius(8), s.Padding(0, 10), s.Justify(s.Start))
	settingsNavIconStyle       = s.Of(s.Width(16), s.Height(16), s.NoShrink(true))
	settingsPageHeaderStyle    = s.Of(s.Width(s.Fill), s.Height(58), s.Align(s.Center), s.Gap(12))
	settingsSectionLabelStyle  = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.Padding(16, 0, 6, 0))
	settingsRowStyle           = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(16), s.Padding(12, 0))
	settingsRowTitleStyle      = s.Of(s.FontSize(13), s.FontWeight(s.Semibold))
	settingsDividerStyle       = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	settingsControlStyle       = s.Of(s.Align(s.Center), s.Gap(8), s.NoShrink(true))
	settingsCompactButtonStyle = s.Of(
		s.Height(28), s.Padding(3, 10), s.Radius(6),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
)

func settingsChoiceStyle(active func() bool) s.Attr {
	base := s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background))
	return s.Dynamic(func() s.Attr {
		if active() {
			return s.Of(base, s.BorderColor(accentStrong), s.Background(accentTint))
		}
		return base
	})
}

func settingsPageTitleKey(page string) string {
	switch page {
	case settingsPageGeneral:
		return "通用"
	case settingsPageShortcuts:
		return "快捷键说明"
	case settingsPageImport:
		return "导入集合"
	case settingsPageAgent:
		return "Agent 集成"
	case settingsPageAbout:
		return "关于 WireReq"
	default:
		return "外观"
	}
}

func settingsDivider() {
	ui.Box().Style(settingsDividerStyle)
}

func (a *App) settingsCloseButton() {
	ui.Button("").Label(locales.Msg0427).Tooltip(locales.Msg0427).
		OnClick(func() { a.settingsOpen.Set(false) }).
		Style(s.Width(28), s.Height(28), s.Padding(0), s.Radius(6), s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover))).
		Children(func() {
			ui.Icon(closeIcon).Style(s.Width(14), s.Height(14))
		})
}

func (a *App) settingsRow(title, description string, control func()) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(locales.BySource(title)).Style(settingsRowTitleStyle)
			ui.Text(locales.BySource(description)).Style(settingsHintStyle)
		})
		if control != nil {
			ui.Box().Style(settingsControlStyle).Children(control)
		}
	})
	settingsDivider()
}

func (a *App) settingsRowText(title, description string, control func()) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Style(settingsRowTitleStyle)
			ui.Text(description).Style(settingsHintStyle)
		})
		if control != nil {
			ui.Box().Style(settingsControlStyle).Children(control)
		}
	})
	settingsDivider()
}

func (a *App) settingsSectionLabel(label string) {
	ui.Text(locales.BySource(label)).Style(settingsSectionLabelStyle)
}

func (a *App) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		panel.Style(s.Width(760), s.MaxWidth(760), s.MinWidth(0), s.Height(620), s.Padding(0), s.Gap(0))
		ui.Row().Style(settingsDialogStyle).Children(func() {
			ui.Column().Style(settingsNavStyle).Children(func() {
				ui.Text(locales.Msg0280).Style(settingsTitleStyle)
				for _, group := range settingsNavGroups {
					ui.Text(locales.BySource(group.label)).Style(settingsGroupStyle)
					for _, item := range group.items {
						item := item
						ui.Button("").Label(locales.BySource(item.label)).
							OnClick(func() { a.settingsPage.Set(item.key) }).
							Style(s.Dynamic(func() s.Attr {
								if a.settingsPage.Get() == item.key {
									return s.Of(settingsNavButtonStyle, s.BorderWidth(0), s.Background(accentTint), s.TextColor(accentStrong))
								}
								return s.Of(settingsNavButtonStyle, s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
							})).
							Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
									ui.Icon(item.icon).Style(settingsNavIconStyle)
									ui.Text(locales.BySource(item.label))
								})
							})
					}
				}
			})

			ui.Column().Style(settingsContentStyle).Children(func() {
				ui.Row().Style(settingsPageHeaderStyle).Children(func() {
					ui.DynamicOn(a.settingsPage.Get, func(page string) {
						ui.Text(locales.BySource(settingsPageTitleKey(page))).Style(settingsTitleStyle)
					})
					ui.Spacer()
					a.settingsCloseButton()
				})
				settingsDivider()
				ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Scroll)).Children(func() {
					ui.DynamicOn(a.settingsPage.Get, func(page string) {
						switch page {
						case settingsPageGeneral:
							a.generalSettingsPage()
						case settingsPageShortcuts:
							a.settingsShortcutsPage()
						case settingsPageAbout:
							a.settingsAboutPage()
						case settingsPageImport:
							a.settingsImportPage()
						case settingsPageAgent:
							a.settingsAgentPage()
						default:

							a.appearanceSettingsPage()
						}
					})
				})
			})
		})
	})
}

func (a *App) settingsShortcutsPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Text(locales.Msg0262).Style(settingsHintStyle)
		for _, group := range shortcutGroups {
			group := group
			ui.Column().Style(shortcutGroupStyle).Children(func() {
				ui.Text(group.title).Style(fieldLabelStyle)
				for _, row := range group.rows {
					r := row
					ui.Row().Style(shortcutRowStyle).Children(func() {
						ui.Text(r.keys).Style(shortcutKeyStyle)
						ui.Text(r.action).Style(s.Grow(1), s.MinWidth(0), fontSize(12))
					})
				}
			})
		}
	})
}

func (a *App) settingsImportPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		a.settingsRow("导入集合", "从本地文件或 URL 导入 OpenAPI / Postman 集合。", func() {
			ui.Button(locales.Msg0163).Label(locales.Msg0260).OnClick(func() {
				a.settingsOpen.Set(false)
				a.openImportDialog()
			}).Style(settingsCompactButtonStyle)
		})
	})
}

func (a *App) settingsAboutPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		a.settingsRowText(locales.Msg0282(), a.versionLine(), func() {
			ui.Button(func() string {
				if a.updateChecking.Get() {
					return locales.Msg0286()
				}
				return locales.Msg0295()
			}).Label(locales.Msg0295).
				Disabled(func() bool { return a.updateChecking.Get() }).
				OnClick(func() { a.checkForUpdate(ui.Current(), true, false) }).
				Style(settingsCompactButtonStyle)
		})
	})
}
