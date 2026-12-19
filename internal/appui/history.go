package appui

import (
	"github.com/liwook/WireReq/internal/i18n"
	"net/url"
	"strings"
	"time"

	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
)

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
		a.notice.Set(i18n.S("这条历史记录对应的请求已不存在。"))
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
