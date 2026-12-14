package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) sidebar() {
	ui.Column().Style(sidebarStyle).Children(func() {
		a.sidebarBrand()
		ui.SearchField(a.query).
			Placeholder(func() string {
				if a.sidebarTab.Get() == sidebarHistory {
					return "搜索历史"
				}
				return "搜索集合和请求"
			}).
			Label("搜索").
			Style(searchStyle)

		ui.Row().Style(sidebarTabsRowStyle).Children(func() {
			ui.Tabs(a.sidebarTab, "集合", "历史").Style(sidebarTabsStyle)
			ui.Button("导入集合").Label("导入集合").Disabled(true).
				Tooltip("OpenAPI 导入将在 M4 接入").
				Style(importButtonStyle).
				Hidden(func() bool { return a.sidebarTab.Get() != sidebarCollections })
		})

		ui.Column().Style(sidebarPanelStyle).Children(func() {
			a.collectionPanel()
			a.historyPanel()
		})

		ui.Row().Style(envRowStyle).Children(func() {
			ui.Text("环境").Style(envLabelStyle)
			ui.SelectNamed(a.env, a.environmentIDs, a.environmentName).
				Label("环境").
				Style(envSelectStyle)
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
		ui.Text("API 客户端").Style(brandSubStyle)
	})
}

func (a *App) collectionPanel() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).
		Hidden(func() bool { return a.sidebarTab.Get() != sidebarCollections }).
		Children(func() {
			ui.Show(func() bool { return len(a.filteredTree.Get()) > 0 },
				func() { a.collectionTree() },
				func() {
					emptyState("⌕", "没有匹配的请求", "换一个关键词试试。")
				})
		})
}

func (a *App) collectionTree() {
	ui.Tree(a.filteredTree,
		func(n *treeNode) string { return n.id },
		func(n *treeNode) []*treeNode { return n.children },
		func(n *treeNode, _ ui.TreeRow) {
			if n.request != nil {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
					methodBadge(func() string { return n.request.method.Get() })
					ui.Text(n.request.name).Style(treeRowNameStyle, s.SingleLine(true), s.MinWidth(0))
				})
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(n.name).Style(treeRowNameStyle, s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Spacer()
				ui.Text(fmt.Sprintf("%d", countRequests(n))).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		},
	).Select(a.treeSelected).
		Expanded(a.treeExpanded).
		RowHeight(32).
		RowLabel(func(n *treeNode) string { return n.name }).
		OnActivate(func(n *treeNode) {
			if n.request != nil {
				a.openRequest(n.request)
			}
		}).
		Label("集合树").
		Style(treeStyle)
}

func (a *App) historyPanel() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).
		Hidden(func() bool { return a.sidebarTab.Get() != sidebarHistory }).
		Children(func() {
			ui.Show(func() bool { return len(a.filteredHistory.Get()) > 0 },
				func() { a.historyList() },
				func() {
					emptyState("↺", "还没有历史记录", "发送请求后，这里会出现记录。")
				})
		})
}

func (a *App) historyList() {
	ui.ScrollView().Style(historyListStyle).Children(func() {
		ui.For(a.filteredHistory, func(entry *historyEntry) string { return entry.id }, func(entry *historyEntry) {
			row := ui.ButtonBase().
				Label(fmt.Sprintf("%s %s %d", entry.method, entry.name, entry.status)).
				OnClick(func() { a.openRequest(entry.req) }).
				Style(historyCardStyle)
			row.Children(func() {
				ui.Row().Style(historyTopStyle).Children(func() {
					methodBadge(func() string { return entry.method })
					ui.Text(entry.name).Style(historyNameStyle, s.Grow(1), s.MinWidth(0))
					statusBadge(entry.status)
				})
				ui.Text(entry.url).Style(historyURLStyle)
				ui.Text(entry.at).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}
