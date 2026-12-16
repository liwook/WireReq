package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) topBar() {
	ui.Row().Style(topBarStyle).Children(func() {
		ui.Box().Style(topTabsRegionStyle).Children(func() {
			ui.DynamicOn(a.mode.Get, func(_ int) {
				a.tabStrip()
			})
		})
		a.modeSwitch()
	})
}

func (a *App) tabStrip() {
	mode := a.mode.Peek()
	tabs, selected := a.tabsForMode(mode)

	ui.Row().Style(tabStripStyle).Children(func() {
		parts := ui.TabsBase(selected)
		parts.List.Style(tabListStyle).Scrollbars(false)
		parts.OnClose(func(index int) {
			a.closeTab(mode, index)
		})
		parts.List.Children(func() {
			ui.For(tabs, func(req *request) string { return req.id }, func(req *request) {
				tab := parts.Tab().Label(req.name).Tooltip(req.name).Style(tabItemStyle)
				tab.Children(func() {
					ui.Text(req.name).Style(tabTextStyle)
					parts.CloseButton().Style(tabCloseButtonStyle).Children(func() {
						ui.Text("×").Style(tabCloseGlyphStyle)
					})
				})
			})
		})
		ui.Button("+").Label("新建请求").
			Tooltip(shortcutTooltip("标签条 +：新建请求（左栏 +：新建集合）", ui.Cmd, ui.KeyN)).
			OnClick(func() { a.newRequest(mode) }).Style(newTabButtonStyle)
		ui.Spacer()
	})
}

func (a *App) modeSwitch() {
	switchControl := ui.Segmented(a.mode, "HTTP", "WS")
	switchControl.Label("请求模式")
	activeStyle := s.Checked(s.Background(accentTint), s.TextColor(accentStrong), s.FontWeight(s.Semibold))
	switchControl.Choice(0).Label("HTTP 模式").Style(activeStyle)
	switchControl.Choice(1).Label("WS 模式").Style(activeStyle)
	switchControl.Style(modeSwitchStyle)
}
