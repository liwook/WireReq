package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/cli"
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
	settingsHintStyle          = s.Of(s.FontSize(12), s.TextColor(secondaryTextColor))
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
				if a.update.checking.Get() {
					return locales.Msg0286()
				}
				return locales.Msg0295()
			}).Label(locales.Msg0295).
				Disabled(func() bool { return a.update.checking.Get() }).
				OnClick(func() { a.checkForUpdate(ui.Current(), true, false) }).
				Style(settingsCompactButtonStyle)
		})
	})
}
func (a *App) generalSettingsPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		a.settingsSectionLabel("请求")
		a.settingsRow("请求超时时间", "0 为不限制超时时间，默认 30000 毫秒。", func() {
			ui.Row().Style(
				s.Width(170), s.Height(30), s.Align(s.Center), s.Padding(0), s.Radius(6),
				s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(0, 8), s.Align(s.Center)).Children(func() {
					ui.TextInput(a.timeoutDraft).Placeholder("30000").Label(locales.Msg0455).
						Style(s.Width(s.Fill), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent))
				})
				ui.Box().Style(
					s.Width(52), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Surface), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
					s.Radius(0, 6, 6, 0),
				).Children(func() {
					ui.Text(locales.Msg0457).Style(settingsHintStyle, s.NoShrink(true))
				})
			})
		})

		a.settingsSectionLabel("Headers")
		a.settingsRow("自动跟随重定向", "自动跟随 HTTP 重定向。", func() {
			ui.Switch(a.followRedirects, "").Label(locales.Msg0459)
		})
		a.settingsRow("发送无缓存头", "为请求添加 Cache-Control 和 Pragma 头。", func() {
			ui.Switch(a.noCacheHeaders, "").Label(locales.Msg0461)
		})

		a.settingsSectionLabel("其他")
		a.settingsRow("所有窗口关闭时", "重启后生效。", func() {
			segmentedChoice(
				[]string{closeExit, closeAsk},
				[]string{locales.Msg0464(), locales.Msg0465()},
				a.onWindowClose,
				locales.Msg0463(),
			)
		})
	})
}

const agentRuleFileName = "wirereq-agent.md"

var agentCommands = []shortcutRow{
	{"list", locales.Msg0506()},
	{"get <id>", locales.Msg0507()},
	{"schema <id>", locales.Msg0508()},
	{"send <id>", locales.Msg0509()},
	{"help", locales.Msg0510()},
}

var (
	agentHeroStyle = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 14), s.Radius(10),
		s.Background(accentTint), s.BorderWidth(1), s.BorderColor(accentStrong.Alpha(0.3)),
	)
	agentHeroTextStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.Text))
	agentStepStyle     = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 12), s.Radius(10), s.Gap(6),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	agentCommandRowStyle = s.Of(
		s.Width(s.Fill), s.Padding(3, 8), s.Align(s.Center), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	agentStepBadgeStyle = s.Of(
		s.Width(20), s.Height(20), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
		s.Background(accentTint), s.NoShrink(true),
	)
	agentStepBadgeTextStyle = s.Of(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(accentStrong))
	agentPathStyle          = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 10), s.Radius(radiusSm),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Font("monospace"), fontSize(fontSizeSmall), s.LineHeight(1.4),
	)
	agentNoteStyle = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 10), s.Radius(8), s.Gap(4),
		s.Background(s.Palette.Surface),
	)
)

func (a *App) agentStepHeader(step string, title func() string, actions func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Box().Style(agentStepBadgeStyle).Children(func() {
			ui.Text(step).Style(agentStepBadgeTextStyle)
		})
		ui.Text(title).Style(settingsRowTitleStyle)
		ui.Spacer()
		if actions != nil {
			ui.Box().Style(settingsControlStyle).Children(actions)
		}
	})
}

func (a *App) settingsAgentPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Column().Style(agentHeroStyle).Children(func() {
			ui.Text(locales.Msg0491()).Style(agentHeroTextStyle)
		})

		ui.Column().Style(agentStepStyle).Children(func() {
			a.agentStepHeader("1", locales.Msg0492, func() {
				ui.Button(locales.Msg0493()).OnClick(func() {
					a.copyAgentText(a.executable)
				}).Style(settingsCompactButtonStyle)
			})
			ui.Text(a.executable).Style(agentPathStyle).Selectable()
		})

		ui.Column().Style(agentStepStyle).Children(func() {
			a.agentStepHeader("2", locales.Msg0505, func() {
				ui.Button(locales.Msg0495()).OnClick(func() {
					a.copyAgentText(cli.AgentRule(a.executable))
				}).Style(settingsCompactButtonStyle)
				ui.Button(locales.Msg0496()).OnClick(func() {
					a.saveAgentText(agentRuleFileName, cli.AgentRule(a.executable), locales.Msg0502())
				}).Style(settingsCompactButtonStyle)
			})
			ui.Text(locales.Msg0494()).Style(settingsHintStyle)
		})

		ui.Text(locales.Msg0498()).Style(fieldLabelStyle)
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
			for _, row := range agentCommands {
				r := row
				ui.Row().Style(agentCommandRowStyle).Children(func() {
					ui.Text(r.keys).Style(shortcutKeyStyle)
					ui.Text(r.action).Style(s.Grow(1), s.MinWidth(0), fontSize(12))
				})
			}
		})

		ui.Column().Style(agentNoteStyle).Children(func() {
			ui.Text(locales.Msg0499()).Style(settingsHintStyle)
			ui.Text(locales.Msg0500()).Style(settingsHintStyle)
		})
	})
}

func (a *App) copyAgentText(text string) {
	if err := a.writeClipboard(text); err != nil {
		a.notice.Set(locales.Msg0043() + err.Error())
		return
	}
	a.notice.Set(locales.Msg0501())
}

func (a *App) saveAgentText(name, text, successPrefix string) {
	if a.saveFile == nil {
		a.notice.Set(locales.Msg0045())
		return
	}
	c := ui.Current()
	data := []byte(text)
	go func() {
		path, err := a.saveFile(name, data)
		c.Post(func() {
			switch {
			case err != nil:
				a.logger.Error("save agent file failed", "name", name, "err", err)
				a.notice.Set(locales.Msg0046() + err.Error())
			case path != "":
				a.notice.Set(successPrefix + path)
			}
		})
	}()
}
