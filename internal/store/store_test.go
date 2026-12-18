package store

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
)

func testWorkspace() workspace.Workspace {
	return workspace.Workspace{
		Collections: []workspace.Collection{{
			ID:   "col_1",
			Name: "示例项目",
			Requests: []workspace.Request{{
				ID:   "req_1",
				Name: "登录",
				Kind: workspace.KindHTTP,
				Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"username":"demo"}`},
				Auth: workspace.Auth{Type: workspace.AuthBearer, Token: workspace.SensitiveValue{SecretRef: "auth/req_1/token"}},
			}},
		}},
		Environments:      []workspace.Environment{{ID: "env_dev", Name: "dev"}},
		ActiveEnvironment: "env_dev",
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if res, err := s.Load(); err != nil || res.Found {
		t.Fatalf("empty load = %+v, %v; want not found", res, err)
	}
	in := testWorkspace()
	if err := s.Save(in); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Found || res.Recovered {
		t.Fatalf("load result = %+v", res)
	}
	if res.Workspace.SchemaVersion != workspace.SchemaVersion {
		t.Errorf("schema version = %d, want %d", res.Workspace.SchemaVersion, workspace.SchemaVersion)
	}
	if len(res.Workspace.Collections) != 1 || res.Workspace.Collections[0].Requests[0].ID != "req_1" {
		t.Errorf("loaded workspace = %+v", res.Workspace)
	}
	if got := res.Workspace.Collections[0].Requests[0].Auth.Token.SecretRef; got != "auth/req_1/token" {
		t.Errorf("secret ref = %q", got)
	}
}

func TestCorruptPrimaryUsesBackup(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := testWorkspace()
	if err := s.Save(first); err != nil {
		t.Fatal(err)
	}
	second := first
	second.Collections = nil
	if err := s.Save(second); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, backupFile)); err != nil {
		t.Fatalf("backup was not created: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Found || !res.Recovered {
		t.Fatalf("load result = %+v, want recovered", res)
	}
	if len(res.Workspace.Collections) != 1 {
		t.Errorf("recovered workspace lost the first version: %+v", res.Workspace)
	}
}

func TestCorruptPrimaryWithoutBackupFails(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); err == nil {
		t.Fatal("Load succeeded with a corrupt workspace and no backup")
	}
}

func TestUnsupportedVersion(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"schemaVersion":999,"collections":[],"environments":[]}`)
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("Load error = %v, want ErrUnsupportedVersion", err)
	}
}

func TestLoadAndSavePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose Unix permission bits")
	}
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(testWorkspace()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, workspaceFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("workspace permissions = %o, want 600", info.Mode().Perm())
	}
}

func TestSavedAtTimestampRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	ts := time.Date(2026, 12, 14, 23, 45, 0, 0, time.UTC)
	ws := testWorkspace()
	ws.Collections[0].Requests[0].ResponseVariants = []workspace.ResponseVariant{{
		ID: "v1", Name: "成功", Status: 200, SavedAt: ts,
	}}
	if err := s.Save(ws); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Workspace.Collections[0].Requests[0].ResponseVariants[0].SavedAt; !got.Equal(ts) {
		t.Errorf("savedAt = %v, want %v", got, ts)
	}
}

func TestRedirectMetadataRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	ws := testWorkspace()
	ws.Collections[0].Requests[0].ResponseVariants = []workspace.ResponseVariant{{
		ID:        "v1",
		Name:      "成功",
		Status:    200,
		SavedAt:   time.Date(2026, 12, 14, 23, 45, 0, 0, time.UTC),
		FinalURL:  "http://example.test/final",
		Redirects: []string{"http://example.test/one", "http://example.test/final"},
	}}
	if err := s.Save(ws); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	variant := res.Workspace.Collections[0].Requests[0].ResponseVariants[0]
	if variant.FinalURL != "http://example.test/final" {
		t.Errorf("final URL = %q", variant.FinalURL)
	}
	if len(variant.Redirects) != 2 || variant.Redirects[1] != "http://example.test/final" {
		t.Errorf("redirects = %v", variant.Redirects)
	}
}

func TestLoadMigratesFlatFolderNames(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	raw := []byte(`{"schemaVersion":1,"collections":[{"id":"col_1","name":"示例项目","folders":[{"id":"folder_b","name":"beyond项目 / applet"},{"id":"folder_c","name":"beyond项目 / article"}],"requests":[],"environments":[]}],"environments":[]}`)
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	folders := res.Workspace.Collections[0].Folders
	if len(folders) != 1 || folders[0].Name != "beyond项目" || len(folders[0].Folders) != 2 {
		t.Fatalf("migrated folders = %+v", folders)
	}
}

func TestOldWorkspaceLoadsWithoutRedirectMetadata(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	raw := []byte(`{"schemaVersion":1,"collections":[{"id":"col_1","name":"示例项目","requests":[{"id":"req_1","name":"登录","kind":"http","url":"http://example.test/","body":{"mode":"none"},"auth":{"type":"none"},"responseVariants":[{"id":"v1","name":"成功","status":200,"savedAt":"2026-01-01T00:00:00Z"}]}]}],"environments":[]}`)
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	variant := res.Workspace.Collections[0].Requests[0].ResponseVariants[0]
	if variant.FinalURL != "" || len(variant.Redirects) != 0 {
		t.Fatalf("old variant gained redirect metadata: %+v", variant)
	}
}
