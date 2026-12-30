package appui

import (
	"github.com/liwook/WireReq/locales"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

// requestTarget is the container that a new request should join: a selected
// collection or folder, the selected request's parent, or the first
// collection.
func (a *App) requestTarget() *treeNode {
	if node := a.nodes[a.treeSelected.Peek()]; node != nil {
		switch node.kind {
		case nodeCollection, nodeFolder:
			return node
		case nodeRequest:
			if node.parent != nil {
				return node.parent
			}
		}
	}
	if len(a.collections) > 0 {
		return a.collections[0]
	}
	return nil
}

// ensureTarget resolves target to a collection or folder, creating a default
// collection when the workspace has none.
func (a *App) ensureTarget(target *treeNode) *treeNode {
	if target != nil && a.nodes[target.id] == target {
		switch target.kind {
		case nodeCollection, nodeFolder:
			return target
		case nodeRequest:
			if target.parent != nil {
				return target.parent
			}
		}
	}
	if len(a.collections) == 0 {
		collection := containerNode(nodeCollection, workspace.NewID("col"), locales.Msg0002())
		a.collections = append(a.collections, collection)
		a.nodes[collection.id] = collection
	}
	return a.collections[0]
}

func (a *App) newRequestIn(target *treeNode, mode int) {
	a.newRequestInWith(target, newEmptyRequest(mode))
}

func (a *App) newGraphQLRequest() {
	a.newRequestInWith(a.requestTarget(), newEmptyGraphQLRequest())
}

func (a *App) newRequestInWith(target *treeNode, req *request) {
	target = a.ensureTarget(target)
	node := requestNode(req)
	appendChild(target, node)
	a.nodes[node.id] = node
	a.requests[req.id] = req
	a.expandTo(target)
	a.treeRev.Update(func(n int) int { return n + 1 })
	a.openRequest(req)
}

func (a *App) addCollection() {
	node := containerNode(nodeCollection, workspace.NewID("col"), "新集合")
	a.collections = append(a.collections, node)
	a.nodes[node.id] = node
	a.treeSelected.Set(node.id)
	a.treeRev.Update(func(n int) int { return n + 1 })
}

func (a *App) addFolder(parent *treeNode) {
	if parent == nil || (parent.kind != nodeCollection && parent.kind != nodeFolder) {
		return
	}
	folder := containerNode(nodeFolder, workspace.NewID("folder"), "新文件夹")
	appendChild(parent, folder)
	a.nodes[folder.id] = folder
	a.expandTo(parent)
	a.treeSelected.Set(folder.id)
	a.treeRev.Update(func(n int) int { return n + 1 })
}

func (a *App) expandTo(node *treeNode) {
	for ; node != nil; node = node.parent {
		a.treeExpanded.Add(node.id)
	}
}

func (a *App) beginRename(node *treeNode) {
	if node == nil || node.name == nil || a.nodes[node.id] != node {
		return
	}
	a.renameDraft.Set(node.nameNow())
	a.renameTarget.Set(node)
}

func (a *App) commitRename() {
	node := a.renameTarget.Peek()
	if node == nil {
		return
	}
	name := strings.TrimSpace(a.renameDraft.Peek())
	if name == "" {
		return
	}
	node.name.Set(name)
	a.renameTarget.Set(nil)
}

func (a *App) renameDialog() {
	ui.DialogFor(a.renameTarget, func(_ *treeNode, _ ui.Element) {
		ui.Column().Style(s.Width(320), s.Gap(10)).Children(func() {
			ui.Text(locales.Msg0188).Style(fontSize(15), s.FontWeight(s.Bold))
			ui.TextInput(a.renameDraft).OnSubmit(func() { a.commitRename() }).
				Label(locales.Msg0189()).Style(s.Width(s.Fill))
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(locales.Msg0018).OnClick(func() { a.renameTarget.Set(nil) })
				ui.Button(locales.Msg0190).Disabled(func() bool {
					return strings.TrimSpace(a.renameDraft.Get()) == ""
				}).OnClick(func() { a.commitRename() })
			})
		})
	})
}

func (a *App) beginDelete(node *treeNode) {
	if node == nil || a.nodes[node.id] != node {
		return
	}
	if node.kind == nodeCollection && len(a.collections) <= 1 {
		return
	}
	a.deleteTarget.Set(node)
	a.deleteOpen.Set(true)
}

func deleteDialogTitle(node *treeNode) string {
	if node == nil {
		return ""
	}
	switch node.kind {
	case nodeCollection:
		return locales.Msg0191(node.nameNow())
	case nodeFolder:
		return locales.Msg0192(node.nameNow())
	case nodeRequest:
		return locales.Msg0193(node.nameNow())
	default:
		return locales.Msg0194()
	}
}

func deleteDialogMessage(node *treeNode) string {
	if node == nil || node.kind == nodeRequest {
		return locales.Msg0017()
	}
	count := countRequests(node)
	if count > 0 {
		return locales.Msg0195(count)
	}
	return locales.Msg0017()
}

func (a *App) deleteDialog() {
	ui.AlertDialog(a.deleteOpen,
		func() string { return deleteDialogTitle(a.deleteTarget.Get()) },
		func() string { return deleteDialogMessage(a.deleteTarget.Get()) },
		ui.AlertButton{Label: locales.Msg0018(), OnClick: func() { a.deleteTarget.Set(nil) }},
		ui.AlertButton{Label: locales.Msg0019(), Destructive: true, OnClick: func() {
			node := a.deleteTarget.Peek()
			a.deleteTarget.Set(nil)
			a.deleteNode(node)
		}},
	)
}

func collectSubtree(node *treeNode, requestIDs, nodeIDs map[string]bool) {
	if node == nil {
		return
	}
	nodeIDs[node.id] = true
	if node.request != nil {
		requestIDs[node.request.id] = true
	}
	for _, child := range node.children {
		collectSubtree(child, requestIDs, nodeIDs)
	}
}

func (a *App) deleteNode(node *treeNode) {
	if node == nil || a.nodes[node.id] != node {
		return
	}
	if node.kind == nodeCollection && len(a.collections) <= 1 {
		return
	}
	requestIDs := make(map[string]bool)
	nodeIDs := make(map[string]bool)
	collectSubtree(node, requestIDs, nodeIDs)
	a.closeWebSocketsForIDs(requestIDs)
	a.forgetRequestSecrets(requestIDs)

	if parent := node.parent; parent != nil {
		parent.children = slices.DeleteFunc(slices.Clone(parent.children), func(n *treeNode) bool {
			return n == node
		})
	} else {
		a.collections = slices.DeleteFunc(slices.Clone(a.collections), func(n *treeNode) bool {
			return n == node
		})
	}
	for id := range nodeIDs {
		delete(a.nodes, id)
		a.treeExpanded.Delete(id)
	}
	for id := range requestIDs {
		delete(a.requests, id)
	}
	a.closeTabsForIDs(requestIDs)
	a.treeRev.Update(func(n int) int { return n + 1 })
	a.syncTreeSelection()
}

func (a *App) closeTabsForIDs(removed map[string]bool) {
	for _, mode := range []int{modeHTTP, modeWS} {
		tabs := a.tabGroup(mode).tabs
		selected := a.tabGroup(mode).selected
		list := tabs.Peek()
		if len(list) == 0 {
			continue
		}
		var active *request
		if index := selected.Peek(); index >= 0 && index < len(list) {
			active = list[index]
		}
		next := make([]*request, 0, len(list))
		changed := false
		for _, req := range list {
			if removed[req.id] {
				changed = true
				continue
			}
			next = append(next, req)
		}
		if !changed {
			continue
		}
		newSelected := 0
		switch {
		case active != nil && !removed[active.id]:
			for i, req := range next {
				if req == active {
					newSelected = i
					break
				}
			}
		case len(next) > 0:
			newSelected = selected.Peek()
			if newSelected >= len(next) {
				newSelected = len(next) - 1
			}
			if newSelected < 0 {
				newSelected = 0
			}
		}
		tabs.Set(next)
		selected.Set(newSelected)
	}
}

func (a *App) syncTreeSelection() {
	var active *request
	if a.mode.Peek() == modeHTTP {
		active = a.tabs[modeHTTP].active.Peek()
	} else {
		active = a.tabs[modeWS].active.Peek()
	}
	if active != nil {
		a.treeSelected.Set(active.id)
	} else {
		a.treeSelected.Set("")
	}
}

func (a *App) moveTargets(node *treeNode) []*treeNode {
	if node == nil || (node.kind != nodeRequest && node.kind != nodeFolder) {
		return nil
	}
	var targets []*treeNode
	var walk func(*treeNode)
	walk = func(parent *treeNode) {
		for _, child := range parent.children {
			if child.kind != nodeFolder || containsNode(node, child) {
				continue
			}
			targets = append(targets, child)
			walk(child)
		}
	}
	for _, collection := range a.collections {
		if !containsNode(node, collection) {
			targets = append(targets, collection)
		}
		walk(collection)
	}
	return targets
}

func containsNode(node, candidate *treeNode) bool {
	if candidate == nil {
		return false
	}
	for current := candidate; current != nil; current = current.parent {
		if current == node {
			return true
		}
	}
	return false
}

func moveTargetLabel(target *treeNode) string {
	if target == nil {
		return ""
	}
	if target.kind == nodeFolder {
		var parts []string
		for node := target; node != nil && node.kind == nodeFolder; node = node.parent {
			parts = append([]string{node.nameNow()}, parts...)
		}
		return strings.Join(parts, " / ")
	}
	return locales.Msg0196() + target.nameNow()
}

func (a *App) moveNode(node, target *treeNode) {
	if node == nil || target == nil || node == target {
		return
	}
	if a.nodes[node.id] != node || a.nodes[target.id] != target {
		return
	}
	switch node.kind {
	case nodeRequest:
		if target.kind != nodeCollection && target.kind != nodeFolder {
			return
		}
	case nodeFolder:
		if target.kind != nodeCollection && target.kind != nodeFolder {
			return
		}
		if containsNode(node, target) {
			return
		}
	default:
		return
	}
	if target == node.parent {
		return
	}
	if parent := node.parent; parent != nil {
		parent.children = slices.DeleteFunc(slices.Clone(parent.children), func(n *treeNode) bool {
			return n == node
		})
	}
	appendChild(target, node)
	a.expandTo(target)
	a.treeRev.Update(func(n int) int { return n + 1 })
}

func (a *App) treeContextMenu(node *treeNode, menu *ui.Menu) {
	if node == nil {
		return
	}
	switch node.kind {
	case nodeCollection:
		menu.Item(locales.Msg0197()).OnClick(func() { a.newRequestIn(node, a.mode.Peek()) })
		menu.Item(locales.Msg0198()).OnClick(func() { a.addFolder(node) })
		menu.Separator()
		menu.Item(locales.Msg0188()).OnClick(func() { a.beginRename(node) })
		menu.Item(locales.Msg0199()).OnClick(func() { a.beginDelete(node) }).
			Disabled(len(a.collections) <= 1)
		menu.Separator()
		menu.Item(locales.Msg0200()).OnClick(func() { a.openExportDialogForNode(node) })
	case nodeFolder:
		menu.Item(locales.Msg0197()).OnClick(func() { a.newRequestIn(node, a.mode.Peek()) })
		menu.Item(locales.Msg0201()).OnClick(func() { a.addFolder(node) })
		menu.Separator()
		menu.Item(locales.Msg0188()).OnClick(func() { a.beginRename(node) })
		a.addMoveMenu(menu, node)
		menu.Item(locales.Msg0202()).OnClick(func() { a.beginDelete(node) })
		menu.Separator()
		menu.Item(locales.Msg0200()).OnClick(func() { a.openExportDialogForNode(node) })
	case nodeRequest:
		menu.Item(locales.Msg0188()).OnClick(func() { a.beginRename(node) })
		a.addMoveMenu(menu, node)
		menu.Item(locales.Msg0203()).OnClick(func() { a.beginDelete(node) })
		menu.Separator()
		menu.Item(locales.Msg0200()).OnClick(func() { a.openExportDialogForNode(node) })
	}
}

func (a *App) addMoveMenu(menu *ui.Menu, node *treeNode) {
	targets := a.moveTargets(node)
	if len(targets) == 0 {
		return
	}
	menu.Submenu(locales.Msg0204(), func(sub *ui.Menu) {
		for _, target := range targets {
			target := target
			sub.Item(moveTargetLabel(target)).OnClick(func() { a.moveNode(node, target) })
		}
	})
}
