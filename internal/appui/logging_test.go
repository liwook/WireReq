package appui

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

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
