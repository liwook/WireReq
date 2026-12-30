package appui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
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
	ui.Row().DragWindow().Style(
		s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Background(s.Palette.Surface),
	).Children(func() {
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
		a.windowButtons()
	})
}

func (a *App) windowButtons() {
	ui.Row().Style(s.Height(32), s.Align(s.Center)).Children(func() {
		a.windowButton(locales.Msg0428(), minimizeIcon, a.minimizeWindow, false)
		ui.DynamicOn(a.windowMaximizedSignal().Get, func(maximized bool) {
			icon := maximizeIcon
			label := locales.Msg0429()
			if maximized {
				icon = restoreIcon
				label = locales.Msg0430()
			}
			a.windowButton(label, icon, a.toggleMaximizeWindow, false)
		})
		a.windowButton(locales.Msg0431(), closeIcon, a.closeWindow, true)
	})
}

func (a *App) windowButton(label string, icon *ui.SVG, action func(), danger bool) {
	style := windowControlButtonStyle
	if danger {
		style = windowCloseButtonStyle
	}
	button := ui.Button("").Label(label).Tooltip(label).OnClick(action).Style(style)
	button.Children(func() {
		ui.Icon(icon).Style(s.Width(12), s.Height(12))
	})
}

func (a *App) settingsButton() {
	button := ui.Button("").Label(locales.Msg0280()).Tooltip(locales.Msg0280()).
		OnClick(func() {
			a.settingsPage.Set(settingsPageAppearance)
			a.settingsOpen.Set(true)
		}).
		Style(settingsButtonStyle)
	button.Children(func() {
		ui.Icon(gearIcon).Label(locales.Msg0280()).Style(settingsGlyphStyle)
	})
}

// newItemMenu fills the shared menu opened by the tab-bar and sidebar plus
// buttons. New request modes are listed first so a future protocol such as
// gRPC can be added here without changing either button.
func (a *App) newItemMenu(menu *ui.Menu) {
	menu.Style(s.MinWidth(190), s.Padding(6)).
		ItemStyle(s.Padding(6, 10), s.MinHeight(30)).
		SeparatorStyle(s.Margin(4, 8))
	menu.Item(locales.Msg0283()).Icon(globeMenuIcon).OnClick(func() { a.newRequest(modeHTTP) })
	menu.Item(locales.Msg0518()).Icon(graphqlMenuIcon).OnClick(func() { a.newGraphQLRequest() })
	menu.Item(locales.Msg0284()).Icon(bidirectionalMenuIcon).OnClick(func() { a.newRequest(modeWS) })
	menu.Item(locales.Msg0521()).Icon(grpcMenuIcon).OnClick(func() { a.newRequest(modeGRPC) })
	menu.Separator()
	menu.Item(locales.Msg0285()).Icon(folderMenuIcon).OnClick(func() { a.addCollection() })
}

func (a *App) tabStrip() {
	mode := a.mode.Peek()
	group := a.tabGroup(mode)
	tabs, selected := group.tabs, group.selected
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
		ui.Button("+").Label(locales.Msg0023()).
			Tooltip(shortcutTooltip(locales.Msg0268(), ui.Cmd, ui.KeyN)).
			Style(newTabButtonStyle).
			Menu(a.newItemMenu)
		ui.Spacer()
	})
}
func restoreSessionTabs(saved []workspace.SessionTab, selected int, requests map[string]*request) ([]*request, int) {
	tabs := make([]*request, 0, len(saved))
	for _, tab := range saved {
		req := requests[tab.RequestID]
		if req == nil {
			continue
		}
		section := tab.Section
		if section < 0 || section > 3 {
			section = 0
		}
		req.section.Set(section)
		tabs = append(tabs, req)
	}
	return tabs, clampSessionIndex(selected, len(tabs))
}

func clampSessionIndex(index, length int) int {
	if length == 0 {
		return 0
	}
	if index < 0 {
		return 0
	}
	if index >= length {
		return length - 1
	}
	return index
}

func activeTab(tabs *ui.Signal[[]*request], selected *ui.Signal[int]) *ui.Memo[*request] {
	return ui.NewMemo(func() *request {
		list := tabs.Get()
		index := selected.Get()
		if index < 0 || index >= len(list) {
			return nil
		}
		return list[index]
	})
}

// View returns the content of the window. It is called once for the window.

// tabGroup is the tab strip state of one protocol mode.
type tabGroup struct {
	tabs     *ui.Signal[[]*request]
	selected *ui.Signal[int]
	active   *ui.Memo[*request]
}

func newTabGroup(saved []workspace.SessionTab, selected int, requests map[string]*request) tabGroup {
	tabs, sel := restoreSessionTabs(saved, selected, requests)
	tabSig := ui.NewSignalFunc(tabs, nil)
	selSig := ui.NewSignal(sel)
	return tabGroup{tabs: tabSig, selected: selSig, active: activeTab(tabSig, selSig)}
}

func (a *App) tabGroup(mode int) *tabGroup {
	return &a.tabs[mode]
}

func (a *App) openRequest(req *request) {
	group := a.tabGroup(req.kind)
	tabs, selected := group.tabs, group.selected
	index := -1
	list := tabs.Peek()
	for i, tab := range list {
		if tab.id == req.id {
			index = i
			break
		}
	}
	if index < 0 {
		list = append(slices.Clone(list), req)
		tabs.Set(list)
		index = len(list) - 1
	}
	if selected.Peek() != index {
		selected.Set(index)
	}
	if a.mode.Peek() != req.kind {
		a.mode.Set(req.kind)
	}
	if node := a.nodes[req.id]; node != nil {
		a.expandTo(node)
		if a.treeSelected.Peek() != req.id {
			a.treeSelected.Set(req.id)
		}
	}
}

// newRequest creates a persisted request under the selected container (or in
// the first collection when nothing suitable is selected) and opens it.
func (a *App) newRequest(mode int) {
	a.newRequestIn(a.requestTarget(), mode)
}

func (a *App) closeTab(mode, index int) {
	tabs := a.tabGroup(mode).tabs
	list := tabs.Peek()
	if index < 0 || index >= len(list) {
		return
	}
	req := list[index]
	tabs.Set(slices.Delete(slices.Clone(list), index, index+1))
	if req != nil && req.ephemeral {
		a.releaseEphemeral(req)
	}
}

// releaseEphemeral cancels in-flight work and removes credentials a history
// tab may have written under its temporary ID.
func (a *App) releaseEphemeral(req *request) {
	if req.authTimer != nil {
		req.authTimer()
		req.authTimer = nil
	}
	if req.cancel != nil {
		req.cancel()
		req.cancel = nil
	}
	if req.wsConn != nil || req.wsState.Peek() != wsDisconnected {
		a.disconnectWebSocket(req)
	}
	if req.wsCancel != nil {
		req.wsCancel()
		req.wsCancel = nil
	}
	if req.grpcCancel != nil {
		req.grpcCancel()
		req.grpcCancel = nil
	}
	for _, field := range []string{secrets.AuthTokenField, secrets.AuthPasswordField, secrets.AuthAPIKeyField} {
		_ = a.secretStore.Delete(secrets.AuthKey(req.id, field))
	}
}

var modeKeys = [3]string{"http", "ws", "grpc"}

func (a *App) activeKey() string {
	mode := a.mode.Get()
	if req := a.tabs[mode].active.Get(); req != nil {
		return modeKeys[mode] + ":" + req.id
	}
	return modeKeys[mode] + ":"
}

func (a *App) workbench() {
	ui.Column().Style(workbenchStyle).Children(func() {
		a.topBar()
		ui.Box().Style(workbenchContentStyle).Children(func() {
			ui.DynamicOn(a.activeKey, func(_ string) {
				switch a.mode.Peek() {
				case modeWS:
					if req := a.tabs[modeWS].active.Peek(); req != nil {
						a.wsWorkspace(req)
					} else {
						emptyState("⇆", locales.Msg0005, locales.Msg0006)
					}
				case modeGRPC:
					if req := a.tabs[modeGRPC].active.Peek(); req != nil {
						a.grpcWorkspace(req)
					} else {
						emptyState("⚡", locales.Msg0521(), locales.Msg0004)
					}
				default:
					if req := a.tabs[modeHTTP].active.Peek(); req != nil {
						a.httpWorkspace(req)
					} else {
						emptyState("⇄", locales.Msg0003, locales.Msg0004)
					}
				}
			})
		})
	})
}

const (
	shellCornerRadius = 10
	shellInset        = 6
)

// WindowControls connects the custom title bar buttons to the native window.
type WindowControls struct {
	Minimize       func()
	ToggleMaximize func()
	Close          func()
	IsMaximized    func() bool
	OnMaximize     func(func())
	OnUnmaximize   func(func())
}

// SetWindowControls wires the native window operations into the title bar.
func (a *App) SetWindowControls(controls WindowControls) {
	a.windowControls = controls
	if controls.IsMaximized != nil {
		a.windowMaximized.Set(controls.IsMaximized())
	}
	if controls.OnMaximize != nil {
		controls.OnMaximize(func() { a.windowMaximized.Set(true) })
	}
	if controls.OnUnmaximize != nil {
		controls.OnUnmaximize(func() { a.windowMaximized.Set(false) })
	}
}

func (a *App) shellRadius() float32 {
	if a.windowMaximizedSignal().Peek() {
		return 0
	}
	return shellCornerRadius
}

func (a *App) shellPadding() float32 {
	if a.windowMaximizedSignal().Peek() {
		return 0
	}
	return shellInset
}

func (a *App) minimizeWindow() {
	if a.windowControls.Minimize != nil {
		a.windowControls.Minimize()
	}
}

func (a *App) toggleMaximizeWindow() {
	if a.windowControls.ToggleMaximize != nil {
		a.windowControls.ToggleMaximize()
	}
}

func (a *App) closeWindow() {
	if a.windowControls.Close != nil {
		a.windowControls.Close()
	}
}

func (a *App) windowMaximizedSignal() *ui.Signal[bool] {
	if a.windowMaximized == nil {
		a.windowMaximized = ui.NewSignal(false)
	}
	return a.windowMaximized
}
func (a *App) installShortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		a.newRequest(a.mode.Peek())
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		a.sendActiveRequest()
	})
	ui.Shortcut(ui.Cmd, ui.KeyPeriod, func() {
		a.cancelActiveRequest()
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		a.cancelActiveRequest()
	})
	ui.Shortcut(ui.Cmd, ui.Key1, func() {
		a.sidebarTab.Set(sidebarCollections)
	})
	ui.Shortcut(ui.Cmd, ui.Key2, func() {
		a.sidebarTab.Set(sidebarHistory)
	})
	ui.Shortcut(ui.Cmd, ui.Key3, func() {
		a.envManagerOpen.Set(true)
	})
	ui.Shortcut(ui.Cmd, ui.KeyI, func() {
		a.openImportDialog()
	})
}

func (a *App) activeRequest() *request {
	switch a.mode.Peek() {
	case modeWS:
		return a.tabs[modeWS].active.Peek()
	case modeGRPC:
		return a.tabs[modeGRPC].active.Peek()
	default:
		return a.tabs[modeHTTP].active.Peek()
	}
}

func (a *App) sendActiveRequest() {
	req := a.activeRequest()
	if req == nil {
		return
	}
	switch req.kind {
	case modeWS:
		if req.wsState.Peek() == wsConnected {
			a.sendWebSocket(req)
		}
		return
	case modeGRPC:
		if req.grpcStreaming.Peek() {
			a.sendGRPCStreamMessage(req)
		} else {
			a.invokeGRPC(req)
		}
		return
	}
	if req.sending.Peek() {
		return
	}
	a.sendRequest(req)
}

func (a *App) cancelActiveRequest() {
	req := a.activeRequest()
	if req == nil {
		return
	}
	switch req.kind {
	case modeWS:
		if req.wsState.Peek() == wsConnecting {
			a.disconnectWebSocket(req)
		}
		return
	case modeGRPC:
		a.cancelGRPC(req)
		return
	}
	if !req.sending.Peek() {
		return
	}
	a.cancelRequest(req)
}

// shortcutTooltip appends a shortcut hint to a tooltip label.
func shortcutTooltip(label string, mods ui.Modifiers, key ui.Key) string {
	return label + " (" + ui.ShortcutText(mods, key) + ")"
}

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
