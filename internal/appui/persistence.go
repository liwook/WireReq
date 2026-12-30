package appui

import (
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

// autosaveDelay is how long after the last edit the workspace is written.
const autosaveDelay = 500 * time.Millisecond

// snapshotWorkspace returns the persisted model. Callers read outside any
// binding, so Untrack marks the reads as one-shot on purpose.
func (a *App) snapshotWorkspace() workspace.Workspace {
	return ui.Untrack(func() workspace.Workspace { return a.workspaceSnapshotMode(snapshotFull) })
}

// workspaceSnapshotMode builds the persisted model in the given mode. The
// autosave watcher calls it in snapshotKey mode inside its binding, so the
// reads subscribe.
func (a *App) workspaceSnapshotMode(mode snapshotMode) workspace.Workspace {
	// treeRev makes structural changes (new requests, moves, deletions)
	// part of the watched snapshot even though the tree itself is not encoded.
	_ = a.treeRev.Get()

	ws := workspace.Workspace{
		SchemaVersion:     workspace.SchemaVersion,
		ActiveEnvironment: a.env.Get(),
		Preferences:       a.preferencesSnapshot(),
	}
	for _, root := range a.collections {
		ws.Nodes = append(ws.Nodes, nodeFromTree(root, mode))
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

func nodeFromTree(node *treeNode, mode snapshotMode) workspace.Node {
	switch node.kind {
	case nodeRequest:
		if node.request == nil {
			return workspace.Node{}
		}
		model := node.request.toWorkspaceWith(mode)
		return workspace.Node{ID: node.id, Kind: workspace.NodeRequest, Name: model.Name, Request: &model}
	case nodeCollection, nodeFolder:
		out := workspace.Node{ID: node.id, Kind: workspace.NodeCollection, Name: node.name.Get()}
		if node.kind == nodeFolder {
			out.Kind = workspace.NodeFolder
		}
		for _, child := range node.children {
			if converted := nodeFromTree(child, mode); converted.ID != "" {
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
	httpList := a.tabs[modeHTTP].tabs.Get()
	wsList := a.tabs[modeWS].tabs.Get()
	grpcList := a.tabs[modeGRPC].tabs.Get()
	session.HTTPTabs = collect(httpList)
	session.WSTabs = collect(wsList)
	session.GRPCTabs = collect(grpcList)
	session.HTTPSelected = selectedInSession(httpList, a.tabs[modeHTTP].selected.Get(), session.HTTPTabs)
	session.WSSelected = selectedInSession(wsList, a.tabs[modeWS].selected.Get(), session.WSTabs)
	session.GRPCSelected = selectedInSession(grpcList, a.tabs[modeGRPC].selected.Get(), session.GRPCTabs)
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

// snapshotKey returns a cheap fingerprint of every persisted field that the
// autosave watcher follows on each edit.
func (a *App) snapshotKey() string {
	raw, err := json.Marshal(a.workspaceSnapshotMode(snapshotKey))
	if err != nil {
		return ""
	}
	return string(raw)
}

// encodeWorkspaceSnapshot builds the persisted bytes and their change key.
// Both are captured on the UI thread; the caller writes the bytes away from it.
func (a *App) encodeWorkspaceSnapshot() (raw []byte, key string, err error) {
	key = ui.Untrack(a.snapshotKey)
	ws := ui.Untrack(func() workspace.Workspace { return a.workspaceSnapshotMode(snapshotFull) })
	raw, err = store.Encode(ws)
	if err != nil {
		return nil, "", err
	}
	return raw, key, nil
}

// requestBodies holds immutable editor snapshots taken on the UI thread.
type requestBodies struct {
	body         editor.Snapshot
	gqlQuery     editor.Snapshot
	gqlVariables editor.Snapshot
	grpcMessage  editor.Snapshot
}

func editorSnapshot(state *editor.State) editor.Snapshot {
	if state == nil || state.Buffer == nil {
		return editor.Snapshot{}
	}
	return state.Buffer.Snapshot()
}

// captureRequestBodies snapshots every request's editors so the save goroutine
// can materialize their text off the UI thread without reading signals.
func (a *App) captureRequestBodies() map[string]requestBodies {
	bodies := make(map[string]requestBodies, len(a.requests))
	for id, req := range a.requests {
		bodies[id] = requestBodies{
			body:         editorSnapshot(req.body),
			gqlQuery:     editorSnapshot(req.gqlQuery),
			gqlVariables: editorSnapshot(req.gqlVariables),
			grpcMessage:  editorSnapshot(req.grpcMessage),
		}
	}
	return bodies
}

// fillRequestBodies fills the editor texts a snapshotDeferred model left empty.
func fillRequestBodies(nodes []workspace.Node, bodies map[string]requestBodies) {
	for i := range nodes {
		node := &nodes[i]
		if req := node.Request; req != nil {
			if snap, ok := bodies[req.ID]; ok {
				req.Body.Text = snap.body.String()
				if req.Body.GraphQL != nil {
					req.Body.GraphQL.Query = snap.gqlQuery.String()
					req.Body.GraphQL.Variables = snap.gqlVariables.String()
				}
				if req.GRPC != nil {
					req.GRPC.MessageJSON = snap.grpcMessage.String()
				}
			}
		}
		if len(node.Children) > 0 {
			fillRequestBodies(node.Children, bodies)
		}
	}
}

func (a *App) installAutosave() {
	ui.Watch(a.snapshotKey, func(key, _ string) {
		if key == "" || key == a.savedKey {
			return
		}
		a.scheduleSave()
	})
	ui.OnCleanup(func() {
		if a.saveTimer != nil {
			a.saveTimer()
			a.saveTimer = nil
		}
		a.flushSave()
	})
}

func (a *App) scheduleSave() {
	if a.saveTimer != nil {
		a.saveTimer()
	}
	ctx := ui.Current()
	a.saveTimer = ctx.After(autosaveDelay, func() {
		a.saveTimer = nil
		a.saveAsync(ctx)
	})
}

// saveAsync captures the workspace model on the UI thread and encodes and
// writes it from a goroutine. Writes are ordered by generation so a
// synchronous flush always wins over an older write still in flight.
func (a *App) saveAsync(ctx *ui.Context) {
	if a.saveWriting {
		a.saveQueued = true
		return
	}
	key := ui.Untrack(a.snapshotKey)
	if key == "" || key == a.savedKey {
		return
	}
	ws := ui.Untrack(func() workspace.Workspace { return a.workspaceSnapshotMode(snapshotDeferred) })
	bodies := a.captureRequestBodies()
	a.saveGen++
	gen := a.saveGen
	a.saveWriting = true
	go func() {
		fillRequestBodies(ws.Nodes, bodies)
		raw, err := store.Encode(ws)
		if err == nil {
			a.saveWriteMu.Lock()
			if gen > a.writtenGen {
				err = a.store.SaveRaw(raw)
				if err == nil {
					a.writtenGen = gen
				}
			}
			a.saveWriteMu.Unlock()
		}
		ctx.Post(func() {
			a.saveWriting = false
			if err != nil {
				a.reportSaveError(err)
			} else if gen > a.savedGen {
				a.savedGen = gen
				a.savedKey = key
				a.lastSaveError = ""
			}
			if a.saveQueued {
				a.saveQueued = false
				a.saveAsync(ctx)
			}
		})
	}()
}

// flushSave writes pending changes synchronously, reporting any error. It runs
// before the window closes and in tests that reopen the workspace.
func (a *App) flushSave() {
	raw, key, err := a.encodeWorkspaceSnapshot()
	if err != nil {
		a.reportSaveError(err)
		return
	}
	if key == a.savedKey {
		return
	}
	a.saveGen++
	gen := a.saveGen
	a.saveWriteMu.Lock()
	err = a.store.SaveRaw(raw)
	if err == nil {
		a.writtenGen = gen
	}
	a.saveWriteMu.Unlock()
	if err != nil {
		a.reportSaveError(err)
		return
	}
	a.savedGen = gen
	a.savedKey = key
	a.lastSaveError = ""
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
