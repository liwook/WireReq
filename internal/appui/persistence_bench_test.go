package appui

import (
	"strconv"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
)

func benchmarkWorkspace(requestCount, bodySize int) workspace.Workspace {
	body := `{"data":"` + strings.Repeat("x", bodySize) + `"}`
	children := make([]workspace.Node, 0, requestCount)
	for i := 0; i < requestCount; i++ {
		req := workspace.Request{
			ID:      workspace.NewID("req"),
			Name:    "bench",
			Kind:    workspace.KindHTTP,
			Method:  "POST",
			URL:     "https://api.example.com/v1/bench",
			Headers: []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
			Body:    workspace.Body{Mode: workspace.BodyJSON, Text: body},
		}
		children = append(children, fixtureRequestNode(req))
	}
	return workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID:       workspace.NewID("col"),
			Kind:     workspace.NodeCollection,
			Name:     "bench",
			Children: children,
		}},
		Environments: []workspace.Environment{{ID: "env-dev", Name: "dev"}},
	}
}

func benchmarkApp(b *testing.B, requestCount, bodySize int) *App {
	b.Helper()
	dir := b.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		b.Fatal(err)
	}
	if err := st.Save(benchmarkWorkspace(requestCount, bodySize)); err != nil {
		b.Fatal(err)
	}
	app, err := New(Options{DataDir: dir, Secrets: newMemorySecrets()})
	if err != nil {
		b.Fatal(err)
	}
	return app
}

// BenchmarkSnapshotKey measures the autosave watcher getter that runs on every
// edit: it walks the tree with bodies replaced by buffer versions.
func BenchmarkSnapshotKey(b *testing.B) {
	app := benchmarkApp(b, 200, 50<<10)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if app.snapshotKey() == "" {
			b.Fatal("empty snapshot key")
		}
	}
}

// BenchmarkSnapshotJSON measures encoding the whole workspace model, which the
// autosave path now does only after the debounce fires.
func BenchmarkSnapshotJSON(b *testing.B) {
	app := benchmarkApp(b, 200, 50<<10)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if app.snapshotJSON() == "" {
			b.Fatal("empty snapshot")
		}
	}
}

// BenchmarkFlushSave measures a debounced save: encode the workspace once and
// write it through SaveRaw.
func BenchmarkFlushSave(b *testing.B) {
	app := benchmarkApp(b, 200, 50<<10)
	var req *request
	for _, r := range app.requests {
		req = r
		break
	}
	if req == nil {
		b.Fatal("no request loaded")
	}
	key := req.url
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key.Set("https://example.com/" + strconv.Itoa(i))
		app.flushSave()
	}
}
