package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
)

func newTestWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	ws := workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID: "col-1", Kind: workspace.NodeCollection, Name: "默认集合",
			Children: []workspace.Node{{
				ID: "folder-1", Kind: workspace.NodeFolder, Name: "订单",
				Children: []workspace.Node{{
					ID: "req-1", Kind: workspace.NodeRequest,
					Request: &workspace.Request{
						ID: "req-1", Name: "创建订单", Kind: workspace.KindHTTP,
						Method: "POST", URL: "http://{{host}}/items?q={{q}}",
						Headers: []workspace.KV{{Enabled: true, Key: "X-Token", Value: "{{TOKEN}}"}},
						Auth: workspace.Auth{
							Type:  workspace.AuthBearer,
							Token: workspace.SensitiveValue{SecretRef: "auth/req-1/token"},
						},
					},
				}},
			}},
		}},
		Environments: []workspace.Environment{{
			ID: "env-1", Name: "dev",
			Variables: []workspace.Variable{
				{ID: "v-host", Name: "host", Value: "example.com"},
				{ID: "v-q", Name: "q", Value: "web"},
				{ID: "v-token", Name: "TOKEN", Secret: true, SecretRef: "env/env-1/v-token"},
			},
		}},
		ActiveEnvironment: "env-1",
	}
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Save(ws); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runCLI(args ...string) (int, map[string]any, string) {
	var out, errBuf bytes.Buffer
	code := Run(args, &out, &errBuf)
	line := out.String()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		return code, nil, line
	}
	return code, decoded, line
}

func TestCLIReadOnlyCommands(t *testing.T) {
	dir := newTestWorkspace(t)
	code, res, line := runCLI("list", "--data-dir", dir)
	if code != 0 || res["ok"] != true || strings.Contains(strings.TrimSuffix(line, "\n"), "\n") {
		t.Fatalf("list: code=%d res=%v line=%q", code, res, line)
	}
	items := res["data"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != "req-1" {
		t.Fatalf("list data = %v", res["data"])
	}

	code, res, line = runCLI("get", "req-1", "--data-dir", dir)
	if code != 0 || res["ok"] != true || strings.Contains(line, "auth/req-1/token") == false {
		t.Fatalf("get: code=%d res=%v", code, res)
	}
	data := res["data"].(map[string]any)
	auth := data["auth"].(map[string]any)
	token := auth["token"].(map[string]any)
	if token["secretRef"] != "auth/req-1/token" || token["value"] != nil {
		t.Errorf("token = %v", token)
	}

	code, res, _ = runCLI("schema", "req-1", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("schema: code=%d res=%v", code, res)
	}
	secrets := res["data"].(map[string]any)["secretsNeeded"].([]any)
	if len(secrets) != 2 || secrets[0] != "TOKEN" || secrets[1] != AuthTokenEnv {
		t.Errorf("secretsNeeded = %v", secrets)
	}
}

func TestCLIErrorsAreSingleLineJSON(t *testing.T) {
	cases := [][]string{
		{},
		{"unknown"},
		{"get"},
		{"list", "extra"},
		{"send", "req-1"},
		{"list", "--env-var", "NOEQUALS"},
	}
	for _, args := range cases {
		code, res, line := runCLI(args...)
		if code == 0 || res == nil || res["ok"] != false || res["error"] == nil {
			t.Errorf("args=%v code=%d line=%q", args, code, line)
		}
		if strings.Contains(strings.TrimSuffix(line, "\n"), "\n") {
			t.Errorf("args=%v output not single line: %q", args, line)
		}
	}
}
