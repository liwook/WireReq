package appui

import (
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) sidebar() {
	ui.Column().Style(sidebarStyle).Children(func() {
		a.sidebarBrand()
		ui.Row().Style(searchRowStyle).Children(func() {
			ui.SearchField(a.query).
				Placeholder(func() string {
					if a.sidebarTab.Get() == sidebarHistory {
						return i18n.S("搜索历史")
					}
					return i18n.S("搜索集合和请求")
				}).
				Label(i18n.S("搜索")).
				Style(searchStyle, s.Grow(1), s.MinWidth(0))
			ui.Button("+").Label(i18n.S("新建")).
				Tooltip(shortcutTooltip(i18n.S("新建 HTTP 请求 / WS 连接 / 集合"), ui.Cmd, ui.KeyN)).
				Style(sidebarNewButtonStyle).
				Menu(a.newItemMenu)
		})

		ui.Row().Style(sidebarTabsRowStyle).Children(func() {
			sidebarTabs := ui.Tabs(a.sidebarTab, i18n.S("集合"), i18n.S("历史"))
			sidebarTabs.Label(i18n.S("侧栏视图"))
			sidebarTabs.Style(sidebarTabsStyle)
			sidebarTabs.Choice(0).Tooltip(shortcutTooltip(i18n.S("集合"), ui.Cmd, ui.Key1))
			sidebarTabs.Choice(1).Tooltip(shortcutTooltip(i18n.S("历史"), ui.Cmd, ui.Key2))
		})

		ui.Column().Style(sidebarPanelStyle).Children(func() {
			a.collectionPanel()
			a.historyPanel()
		})

		ui.Row().Style(envRowStyle).Children(func() {
			ui.Text(i18n.L("环境")).Style(envLabelStyle)
			ui.SelectNamed(a.env, a.environmentIDs, a.environmentName).
				Label(i18n.S("环境")).
				Style(envSelectStyle)
			ui.Button(i18n.L("管理")).Label(i18n.S("管理环境")).Tooltip(shortcutTooltip(i18n.S("管理环境"), ui.Cmd, ui.Key3)).
				OnClick(func() { a.envManagerOpen.Set(true) }).
				Style(importButtonStyle)
		})
	})
}

func (a *App) sidebarBrand() {
	ui.Row().Style(brandRowStyle).Children(func() {
		ui.Box().Style(brandMarkStyle).Children(func() {
			ui.Text("W").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
		})
		ui.Text("WireReq").Style(brandNameStyle)
		ui.Spacer()
	})
}

func (a *App) collectionPanel() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).
		Hidden(func() bool { return a.sidebarTab.Get() != sidebarCollections }).
		Children(func() {
			ui.Show(func() bool { return len(a.filteredTree.Get()) > 0 },
				func() { a.collectionTree() },
				func() {
					emptyState("⌕", i18n.L("没有匹配的请求"), i18n.L("换一个关键词试试。"))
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
					methodBadge(func() string { return n.request.method.Get() })
					ui.Text(n.name).Style(treeRowNameStyle, s.SingleLine(true), s.MinWidth(0))
					return
				}
				ui.Text(n.name).Style(treeRowNameStyle, s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Spacer()
				ui.Show(func() bool {
					_ = a.treeRev.Get()
					return countRequests(n) > 0
				}, func() {
					ui.Text(func() string {
						_ = a.treeRev.Get()
						return fmt.Sprintf("%d", countRequests(n))
					}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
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
		Label(i18n.S("集合树")).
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
							emptyState("↺", i18n.L("还没有历史记录"), i18n.L("发送请求后，这里会出现记录。"))
						},
						func() {
							emptyState("⌕", i18n.L("没有匹配的历史记录"), i18n.L("换一个关键词试试。"))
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
				ui.Text(entry.URL).Style(historyURLStyle)
				ui.Row().Style(historyTopStyle).Children(func() {
					ui.Text(formatHistoryTime(entry.At)).Style(historyMetaStyle)
					ui.Spacer()
					ui.Text(formatDuration(entry.DurationMS)).Style(historyMetaStyle)
				})
			})
		})
	})
}
