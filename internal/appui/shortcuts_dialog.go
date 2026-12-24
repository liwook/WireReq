package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
)

type shortcutRow struct {
	keys   string
	action string
}

var shortcutGroups = []struct {
	title string
	rows  []shortcutRow
}{
	{
		title: locales.Msg0252(),
		rows: []shortcutRow{
			{"Ctrl/Cmd + N", locales.Msg0197()},
			{"Ctrl/Cmd + Enter", locales.Msg0253()},
			{locales.Msg0254(), locales.Msg0255()},
		},
	},
	{
		title: locales.Msg0256(),
		rows: []shortcutRow{
			{"Ctrl/Cmd + 1", locales.Msg0257()},
			{"Ctrl/Cmd + 2", locales.Msg0258()},
			{"Ctrl/Cmd + 3", locales.Msg0259()},
			{"Ctrl/Cmd + I", locales.Msg0260()},
		},
	},
}

var (
	shortcutsDialogStyle = s.Of(s.Width(460), s.Height(360), s.Gap(10))
	shortcutGroupStyle   = s.Of(s.Width(s.Fill), s.Gap(4))
	shortcutRowStyle     = s.Of(
		s.Width(s.Fill), s.Padding(4, 8), s.Align(s.Center), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	shortcutKeyStyle = s.Of(s.Width(150), fontSize(12), s.Font("monospace"), s.NoShrink(true))
)

func (a *App) shortcutsDialog() {
	ui.Dialog(a.shortcutsOpen, func(_ ui.Element) {
		ui.Column().Style(shortcutsDialogStyle).Children(func() {
			ui.Text(locales.Msg0261).Style(envManagerTitleStyle)
			ui.Text(locales.Msg0262).Style(paramsHintStyle)
			for _, group := range shortcutGroups {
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
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(locales.Msg0021).Label(locales.Msg0263()).
					OnClick(func() { a.shortcutsOpen.Set(false) }).
					Style(responseLiveButtonStyle)
			})
		})
	})
}
