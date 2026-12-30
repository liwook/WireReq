package appui

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutosaveDebouncesAndWritesAsync(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	tt.Frame()
	req := app.tabs[modeHTTP].active.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}

	req.url.Set("https://example.com/debounced")
	req.bodyMode.Set(bodyJSON)
	req.body.Buffer.Reset(`{"ok":true}`)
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
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}

	reloaded := reopenApp(t, app, nil)
	got := reloaded.requests[req.id]
	if got == nil {
		t.Fatalf("request %q was not persisted", req.id)
	}
	if got.body.Buffer.String() != `{"ok":true}` {
		t.Errorf("persisted body = %q", got.body.Buffer.String())
	}
}
func TestLogSaveError(t *testing.T) {
	app, _ := newTestApp(t)
	var buf bytes.Buffer
	app.logger = slog.New(slog.NewTextHandler(&buf, nil))

	app.logSaveError(errors.New("disk full"))

	text := buf.String()
	if !strings.Contains(text, "save workspace failed") || !strings.Contains(text, "disk full") {
		t.Fatalf("log = %q", text)
	}
}
