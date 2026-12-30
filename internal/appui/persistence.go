package appui

import (
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

// autosaveDelay is how long after the last edit the workspace is written.
const autosaveDelay = 500 * time.Millisecond

func (a *App) snapshotWorkspace() workspace.Workspace {
	return a.workspaceSnapshot(false)
}

// workspaceSnapshot builds the persisted model. With key true, editor texts
// and saved response bodies are replaced by cheap version tokens so change
// detection can run on every edit without encoding the whole workspace.
func (a *App) workspaceSnapshot(key bool) workspace.Workspace {
	// treeRev makes structural changes (new requests, moves, deletions)
	// part of the watched snapshot even though the tree itself is not encoded.
	_ = a.treeRev.Get()

	ws := workspace.Workspace{
		SchemaVersion:     workspace.SchemaVersion,
		ActiveEnvironment: a.env.Get(),
		Preferences:       a.preferencesSnapshot(),
	}
	for _, root := range a.collections {
		ws.Nodes = append(ws.Nodes, nodeFromTree(root, key))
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

func nodeFromTree(node *treeNode, key bool) workspace.Node {
	switch node.kind {
	case nodeRequest:
		if node.request == nil {
			return workspace.Node{}
		}
		model := node.request.toWorkspaceWith(key)
		return workspace.Node{ID: node.id, Kind: workspace.NodeRequest, Name: model.Name, Request: &model}
	case nodeCollection, nodeFolder:
		out := workspace.Node{ID: node.id, Kind: workspace.NodeCollection, Name: node.name.Get()}
		if node.kind == nodeFolder {
			out.Kind = workspace.NodeFolder
		}
		for _, child := range node.children {
			if converted := nodeFromTree(child, key); converted.ID != "" {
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
	raw, err := json.Marshal(a.workspaceSnapshot(false))
	if err != nil {
		return ""
	}
	return string(raw)
}

// snapshotKey returns a cheap fingerprint of every persisted field that the
// autosave watcher follows on each edit.
func (a *App) snapshotKey() string {
	raw, err := json.Marshal(a.workspaceSnapshot(true))
	if err != nil {
		return ""
	}
	return string(raw)
}

// encodeWorkspaceSnapshot builds the persisted bytes and their change key.
// Both are captured on the UI thread; the caller writes the bytes away from it.
func (a *App) encodeWorkspaceSnapshot() (raw []byte, key string, err error) {
	keyBytes, err := json.Marshal(a.workspaceSnapshot(true))
	if err != nil {
		return nil, "", err
	}
	raw, err = store.Encode(a.workspaceSnapshot(false))
	if err != nil {
		return nil, "", err
	}
	return raw, string(keyBytes), nil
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
	key := a.snapshotKey()
	if key == "" || key == a.savedKey {
		return
	}
	ws := a.workspaceSnapshot(false)
	a.saveGen++
	gen := a.saveGen
	a.saveWriting = true
	go func() {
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
