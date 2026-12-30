package appui

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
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

const maxHistoryEntries = 100

func sanitizeHistoryURL(raw string) string {
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err == nil && (parsed.Scheme != "" || parsed.Host != "") {
		parsed.User = nil
		parsed.RawQuery = ""
		parsed.ForceQuery = false
		parsed.Fragment = ""
		parsed.RawFragment = ""
		return parsed.String()
	}
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		return raw[:i]
	}
	return raw
}

type historySnapshot struct {
	requestID string
	name      string
	method    string
	url       string
	at        time.Time
}

func buildRuntimeHistory(entries []workspace.HistoryEntry, requests map[string]*request) []*historyEntry {
	if len(entries) > maxHistoryEntries {
		entries = entries[:maxHistoryEntries]
	}
	out := make([]*historyEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.ID == "" {
			entry.ID = workspace.NewID("history")
		}
		out = append(out, &historyEntry{
			HistoryEntry: entry,
			req:          requests[entry.RequestID],
		})
	}
	return out
}

func (a *App) recordHistory(snapshot historySnapshot, resp *httpengine.Response) {
	if resp == nil {
		return
	}
	entry := &historyEntry{
		HistoryEntry: workspace.HistoryEntry{
			ID:         workspace.NewID("history"),
			RequestID:  snapshot.requestID,
			Name:       snapshot.name,
			Method:     snapshot.method,
			URL:        sanitizeHistoryURL(snapshot.url),
			Status:     resp.StatusCode,
			DurationMS: int(resp.Duration / time.Millisecond),
			At:         snapshot.at,
		},
		req: a.requests[snapshot.requestID],
	}
	entries := append([]*historyEntry{entry}, a.history.Peek()...)
	if len(entries) > maxHistoryEntries {
		entries = entries[:maxHistoryEntries]
	}
	a.history.Set(entries)
}

func (a *App) openHistoryEntry(entry *historyEntry) {
	if entry == nil {
		return
	}
	if entry.req == nil || a.requests[entry.req.id] != entry.req {
		a.notice.Set(locales.Msg0068())
		return
	}
	clone := entry.req.cloneForEphemeral()
	clone.name.Set(entry.Name)
	a.openRequest(clone)
}

func formatHistoryTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.Local().Format("01-02 15:04:05")
}

type nodeKind uint8

const (
	nodeCollection nodeKind = iota + 1
	nodeFolder
	nodeRequest
)

type historyEntry struct {
	workspace.HistoryEntry
	req *request
}

type treeNode struct {
	id       string
	kind     nodeKind
	name     *ui.Signal[string]
	request  *request
	parent   *treeNode
	children []*treeNode
}

func requestNode(req *request) *treeNode {
	return &treeNode{id: req.id, kind: nodeRequest, name: req.name, request: req}
}

func containerNode(kind nodeKind, id, name string) *treeNode {
	return &treeNode{id: id, kind: kind, name: ui.NewSignal(name)}
}

func (n *treeNode) nameNow() string {
	if n == nil || n.name == nil {
		return ""
	}
	return n.name.Peek()
}

// appendChild links child under parent and returns child.
func appendChild(parent, child *treeNode) *treeNode {
	child.parent = parent
	parent.children = append(parent.children, child)
	return child
}

func matchesRequest(req *request, query string) bool {
	if req == nil {
		return false
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(req.name.Get()), q) ||
		strings.Contains(strings.ToLower(req.method.Get()), q) ||
		strings.Contains(strings.ToLower(req.url.Get()), q) {
		return true
	}
	if req.bodyMode.Peek() == bodyGraphQL && strings.Contains("gql", q) {
		return true
	}
	return req.kind == modeGRPC && strings.Contains("grpc", q)
}

func filterTree(nodes []*treeNode, query string) []*treeNode {
	if strings.TrimSpace(query) == "" {
		return nodes
	}
	out := make([]*treeNode, 0, len(nodes))
	for _, n := range nodes {
		if n.request != nil {
			if matchesRequest(n.request, query) {
				out = append(out, n)
			}
			continue
		}
		kids := filterTree(n.children, query)
		if len(kids) == 0 {
			continue
		}
		clone := *n
		clone.children = kids
		out = append(out, &clone)
	}
	return out
}

func filterHistory(entries []*historyEntry, query string) []*historyEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return entries
	}
	out := make([]*historyEntry, 0, len(entries))
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.Name), q) ||
			strings.Contains(strings.ToLower(entry.Method), q) ||
			strings.Contains(strings.ToLower(entry.URL), q) {
			out = append(out, entry)
		}
	}
	return out
}

func countRequests(n *treeNode) int {
	if n.request != nil {
		return 1
	}
	total := 0
	for _, child := range n.children {
		total += countRequests(child)
	}
	return total
}

func buildRuntimeWorkspace(nodes []workspace.Node) ([]*treeNode, map[string]*request, []string) {
	requests := make(map[string]*request)
	expanded := make([]string, 0)
	return buildRuntimeNodes(nodes, requests, &expanded), requests, expanded
}

func buildRuntimeNodes(nodes []workspace.Node, requests map[string]*request, expanded *[]string) []*treeNode {
	out := make([]*treeNode, 0, len(nodes))
	for _, value := range nodes {
		switch value.Kind {
		case workspace.NodeRequest:
			if value.Request == nil {
				continue
			}
			req := requestFromModel(*value.Request)
			requests[req.id] = req
			out = append(out, requestNode(req))
		case workspace.NodeFolder, workspace.NodeCollection:
			kind := nodeFolder
			if value.Kind == workspace.NodeCollection {
				kind = nodeCollection
			}
			node := containerNode(kind, value.ID, value.Name)
			*expanded = append(*expanded, value.ID)
			for _, child := range buildRuntimeNodes(value.Children, requests, expanded) {
				appendChild(node, child)
			}
			out = append(out, node)
		}
	}
	return out
}
