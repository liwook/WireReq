package appui

import (
	"time"

	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
)

const maxHistoryEntries = 100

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
			URL:        snapshot.url,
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
	if entry.req != nil && a.requests[entry.req.id] == entry.req {
		a.openRequest(entry.req)
		return
	}
	a.notice.Set("这条历史记录对应的请求已不存在。")
}

func formatHistoryTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.Local().Format("01-02 15:04:05")
}
