// Package logging provides the local file logger used by WireReq.
package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	logFileName = "wirereq.log"
	maxSizeMB   = 1
	maxBackups  = 3
	maxAgeDays  = 14
)

// New creates a slog logger that writes to dir/wirereq.log with rotation.
// Callers must close the returned Closer before the process exits.
func New(dir string) (*slog.Logger, io.Closer, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, nil, errors.New("logging: empty directory")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, fmt.Errorf("logging: create directory: %w", err)
	}
	writer := &lumberjack.Logger{
		Filename:   filepath.Join(dir, logFileName),
		MaxSize:    maxSizeMB,
		MaxBackups: maxBackups,
		MaxAge:     maxAgeDays,
		Compress:   false,
		LocalTime:  true,
	}
	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	})
	return slog.New(handler), writer, nil
}

// Discard returns a logger that drops all records. It is useful in tests.
func Discard() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// SafeURL removes credentials, query strings, and fragments from raw so it
// can be written to logs. It returns an empty string for non-absolute URLs.
func SafeURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.RawFragment = ""
	return u.String()
}

// SafeHost returns only the host and optional port from raw. It returns an
// empty string when raw cannot be parsed as an absolute URL.
func SafeHost(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Host
}
