package appui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAutosaveDebouncesAndWritesAsync(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	tt.Frame()
	req := app.httpActive.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}

	req.url.Set("https://example.com/debounced")
	tt.Frame()

	path := filepath.Join(app.store.Dir(), "workspace.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("debounced")) {
		t.Fatal("workspace was written before the debounce delay")
	}

	tt.Advance(autosaveDelay + time.Millisecond)
	waitForUI(t, tt, "debounced autosave write", func() bool {
		if app.saveWriting {
			return false
		}
		raw, err := os.ReadFile(path)
		return err == nil && bytes.Contains(raw, []byte("debounced"))
	})
}
