package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
)

const (
	testTokenValue = "super-secret-env-value"
	testBearer     = "bearer-secret-value"
	testLiteral    = "literal-auth-secret"
)

func newTestWorkspace(t *testing.T, server *httptest.Server) string {
	t.Helper()
	dir := t.TempDir()
	host := strings.TrimPrefix(server.URL, "http://")
	ws := workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID: "col-1", Kind: workspace.NodeCollection, Name: "默认集合",
			Children: []workspace.Node{{
				ID: "folder-1", Kind: workspace.NodeFolder, Name: "订单",
				Children: []workspace.Node{
					{
						ID: "req-1", Kind: workspace.NodeRequest,
						Request: &workspace.Request{
							ID: "req-1", Name: "创建订单", Kind: workspace.KindHTTP,
							Method: "POST", URL: "http://{{host}}/items?q={{q}}",
							QueryParams: []workspace.KV{
								{Enabled: true, Key: "q", Value: "{{q}}"},
								{Enabled: false, Key: "skip", Value: "{{notDefined}}"},
							},
							Headers: []workspace.KV{
								{Enabled: true, Key: "X-Token", Value: "{{TOKEN}}"},
								{Enabled: true, Key: "X-Trace", Value: "{{trace}}"},
							},
							Auth: workspace.Auth{
								Type:  workspace.AuthBearer,
								Token: workspace.SensitiveValue{SecretRef: "auth/req-1/token"},
							},
							Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"name":"{{name}}"}`},
						},
					},
					{
						ID: "req-literal", Kind: workspace.NodeRequest,
						Request: &workspace.Request{
							ID: "req-literal", Name: "字面量凭据", Kind: workspace.KindHTTP,
							Method: "GET", URL: "http://{{host}}/items",
							Auth: workspace.Auth{
								Type:  workspace.AuthBearer,
								Token: workspace.SensitiveValue{Value: testLiteral},
							},
						},
					},
				},
			}},
		}},
		Environments: []workspace.Environment{{
			ID: "env-1", Name: "dev",
			Variables: []workspace.Variable{
				{ID: "v-host", Name: "host", Value: host},
				{ID: "v-q", Name: "q", Value: "web"},
				{ID: "v-trace", Name: "trace", Value: "abc"},
				{ID: "v-name", Name: "name", Value: "Ada"},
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

func TestCLISingleLineJSONAndCommands(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		ok := r.URL.Query().Get("q") == "web" &&
			r.Header.Get("X-Token") == testTokenValue &&
			r.Header.Get("X-Trace") == "abc" &&
			r.Header.Get("Authorization") == "Bearer "+testBearer &&
			string(body) == `{"name":"Ada"}`
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"accepted":true}`))
	}))
	defer server.Close()
	dir := newTestWorkspace(t, server)

	t.Run("list", func(t *testing.T) {
		code, res, line := runCLI("list", "--data-dir", dir)
		if code != 0 || res["ok"] != true || strings.Contains(strings.TrimSuffix(line, "\n"), "\n") {
			t.Fatalf("code=%d res=%v line=%q", code, res, line)
		}
		items, ok := res["data"].([]any)
		if !ok || len(items) != 2 {
			t.Fatalf("data = %v", res["data"])
		}
		first := items[0].(map[string]any)
		if first["id"] != "req-1" || first["collection"] != "默认集合" || first["folder"] != "订单" {
			t.Errorf("first = %v", first)
		}
	})

	t.Run("get redacts literals", func(t *testing.T) {
		code, res, line := runCLI("get", "req-literal", "--data-dir", dir)
		if code != 0 || res["ok"] != true {
			t.Fatalf("code=%d res=%v", code, res)
		}
		if strings.Contains(line, testLiteral) {
			t.Errorf("get leaked literal secret: %q", line)
		}
		data := res["data"].(map[string]any)
		auth := data["auth"].(map[string]any)
		token := auth["token"].(map[string]any)
		if token["redacted"] != true || token["value"] != nil {
			t.Errorf("token = %v", token)
		}
	})

	t.Run("schema", func(t *testing.T) {
		code, res, _ := runCLI("schema", "req-1", "--data-dir", dir)
		if code != 0 || res["ok"] != true {
			t.Fatalf("code=%d res=%v", code, res)
		}
		data := res["data"].(map[string]any)
		vars := data["variables"].([]any)
		wantVars := map[string]bool{"host": true, "q": true, "TOKEN": true, "trace": true, "name": true}
		if len(vars) != len(wantVars) {
			t.Errorf("variables = %v", vars)
		}
		for _, v := range vars {
			if !wantVars[v.(string)] {
				t.Errorf("unexpected variable %v", v)
			}
		}
		secrets := data["secretsNeeded"].([]any)
		if len(secrets) != 2 || secrets[0] != "TOKEN" || secrets[1] != AuthTokenEnv {
			t.Errorf("secretsNeeded = %v", secrets)
		}
	})

	t.Run("send with explicit env vars", func(t *testing.T) {
		code, res, line := runCLI("send", "req-1", "--data-dir", dir,
			"--env-var", "TOKEN="+testTokenValue,
			"--env-var="+AuthTokenEnv+"="+testBearer)
		if code != 0 || res["ok"] != true {
			t.Fatalf("code=%d res=%v line=%q", code, res, line)
		}
		data := res["data"].(map[string]any)
		if data["status"] != float64(200) || data["body"] != `{"accepted":true}` {
			t.Errorf("data = %v", data)
		}
		if strings.Contains(line, testTokenValue) || strings.Contains(line, testBearer) {
			t.Errorf("send leaked secret: %q", line)
		}
		if strings.Contains(strings.TrimSuffix(line, "\n"), "\n") {
			t.Errorf("output not single line: %q", line)
		}
	})

	t.Run("missing secret variable", func(t *testing.T) {
		code, res, line := runCLI("send", "req-1", "--data-dir", dir)
		if code == 0 || res["ok"] != false {
			t.Fatalf("code=%d res=%v", code, res)
		}
		if !strings.Contains(res["error"].(string), "TOKEN") {
			t.Errorf("error = %v", res["error"])
		}
		if strings.Contains(line, testTokenValue) {
			t.Errorf("error leaked secret: %q", line)
		}
	})

	t.Run("missing auth secret env var", func(t *testing.T) {
		code, res, _ := runCLI("send", "req-1", "--data-dir", dir, "--env-var", "TOKEN="+testTokenValue)
		if code == 0 || res["ok"] != false {
			t.Fatalf("code=%d res=%v", code, res)
		}
		if !strings.Contains(res["error"].(string), AuthTokenEnv) {
			t.Errorf("error = %v", res["error"])
		}
	})
}

func TestCLIOutputKeepsReadableUTF8(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"消息":"中文响应"}`))
	}))
	defer server.Close()
	dir := newTestWorkspace(t, server)

	code, res, line := runCLI("list", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("code=%d res=%v", code, res)
	}
	if !strings.Contains(line, `"默认集合"`) || !strings.Contains(line, `"创建订单"`) {
		t.Errorf("list output does not print Chinese as UTF-8: %q", line)
	}
	items := res["data"].([]any)
	first := items[0].(map[string]any)
	if first["collection"] != "默认集合" || first["name"] != "创建订单" {
		t.Errorf("list names = %v", first)
	}

	code, res, line = runCLI("send", "req-1", "--data-dir", dir,
		"--env-var", "TOKEN="+testTokenValue,
		"--env-var", "WIREREQ_AUTH_TOKEN="+testBearer)
	if code != 0 || res["ok"] != true {
		t.Fatalf("code=%d res=%v", code, res)
	}
	if !strings.Contains(line, "消息") || !strings.Contains(line, "中文响应") {
		t.Errorf("send output does not print Chinese as UTF-8: %q", line)
	}
	data := res["data"].(map[string]any)
	if data["body"] != `{"消息":"中文响应"}` {
		t.Errorf("send body = %v", data["body"])
	}
}

func TestCLIHelpIncludesEmbeddedGuideAndAgentRule(t *testing.T) {
	guide := "# Agent guide\nDefault path: " + DefaultExePath + "\n"
	var out bytes.Buffer
	code := RunWithGuide([]string{"help"}, &out, &bytes.Buffer{}, guide)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
	if strings.Contains(strings.TrimSuffix(out.String(), "\n"), "\n") {
		t.Fatalf("help output not single line: %q", out.String())
	}
	var res struct {
		OK      bool   `json:"ok"`
		Command string `json:"command"`
		Data    struct {
			Executable string   `json:"executable"`
			Commands   []string `json:"commands"`
			AgentRule  string   `json:"agentRule"`
			PowerShell string   `json:"powershell"`
			Guide      string   `json:"guide"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Command != "help" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.Data.Executable == "" || !strings.Contains(res.Data.AgentRule, res.Data.Executable) {
		t.Errorf("executable=%q agentRule=%q", res.Data.Executable, res.Data.AgentRule)
	}
	if !strings.Contains(res.Data.AgentRule, PowerShellUTF8Setup) || !strings.Contains(res.Data.PowerShell, PowerShellUTF8Setup) {
		t.Errorf("PowerShell UTF-8 setup missing from help: rule=%q powershell=%q", res.Data.AgentRule, res.Data.PowerShell)
	}
	if !strings.Contains(res.Data.Guide, res.Data.Executable) || strings.Contains(res.Data.Guide, DefaultExePath) {
		t.Errorf("guide not adapted to local path: %q", res.Data.Guide)
	}
	if len(res.Data.Commands) != 5 {
		t.Errorf("commands=%v", res.Data.Commands)
	}
}

func TestCLIGraphQL(t *testing.T) {
	var gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		_, _ = w.Write([]byte(`{"data":{"hello":"Ada"}}`))
	}))
	defer server.Close()

	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ws := workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID: "col-1", Kind: workspace.NodeCollection, Name: "默认集合",
			Children: []workspace.Node{{
				ID: "gql-1", Kind: workspace.NodeRequest, Name: "Say Hello",
				Request: &workspace.Request{
					ID: "gql-1", Name: "Say Hello", Kind: workspace.KindHTTP,
					Method: "POST", URL: "http://{{host}}/graphql",
					Headers: []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
					Body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
						Query:     "query Q($name: String) { hello(name: $name) }",
						Variables: `{"name": "{{name}}"}`,
						Operation: "Q",
					}},
				},
			}},
		}},
		Environments: []workspace.Environment{{
			ID: "env-1", Name: "dev",
			Variables: []workspace.Variable{
				{Name: "host", Value: strings.TrimPrefix(server.URL, "http://")},
				{Name: "name", Value: "Ada"},
			},
		}},
		ActiveEnvironment: "env-1",
	}
	if err := st.Save(ws); err != nil {
		t.Fatal(err)
	}

	code, res, _ := runCLI("schema", "gql-1", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("schema code=%d res=%v", code, res)
	}
	vars := res["data"].(map[string]any)["variables"].([]any)
	if !strings.Contains(fmt.Sprint(vars), "name") {
		t.Errorf("schema variables = %v", vars)
	}

	code, res, _ = runCLI("send", "gql-1", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("send code=%d res=%v", code, res)
	}
	wantBody := `{"operationName":"Q","query":"query Q($name: String) { hello(name: $name) }","variables":{"name":"Ada"}}`
	if gotBody != wantBody {
		t.Errorf("sent body = %s, want %s", gotBody, wantBody)
	}
	if got := res["data"].(map[string]any)["body"]; got != `{"data":{"hello":"Ada"}}` {
		t.Errorf("response body = %v", got)
	}
}

func TestCLIErrorsAreSingleLineJSON(t *testing.T) {
	cases := [][]string{
		{},
		{"unknown"},
		{"get"},
		{"list", "extra"},
		{"send", "missing-id", "--data-dir", t.TempDir()},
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
