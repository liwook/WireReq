package workspace

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWorkspaceJSONRoundTrip(t *testing.T) {
	savedAt := time.Date(2026, 12, 14, 23, 30, 0, 0, time.UTC)
	request := Request{
		ID:          "req_1",
		Name:        "登录",
		Kind:        KindHTTP,
		Method:      "POST",
		URL:         "https://api.example.com/v1/login",
		PathParams:  []KV{{Enabled: true, Key: "id", Value: "42"}},
		QueryParams: []KV{{Enabled: true, Key: "source", Value: "web"}},
		Headers:     []KV{{Enabled: true, Key: "Accept", Value: "application/json"}},
		Body:        Body{Mode: BodyJSON, Text: `{"username":"demo"}`},
		Auth: Auth{
			Type:        AuthBearer,
			Token:       SensitiveValue{SecretRef: "auth/req_1/token"},
			Username:    "demo",
			Password:    SensitiveValue{Value: "{{password}}"},
			APIKeyName:  "X-API-Key",
			APIKeyValue: SensitiveValue{Value: "demo-key"},
			APIKeyIn:    APIKeyHeader,
		},
		ResponseVariants: []ResponseVariant{{
			ID: "variant_1", Name: "成功", Status: 200, DurationMS: 42,
			Size: 12, Truncated: true, ContentType: "application/json", Body: `{"ok":true}`, SavedAt: savedAt,
		}},
	}
	in := Workspace{
		SchemaVersion: SchemaVersion,
		Nodes: []Node{{
			ID: "col_1", Kind: NodeCollection, Name: "示例项目",
			Children: []Node{{
				ID: "folder_1", Kind: NodeFolder, Name: "用户模块",
				Children: []Node{{ID: request.ID, Kind: NodeRequest, Name: request.Name, Request: &request}},
			}},
		}},
		Environments: []Environment{{
			ID: "env_dev", Name: "dev",
			Variables: []Variable{{ID: "var_token", Name: "token", Secret: true, SecretRef: "env/env_dev/var_token"}},
		}},
		ActiveEnvironment: "env_dev",
		History: []HistoryEntry{{
			ID: "history_1", RequestID: "req_1", Name: "登录", Method: "POST",
			URL: "https://api.example.com/v1/login", Status: 200, DurationMS: 42, At: savedAt,
		}},
	}

	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Workspace
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := len(out.Nodes), 1; got != want {
		t.Fatalf("nodes = %d, want %d", got, want)
	}
	req := out.Nodes[0].Children[0].Children[0].Request
	if req == nil || req.ID != "req_1" || req.Auth.Type != AuthBearer || req.Auth.Token.SecretRef != "auth/req_1/token" {
		t.Fatalf("request did not round-trip: %+v", req)
	}
	if req.ResponseVariants[0].SavedAt != savedAt || !req.ResponseVariants[0].Truncated {
		t.Errorf("response variant did not round-trip: %+v", req.ResponseVariants[0])
	}
	if !strings.Contains(string(raw), `"secretRef":"auth/req_1/token"`) {
		t.Errorf("secret reference missing from JSON: %s", raw)
	}
	if got := len(out.History); got != 1 {
		t.Fatalf("history = %d, want 1", got)
	}
	if out.History[0].RequestID != "req_1" || out.History[0].Status != 200 || !out.History[0].At.Equal(savedAt) {
		t.Errorf("history did not round-trip: %+v", out.History[0])
	}
}

func TestDecodeV1RestoresNestedFolders(t *testing.T) {
	raw := []byte(`{
		"schemaVersion":1,
		"collections":[{"id":"col_1","name":"示例","folders":[
			{"id":"folder_b","name":"beyond项目 / applet","requests":[{"id":"req_1","name":"A","kind":"http","url":"https://a"}]},
			{"id":"folder_c","name":"beyond项目 / article","requests":[{"id":"req_2","name":"B","kind":"http","url":"https://b"},{"id":"req_3","name":"C","kind":"http","url":"https://c"}]},
			{"id":"folder_plain","name":"普通","requests":[{"id":"req_4","name":"D","kind":"http","url":"https://d"}]},
			{"id":"folder_deep","name":"X / Y / Z","folders":[{"id":"folder_nested","name":"N / M"}]}
		]}],
		"environments":[]
	}`)

	ws, err := DecodeV1(raw)
	if err != nil {
		t.Fatal(err)
	}
	if ws.SchemaVersion != SchemaVersion || len(ws.Nodes) != 1 {
		t.Fatalf("workspace = %+v", ws)
	}
	root := ws.Nodes[0]
	if root.Kind != NodeCollection || root.ID != "col_1" || root.Name != "示例" {
		t.Fatalf("root = %+v", root)
	}
	var find func([]Node, string) *Node
	find = func(nodes []Node, name string) *Node {
		for i := range nodes {
			if nodes[i].Name == name {
				return &nodes[i]
			}
			if found := find(nodes[i].Children, name); found != nil {
				return found
			}
		}
		return nil
	}
	beyond := find(root.Children, "beyond项目")
	if beyond == nil || beyond.Kind != NodeFolder || len(beyond.Children) != 2 {
		t.Fatalf("beyond项目 = %+v", beyond)
	}
	if beyond.Children[0].ID != "folder_b" || len(beyond.Children[0].Children) != 1 {
		t.Errorf("applet = %+v", beyond.Children[0])
	}
	if beyond.Children[1].ID != "folder_c" || len(beyond.Children[1].Children) != 2 {
		t.Errorf("article = %+v", beyond.Children[1])
	}
	if plain := find(root.Children, "普通"); plain == nil || plain.ID != "folder_plain" {
		t.Errorf("plain folder = %+v", plain)
	}
	z := find(root.Children, "Z")
	if z == nil || len(z.Children) != 1 || z.Children[0].Name != "N" {
		t.Fatalf("deep folder = %+v", z)
	}
	if m := find(root.Children, "M"); m == nil || m.Kind != NodeFolder {
		t.Errorf("nested folder = %+v", m)
	}
}

func TestDecodeV1MergesDuplicateNestedFolders(t *testing.T) {
	raw := []byte(`{"schemaVersion":1,"collections":[{"id":"col_1","name":"C","folders":[
		{"id":"ab_1","name":"A / B","folders":[{"id":"cd_1","name":"C / D","requests":[{"id":"req_1","name":"R1","kind":"http","url":"https://one"}]}]},
		{"id":"ab_2","name":"A / B","folders":[{"id":"cd_2","name":"C / D","requests":[{"id":"req_2","name":"R2","kind":"http","url":"https://two"}]}]}
	]}],"environments":[]}`)
	ws, err := DecodeV1(raw)
	if err != nil {
		t.Fatal(err)
	}
	a := ws.Nodes[0].Children[0]
	if a.Name != "A" || len(a.Children) != 1 || a.Children[0].Name != "B" {
		t.Fatalf("merged A/B = %+v", a)
	}
	b := a.Children[0]
	if len(b.Children) != 1 || b.Children[0].Name != "C" {
		t.Fatalf("merged B children = %+v", b.Children)
	}
	c := b.Children[0]
	if len(c.Children) != 1 || c.Children[0].Name != "D" {
		t.Fatalf("merged C children = %+v", c.Children)
	}
	d := c.Children[0]
	if len(d.Children) != 2 || d.Children[0].Request.ID != "req_1" || d.Children[1].Request.ID != "req_2" {
		t.Fatalf("merged D requests = %+v", d.Children)
	}
}

func TestDecodeV1IsIdempotentAcrossReencode(t *testing.T) {
	raw := []byte(`{"schemaVersion":1,"collections":[{"id":"col_1","name":"C","requests":[{"id":"req_1","name":"R","kind":"http","url":"https://example.com"}]}],"environments":[]}`)
	first, err := DecodeV1(raw)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	var second Workspace
	if err := json.Unmarshal(encoded, &second); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Nodes, second.Nodes) {
		t.Fatal("node tree did not survive re-encoding")
	}
	if strings.Contains(string(encoded), `"collections"`) {
		t.Error("v2 JSON still contains collections")
	}
}

func TestDecodeV2MigratesSchemaVersionAndKeepsNodes(t *testing.T) {
	raw := []byte(`{"schemaVersion":2,"nodes":[{"id":"col_1","kind":"collection","name":"C","children":[{"id":"req_1","kind":"request","name":"R","request":{"id":"req_1","name":"R","kind":"grpc","url":"","grpc":{"address":"localhost:50051","service":"helloworld.Greeter","method":"SayHello","messageJson":"{\"name\":\"Ada\"}"}}}]}],"session":{"mode":"http","httpTabs":[{"requestId":"req_1"}]},"environments":[]}`)
	ws, err := DecodeV2(raw)
	if err != nil {
		t.Fatal(err)
	}
	if ws.SchemaVersion != 3 {
		t.Errorf("schemaVersion = %d, want 3", ws.SchemaVersion)
	}
	if len(ws.Nodes) != 1 || len(ws.Nodes[0].Children) != 1 {
		t.Fatalf("nodes = %+v", ws.Nodes)
	}
	got := ws.Nodes[0].Children[0].Request
	if got.Kind != KindGRPC || got.GRPC == nil || got.GRPC.Address != "localhost:50051" ||
		got.GRPC.Service != "helloworld.Greeter" || got.GRPC.Method != "SayHello" ||
		got.GRPC.MessageJSON != `{"name":"Ada"}` {
		t.Fatalf("gRPC request = %+v", got)
	}
	if len(ws.Session.HTTPTabs) != 1 || ws.Session.HTTPTabs[0].RequestID != "req_1" {
		t.Errorf("session = %+v", ws.Session)
	}
}

func TestNewID(t *testing.T) {
	a, b := NewID("req"), NewID("req")
	if a == b {
		t.Fatalf("duplicate IDs: %q", a)
	}
	if !strings.HasPrefix(a, "req_") || len(a) != len("req_")+18 {
		t.Fatalf("ID = %q, want prefix req_ and 18 hex characters", a)
	}
}
