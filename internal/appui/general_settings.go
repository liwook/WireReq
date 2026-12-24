package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
)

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
