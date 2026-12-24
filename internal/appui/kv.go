package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
)

func kvPanel(list *kvList) ui.Element {
	el := ui.Column().Style(panelFillStyle)
	el.Children(func() {
		ui.Box().Style(kvTableStyle).Children(func() {
			ui.Row().Style(kvHeaderStyle).Children(func() {
				ui.Box().Style(kvDotCellStyle)
				ui.Box().Style(kvCheckCellStyle)
				ui.Box().Style(kvFieldCellStyle).Children(func() {
					ui.Text("Key").Style(kvHeaderTextStyle).Style(s.Width(s.Fill))
				})
				ui.Box().Style(kvFieldCellStyle, s.Grow(1.5)).Children(func() {
					ui.Text("Value").Style(kvHeaderTextStyle).Style(s.Width(s.Fill))
				})
				ui.Box().Style(kvActionCellStyle).Children(func() {
					ui.Button(locales.Msg0181).Label(locales.Msg0182()).Tooltip(locales.Msg0182()).
						OnClick(list.add).Style(kvAddButtonStyle)
				})
			})
			ui.ScrollView().Style(kvScrollStyle).Children(func() {
				ui.For(list.rows, func(row *kvRow) string { return row.id }, func(row *kvRow) {
					kvRowView(list, row)
				})
			})
		})
	})
	return el
}

func kvRowView(list *kvList, row *kvRow) {
	ui.Row().Style(kvRowStyle).Group().
		Style(s.Dynamic(func() s.Attr {
			if row.enabled.Get() {
				return s.Attr{}
			}
			return s.Opacity(0.7)
		})).
		Children(func() {
			ui.Box().Style(kvDotCellStyle).Children(func() {
				ui.Box().Style(kvActiveDotStyle)
			})
			ui.Box().Style(kvCheckCellStyle).Children(func() {
				ui.Checkbox(row.enabled, "").Label(locales.Msg0183()).Tooltip(locales.Msg0184()).
					Style(s.Gap(0), s.Width(18), s.Height(18), s.NoShrink(true))
			})
			ui.Box().Style(kvFieldCellStyle).Children(func() {
				ui.TextInput(row.key).Placeholder("Key").Label("Key").
					Style(kvInputStyle, s.Width(s.Fill))
			})
			ui.Box().Style(kvFieldCellStyle, s.Grow(1.5)).Children(func() {
				ui.TextInput(row.value).Placeholder("Value").Label("Value").
					Style(kvInputStyle, s.Width(s.Fill))
			})
			ui.Box().Style(kvActionCellStyle).Children(func() {
				ui.Button("−").Label(locales.Msg0185()).Tooltip(locales.Msg0185()).
					OnClick(func() { list.remove(row.id) }).Style(kvDeleteButtonStyle)
			})
		})
}
