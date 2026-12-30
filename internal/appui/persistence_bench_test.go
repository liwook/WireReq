package appui

import (
	"encoding/json"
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

// BenchmarkSnapshotJSON measures the autosave dependency getter: every editor
// change wakes it, and it walks the whole tree and marshals the workspace.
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

// BenchmarkAutosaveSave measures the current synchronous autosave path: the
// snapshot string is decoded, then store.Save encodes it again and writes it.
func BenchmarkAutosaveSave(b *testing.B) {
	app := benchmarkApp(b, 200, 50<<10)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var ws workspace.Workspace
		if err := json.Unmarshal([]byte(app.snapshotJSON()), &ws); err != nil {
			b.Fatal(err)
		}
		if err := app.store.Save(ws); err != nil {
			b.Fatal(err)
		}
	}
}
