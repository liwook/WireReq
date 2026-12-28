package store

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
)

func testRequest() workspace.Request {
	return workspace.Request{
		ID:   "req_1",
		Name: "登录",
		Kind: workspace.KindHTTP,
		Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"username":"demo"}`},
		Auth: workspace.Auth{Type: workspace.AuthBearer, Token: workspace.SensitiveValue{SecretRef: "auth/req_1/token"}},
	}
}

func testWorkspace() workspace.Workspace {
	request := testRequest()
	return workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID: workspace.NewID("col"), Kind: workspace.NodeCollection, Name: "示例项目",
			Children: []workspace.Node{{
				ID: request.ID, Kind: workspace.NodeRequest, Name: request.Name, Request: &request,
			}},
		}},
		Environments:      []workspace.Environment{{ID: "env_dev", Name: "dev"}},
		ActiveEnvironment: "env_dev",
	}
}

func firstRequestInNodes(nodes []workspace.Node) *workspace.Request {
	for i := range nodes {
		if nodes[i].Request != nil {
			return nodes[i].Request
		}
		if found := firstRequestInNodes(nodes[i].Children); found != nil {
			return found
		}
	}
	return nil
}

func firstRequest(ws workspace.Workspace) *workspace.Request {
	for _, root := range ws.Nodes {
		if found := firstRequestInNodes(root.Children); found != nil {
			return found
		}
	}
	return nil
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
	if len(res.Workspace.Nodes) != 1 || res.Workspace.Nodes[0].Kind != workspace.NodeCollection {
		t.Fatalf("loaded workspace = %+v", res.Workspace)
	}
	req := firstRequest(res.Workspace)
	if req == nil || req.ID != "req_1" {
		t.Fatalf("request missing from loaded workspace: %+v", res.Workspace)
	}
	if got := req.Auth.Token.SecretRef; got != "auth/req_1/token" {
		t.Errorf("secret ref = %q", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, workspaceFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"nodes"`) {
		t.Errorf("workspace.json does not use nodes: %s", raw)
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
	second.Nodes = nil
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
	if len(res.Workspace.Nodes) != 1 {
		t.Errorf("recovered workspace lost the first version: %+v", res.Workspace)
	}
}

func TestNullPrimaryUsesBackup(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	if err := s.Save(testWorkspace()); err != nil {
		t.Fatal(err)
	}
	second := testWorkspace()
	second.Nodes = nil
	if err := s.Save(second); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), []byte("null"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Found || !res.Recovered || len(res.Workspace.Nodes) != 1 {
		t.Fatalf("null primary did not recover backup: %+v", res)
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
	raw := []byte(`{"schemaVersion":999,"nodes":[],"environments":[]}`)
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
	firstRequest(ws).ResponseVariants = []workspace.ResponseVariant{{
		ID: "v1", Name: "成功", Status: 200, SavedAt: ts,
	}}
	if err := s.Save(ws); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := firstRequest(res.Workspace).ResponseVariants[0].SavedAt; !got.Equal(ts) {
		t.Errorf("savedAt = %v, want %v", got, ts)
	}
}

func TestRedirectMetadataRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	ws := testWorkspace()
	firstRequest(ws).ResponseVariants = []workspace.ResponseVariant{{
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
	variant := firstRequest(res.Workspace).ResponseVariants[0]
	if variant.FinalURL != "http://example.test/final" {
		t.Errorf("final URL = %q", variant.FinalURL)
	}
	if len(variant.Redirects) != 2 || variant.Redirects[1] != "http://example.test/final" {
		t.Errorf("redirects = %v", variant.Redirects)
	}
}

func TestLoadMigratesV1FlatFolderNames(t *testing.T) {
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
	children := res.Workspace.Nodes[0].Children
	if len(children) != 1 || children[0].Kind != workspace.NodeFolder || children[0].Name != "beyond项目" || len(children[0].Children) != 2 {
		t.Fatalf("migrated nodes = %+v", children)
	}
	if children[0].Children[0].ID != "folder_b" || children[0].Children[1].ID != "folder_c" {
		t.Errorf("child folder IDs = %+v", children[0].Children)
	}
}

func TestOldV1WorkspaceLoadsWithoutRedirectMetadata(t *testing.T) {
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
	variant := firstRequest(res.Workspace).ResponseVariants[0]
	if variant.FinalURL != "" || len(variant.Redirects) != 0 {
		t.Fatalf("old variant gained redirect metadata: %+v", variant)
	}
}

func TestV2WorkspaceLoadsDirectly(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	raw := []byte(`{"schemaVersion":2,"nodes":[{"id":"col_1","kind":"collection","name":"C","children":[{"id":"req_1","kind":"request","name":"R","request":{"id":"req_1","name":"R","kind":"http","url":"https://example.com","body":{"mode":"none"},"auth":{"type":"none"}}}]}],"environments":[]}`)
	if err := os.WriteFile(filepath.Join(dir, workspaceFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Workspace.Nodes) != 1 || firstRequest(res.Workspace).ID != "req_1" {
		t.Fatalf("v2 workspace = %+v", res.Workspace)
	}
	if res.Workspace.SchemaVersion != workspace.SchemaVersion {
		t.Errorf("schema version = %d, want %d", res.Workspace.SchemaVersion, workspace.SchemaVersion)
	}
}

func TestV3WorkspaceWithGRPCLoadsAndSaves(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	ws := testWorkspace()
	ws.Nodes[0].Children = append(ws.Nodes[0].Children, workspace.Node{
		ID: "grpc_1", Kind: workspace.NodeRequest, Name: "SayHello",
		Request: &workspace.Request{
			ID: "grpc_1", Name: "SayHello", Kind: workspace.KindGRPC,
			GRPC: &workspace.GRPCRequest{
				Address: "localhost:50051", ProtoSource: workspace.ProtoReflection,
				Service: "helloworld.Greeter", Method: "SayHello",
				MessageJSON: `{"name":"Ada"}`,
				Metadata:    []workspace.KV{{Enabled: true, Key: "x-token", Value: "{{TOKEN}}"}},
			},
		},
	})
	ws.Session = workspace.Session{Mode: "grpc", GRPCTabs: []workspace.SessionTab{{RequestID: "grpc_1"}}, GRPCSelected: 0}
	if err := s.Save(ws); err != nil {
		t.Fatal(err)
	}
	res, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if res.Workspace.SchemaVersion != 3 || len(res.Workspace.Nodes[0].Children) != 2 {
		t.Fatalf("loaded v3 workspace = %+v", res.Workspace)
	}
	grpcReq := res.Workspace.Nodes[0].Children[1].Request
	if grpcReq.Kind != workspace.KindGRPC || grpcReq.GRPC == nil || grpcReq.GRPC.MessageJSON != `{"name":"Ada"}` ||
		len(grpcReq.GRPC.Metadata) != 1 || res.Workspace.Session.Mode != "grpc" || len(res.Workspace.Session.GRPCTabs) != 1 {
		t.Fatalf("gRPC fields did not survive save/load: %+v / %+v", grpcReq, res.Workspace.Session)
	}
}
