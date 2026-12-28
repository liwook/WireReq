package appui

import (
	"fmt"
	"github.com/liwook/WireReq/locales"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) sidebar() {
	ui.Column().Style(sidebarStyle).Children(func() {
		ui.Row().Style(searchRowStyle).Children(func() {
			ui.SearchField(a.query).
				Placeholder(func() string {
					if a.sidebarTab.Get() == sidebarHistory {
						return locales.Msg0264()
					}
					return locales.Msg0265()
				}).
				Label(locales.Msg0266()).
				Style(searchStyle, s.Grow(1), s.MinWidth(0))
			ui.Show(func() bool { return strings.TrimSpace(a.query.Get()) != "" }, func() {
				ui.Button("×").Label(locales.Msg0267()).Tooltip(locales.Msg0267()).
					OnClick(func() { a.query.Set("") }).
					Style(sidebarClearButtonStyle)
			})
			ui.Button("+").Label(locales.Msg0023()).
				Tooltip(shortcutTooltip(locales.Msg0268(), ui.Cmd, ui.KeyN)).
				Style(sidebarNewButtonStyle).
				Menu(a.newItemMenu)
		})

		ui.Row().Style(sidebarTabsRowStyle).Children(func() {
			sidebarTabs := ui.Tabs(a.sidebarTab, locales.Msg0052(), locales.Msg0269())
			sidebarTabs.Label(locales.Msg0270())
			sidebarTabs.Style(sidebarTabsStyle)
			sidebarTabs.Choice(0).Tooltip(shortcutTooltip(locales.Msg0052(), ui.Cmd, ui.Key1))
			sidebarTabs.Choice(1).Tooltip(shortcutTooltip(locales.Msg0269(), ui.Cmd, ui.Key2))
		})

		ui.Column().Style(sidebarPanelStyle).Children(func() {
			a.collectionPanel()
			a.historyPanel()
		})

		ui.Row().Style(envRowStyle).Children(func() {
			ui.Text(locales.Msg0271).Style(envLabelStyle)
			ui.SelectNamed(a.env, a.environmentIDs, a.environmentName).
				Label(locales.Msg0271()).
				Style(envSelectStyle)
			ui.Button(locales.Msg0272).Label(locales.Msg0273()).Tooltip(shortcutTooltip(locales.Msg0273(), ui.Cmd, ui.Key3)).
				OnClick(func() { a.envManagerOpen.Set(true) }).
				Style(importButtonStyle)
		})
	})
}

func (a *App) collectionPanel() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).
		Hidden(func() bool { return a.sidebarTab.Get() != sidebarCollections }).
		Children(func() {
			ui.Show(func() bool { return len(a.filteredTree.Get()) > 0 },
				func() { a.collectionTree() },
				func() {
					emptyState("⌕", locales.Msg0274, locales.Msg0275)
				})
		})
}

func (a *App) collectionTree() {
	tree := ui.Tree(a.filteredTree,
		func(n *treeNode) string { return n.id },
		func(n *treeNode) []*treeNode { return n.children },
		func(n *treeNode, treeRow ui.TreeRow) {
			rowElement := treeRow.Element()
			rowElement.Label(n.name)
			if treeRow.HasChildren() {
				rowElement.OnClick(func() { treeRow.Toggle() })
			}
			rowElement.Draw(func(p *ui.Painter, box ui.Rect) {
				if treeRow.Selected() {
					p.Fill(ui.Rect{X: box.X, Y: box.Y + 3, W: 3, H: box.H - 6}, accentStrong, 1.5)
				}
			})
			row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
				if n.request != nil {
					methodBadge(func() string {
						if n.request.bodyMode.Get() == bodyGraphQL {
							return "GQL"
						}
						return n.request.method.Get()
					})
					ui.Text(n.name).Style(treeRowNameStyle, s.SingleLine(true), s.MinWidth(0)).Tooltip(n.name)
					return
				}
				ui.Text(n.name).Style(treeRowNameStyle, s.FontWeight(s.Semibold), s.SingleLine(true)).Tooltip(n.name)
				ui.Spacer()
				ui.Show(func() bool {
					_ = a.treeRev.Get()
					return countRequests(n) > 0
				}, func() {
					ui.Text(func() string {
						_ = a.treeRev.Get()
						return fmt.Sprintf("%d", countRequests(n))
					}).Style(fontSize(11), s.FontWeight(s.Semibold), s.TextColor(secondaryTextColor))
				})
			})
			row.ContextMenu(func(m *ui.Menu) { a.treeContextMenu(n, m) })
		},
	).Select(a.treeSelected).
		Expanded(a.treeExpanded).
		RowHeight(32).
		RowLabel(func(n *treeNode) string { return n.nameNow() }).
		OnActivate(func(n *treeNode) {
			if n.request != nil {
				a.openRequest(n.request)
			}
		}).
		Label(locales.Msg0276()).
		Style(treeStyle)
	tree.SelectionColor(accentTint)
	tree.SelectionTextColor(accentStrong)
}

func (a *App) historyPanel() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).
		Hidden(func() bool { return a.sidebarTab.Get() != sidebarHistory }).
		Children(func() {
			ui.Show(func() bool { return len(a.filteredHistory.Get()) > 0 },
				func() { a.historyList() },
				func() {
					ui.Show(func() bool { return strings.TrimSpace(a.query.Get()) == "" },
						func() {
							emptyState("↺", locales.Msg0277, locales.Msg0278)
						},
						func() {
							emptyState("⌕", locales.Msg0279, locales.Msg0275)
						})
				})
		})
}

func (a *App) historyList() {
	ui.ScrollView().Style(historyListStyle).Children(func() {
		ui.For(a.filteredHistory, func(entry *historyEntry) string { return entry.ID }, func(entry *historyEntry) {
			row := ui.ButtonBase().
				Label(fmt.Sprintf("%s %s %d", entry.Method, entry.Name, entry.Status)).
				OnClick(func() { a.openHistoryEntry(entry) }).
				Style(historyCardStyle)
			row.Children(func() {
				ui.Row().Style(historyTopStyle).Children(func() {
					neutralBadge(func() string { return entry.Method })
					ui.Text(entry.Name).Style(historyNameStyle, s.Grow(1), s.MinWidth(0))
					statusBadge(entry.Status)
				})
				ui.Text(entry.URL).Style(historyURLStyle).Tooltip(entry.URL)
				ui.Row().Style(historyTopStyle).Children(func() {
					ui.Text(formatHistoryTime(entry.At)).Style(historyMetaStyle)
					ui.Spacer()
					ui.Text(formatDuration(entry.DurationMS)).Style(historyMetaStyle)
				})
			})
		})
	})
}
