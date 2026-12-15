package appui

import (
	"encoding/json"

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
	}
	for _, col := range a.collections {
		if col.kind != nodeCollection {
			continue
		}
		wc := workspace.Collection{ID: col.id, Name: col.name.Get()}
		for _, child := range col.children {
			switch child.kind {
			case nodeFolder:
				wf := workspace.Folder{ID: child.id, Name: child.name.Get()}
				for _, leaf := range child.children {
					if leaf.request != nil {
						wf.Requests = append(wf.Requests, leaf.request.toWorkspace())
					}
				}
				wc.Folders = append(wc.Folders, wf)
			case nodeRequest:
				if child.request != nil {
					wc.Requests = append(wc.Requests, child.request.toWorkspace())
				}
			}
		}
		ws.Collections = append(ws.Collections, wc)
	}
	for _, env := range a.envs.Get() {
		ws.Environments = append(ws.Environments, env.toWorkspace())
	}
	for _, entry := range a.history.Get() {
		ws.History = append(ws.History, entry.HistoryEntry)
	}
	return ws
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
	ui.Current().Toast("保存失败：" + msg)
}

func (a *App) logSaveError(err error) {
	a.logger.Error("save workspace failed", "err", err)
}
