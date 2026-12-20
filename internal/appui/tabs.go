package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
)

func (a *App) topBar() {
	ui.Row().Style(topBarStyle).Children(func() {
		ui.Box().Style(topTabsRegionStyle).Children(func() {
			ui.DynamicOn(a.mode.Get, func(_ int) {
				a.tabStrip()
			})
		})
	})
}

func (a *App) titleBar() {
	bar := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		return s.Of(
			s.Width(s.Fill), s.Height(max(b.Height, 32)),
			s.Padding(0, b.Right, 0, b.Left),
			s.Align(s.Center), s.Gap(10), s.Background(s.Palette.Background),
		)
	})).Children(func() {
		ui.Row().Style(titleBarBrandRowStyle).Children(func() {
			if a.titleIcon != nil {
				ui.Image(a.titleIcon).Style(s.Width(18), s.Height(18), s.Radius(4))
			} else {
				ui.Box().Style(titleBarBrandMarkStyle).Children(func() {
					ui.Text("W").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
				})
			}
			ui.Text("WireReq").Style(titleBarBrandNameStyle)
		})
		ui.Spacer()
		a.settingsButton()
		ui.Box().Style(s.Width(1), s.Height(18), s.Background(s.Palette.Border))
	})
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
}

func (a *App) settingsButton() {
	button := ui.Button("").Label(a.trs("设置")).Tooltip(a.trs("设置")).
		OnClick(func() {
			a.settingsPage.Set(settingsPageAppearance)
			a.settingsOpen.Set(true)
		}).
		Style(settingsButtonStyle)
	button.Children(func() {
		ui.Icon(gearIcon).Label(a.trs("设置")).Style(settingsGlyphStyle)
	})
}

// newItemMenu fills the shared menu opened by the tab-bar and sidebar plus
// buttons. New request modes are listed first so a future protocol such as
// gRPC can be added here without changing either button.
func (a *App) newItemMenu(menu *ui.Menu) {
	menu.Item(i18n.S("新建 HTTP 请求")).OnClick(func() { a.newRequest(modeHTTP) })
	menu.Item(i18n.S("新建 WS 连接")).OnClick(func() { a.newRequest(modeWS) })
	menu.Separator()
	menu.Item(i18n.S("新建集合")).OnClick(func() { a.addCollection() })
}

func (a *App) tabStrip() {
	mode := a.mode.Peek()
	tabs, selected := a.tabsForMode(mode)
	tabElements := make(map[string]ui.Element)

	ui.Row().Style(tabStripStyle).Children(func() {
		parts := ui.TabsBase(selected)
		parts.List.Style(tabListStyle)
		parts.Reorder(func(from, to int) {
			list := tabs.Peek()
			moved := ui.MoveItems(list, []int{from}, to)
			tabs.Set(moved)
			cur := selected.Peek()
			if cur == from {
				if to > from {
					selected.Set(to - 1)
				} else {
					selected.Set(to)
				}
			} else if from < cur && to > cur {
				selected.Set(cur - 1)
			} else if from > cur && to <= cur {
				selected.Set(cur + 1)
			}
		})
		parts.OnClose(func(index int) {
			a.closeTab(mode, index)
		})
		parts.List.Children(func() {
			ui.For(tabs, func(req *request) string { return req.id }, func(req *request) {
				tab := parts.Tab().Label(req.name).Tooltip(req.name).Style(tabItemStyle).Group()
				tabElements[req.id] = tab
				tab.Children(func() {
					ui.Text(req.name).Style(tabTextStyle)
					parts.CloseButton().Style(tabCloseButtonStyle).Children(func() {
						ui.Text("×").Style(tabCloseGlyphStyle)
					})
				})
			})
		})
		revealActive := func() {
			list := tabs.Peek()
			index := selected.Peek()
			if index < 0 || index >= len(list) {
				return
			}
			tab, ok := tabElements[list[index].id]
			if !ok {
				return
			}
			ui.Current().After(0, func() {
				tab.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
			})
		}
		ui.Watch(func() int { return selected.Get() }, func(_, _ int) { revealActive() })
		ui.Current().After(0, revealActive)
		ui.Button("+").Label(i18n.S("新建")).
			Tooltip(shortcutTooltip(i18n.S("新建 HTTP 请求 / WS 连接 / 集合"), ui.Cmd, ui.KeyN)).
			Style(newTabButtonStyle).
			Menu(a.newItemMenu)
		ui.Spacer()
	})
}
