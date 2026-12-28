package appui

import (
	"encoding/json"
	"github.com/liwook/WireReq/locales"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

func (a *App) snapshotWorkspace() workspace.Workspace {
	// treeRev makes structural changes (new requests, moves, deletions)
	// part of the watched snapshot even though the tree itself is not encoded.
	_ = a.treeRev.Get()

	ws := workspace.Workspace{
		SchemaVersion:     workspace.SchemaVersion,
		ActiveEnvironment: a.env.Get(),
		Preferences:       a.preferencesSnapshot(),
	}
	for _, root := range a.collections {
		ws.Nodes = append(ws.Nodes, nodeFromTree(root))
	}
	for _, env := range a.envs.Get() {
		ws.Environments = append(ws.Environments, env.toWorkspace())
	}
	for _, entry := range a.history.Get() {
		ws.History = append(ws.History, entry.HistoryEntry)
	}
	ws.Session = a.sessionSnapshot()
	return ws
}

func nodeFromTree(node *treeNode) workspace.Node {
	switch node.kind {
	case nodeRequest:
		if node.request == nil {
			return workspace.Node{}
		}
		model := node.request.toWorkspace()
		return workspace.Node{ID: node.id, Kind: workspace.NodeRequest, Name: model.Name, Request: &model}
	case nodeCollection, nodeFolder:
		out := workspace.Node{ID: node.id, Kind: workspace.NodeCollection, Name: node.name.Get()}
		if node.kind == nodeFolder {
			out.Kind = workspace.NodeFolder
		}
		for _, child := range node.children {
			if converted := nodeFromTree(child); converted.ID != "" {
				out.Children = append(out.Children, converted)
			}
		}
		return out
	}
	return workspace.Node{}
}

func (a *App) sessionSnapshot() workspace.Session {
	session := workspace.Session{Mode: "http"}
	switch a.mode.Get() {
	case modeWS:
		session.Mode = "ws"
	case modeGRPC:
		session.Mode = "grpc"
	}
	collect := func(list []*request) []workspace.SessionTab {
		out := make([]workspace.SessionTab, 0, len(list))
		for _, req := range list {
			if req == nil || req.ephemeral {
				continue
			}
			section := req.section.Get()
			if req.kind == modeGRPC {
				section = req.grpcSection.Get()
			}
			out = append(out, workspace.SessionTab{RequestID: req.id, Section: section})
		}
		return out
	}
	httpList := a.httpTabs.Get()
	wsList := a.wsTabs.Get()
	grpcList := a.grpcTabs.Get()
	session.HTTPTabs = collect(httpList)
	session.WSTabs = collect(wsList)
	session.GRPCTabs = collect(grpcList)
	session.HTTPSelected = selectedInSession(httpList, a.httpSelected.Get(), session.HTTPTabs)
	session.WSSelected = selectedInSession(wsList, a.wsSelected.Get(), session.WSTabs)
	session.GRPCSelected = selectedInSession(grpcList, a.grpcSelected.Get(), session.GRPCTabs)
	return session
}

func selectedInSession(list []*request, selected int, saved []workspace.SessionTab) int {
	if selected < 0 || selected >= len(list) || len(saved) == 0 {
		return 0
	}
	id := list[selected].id
	for i, tab := range saved {
		if tab.RequestID == id {
			return i
		}
	}
	return 0
}

func (a *App) snapshotJSON() string {
	raw, err := json.Marshal(a.snapshotWorkspace())
	if err != nil {
		return ""
	}
	return string(raw)
}

func (a *App) installAutosave() {
	ui.Watch(a.snapshotJSON, func(snapshot, _ string) {
		if snapshot == "" || snapshot == a.lastSaved {
			return
		}
		var ws workspace.Workspace
		if err := json.Unmarshal([]byte(snapshot), &ws); err != nil {
			a.reportSaveError(err)
			return
		}
		if err := a.store.Save(ws); err != nil {
			a.reportSaveError(err)
			return
		}
		a.lastSaved = snapshot
		a.lastSaveError = ""
	})
}

func (a *App) reportSaveError(err error) {
	msg := err.Error()
	if msg == a.lastSaveError {
		return
	}
	a.lastSaveError = msg
	a.logSaveError(err)
	ui.Current().Toast(locales.Msg0046() + msg)
}

func (a *App) logSaveError(err error) {
	a.logger.Error("save workspace failed", "err", err)
}
