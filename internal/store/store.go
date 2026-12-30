// Package store persists the WireReq workspace in the user's application data
// directory. It does not depend on MyGo; the caller supplies the directory.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/liwook/WireReq/internal/workspace"
)

const (
	workspaceFile = "workspace.json"
	backupFile    = "workspace.bak.json"
)

// ErrUnsupportedVersion reports a workspace written by a newer app version.
var ErrUnsupportedVersion = errors.New("store: unsupported workspace schema version")

// LoadResult describes what Store.Load found.
type LoadResult struct {
	Workspace workspace.Workspace
	Found     bool
	Recovered bool
}

// Store reads and writes one workspace directory.
type Store struct {
	dir     string
	mu      sync.Mutex
	written []byte // last bytes SaveRaw wrote, rotated into the backup next time
}

// Open creates dir when needed and returns a store for it.
func Open(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("store: empty data directory")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("store: create data directory: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir returns the directory the store keeps its files in.
func (s *Store) Dir() string { return s.dir }

// Load reads workspace.json. When the main file is corrupt and the backup is
// valid, Load returns the backup with Recovered set. A missing file is not an
// error: Found is false.
func (s *Store) Load() (LoadResult, error) {
	primary := filepath.Join(s.dir, workspaceFile)
	backup := filepath.Join(s.dir, backupFile)

	raw, err := os.ReadFile(primary)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return LoadResult{}, nil
		}
		return LoadResult{}, fmt.Errorf("store: read workspace: %w", err)
	}

	ws, err := decodeWorkspace(raw)
	if err == nil {
		return LoadResult{Workspace: ws, Found: true}, nil
	}
	if errors.Is(err, ErrUnsupportedVersion) {
		return LoadResult{}, err
	}

	backupRaw, backupErr := os.ReadFile(backup)
	if backupErr != nil {
		return LoadResult{}, fmt.Errorf("store: decode workspace: %w (no usable backup: %v)", err, backupErr)
	}
	ws, backupErr = decodeWorkspace(backupRaw)
	if backupErr != nil {
		return LoadResult{}, fmt.Errorf("store: decode workspace: %w (backup: %v)", err, backupErr)
	}
	return LoadResult{Workspace: ws, Found: true, Recovered: true}, nil
}

// Encode returns the bytes Save writes for ws, with SchemaVersion set.
func Encode(ws workspace.Workspace) ([]byte, error) {
	ws.SchemaVersion = workspace.SchemaVersion
	raw, err := json.MarshalIndent(ws, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("store: encode workspace: %w", err)
	}
	return append(raw, '\n'), nil
}

// Save writes the workspace atomically. If the previous workspace is valid, it
// is first copied to workspace.bak.json.
func (s *Store) Save(ws workspace.Workspace) error {
	raw, err := Encode(ws)
	if err != nil {
		return err
	}
	return s.SaveRaw(raw)
}

// SaveRaw writes workspace bytes already encoded by Encode atomically. The
// next save rotates the bytes this save wrote into the backup file without
// decoding anything again. raw is kept until the next save, so callers must
// not modify it afterwards.
func (s *Store) SaveRaw(raw []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	primary := filepath.Join(s.dir, workspaceFile)
	backup := filepath.Join(s.dir, backupFile)

	if len(s.written) > 0 {
		if err := writeAtomic(backup, s.written); err != nil {
			return fmt.Errorf("store: write backup: %w", err)
		}
	} else if old, readErr := os.ReadFile(primary); readErr == nil {
		if _, decodeErr := decodeWorkspace(old); decodeErr == nil {
			if err := writeAtomic(backup, old); err != nil {
				return fmt.Errorf("store: write backup: %w", err)
			}
		}
	}

	if err := writeAtomic(primary, raw); err != nil {
		return fmt.Errorf("store: write workspace: %w", err)
	}
	s.written = raw
	return nil
}

func decodeWorkspace(raw []byte) (workspace.Workspace, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return workspace.Workspace{}, errors.New("store: empty workspace")
	}
	var header struct {
		SchemaVersion int `json:"schemaVersion"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return workspace.Workspace{}, err
	}
	switch {
	case header.SchemaVersion == 0 || header.SchemaVersion == 1:
		return workspace.DecodeV1(raw)
	case header.SchemaVersion == 2:
		return workspace.DecodeV2(raw)
	case header.SchemaVersion > workspace.SchemaVersion:
		return workspace.Workspace{}, fmt.Errorf("%w: %d", ErrUnsupportedVersion, header.SchemaVersion)
	case header.SchemaVersion < workspace.SchemaVersion:
		return workspace.Workspace{}, fmt.Errorf("%w: %d", ErrUnsupportedVersion, header.SchemaVersion)
	}
	var ws workspace.Workspace
	if err := json.Unmarshal(raw, &ws); err != nil {
		return workspace.Workspace{}, err
	}
	return ws, nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
