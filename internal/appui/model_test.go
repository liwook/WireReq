package appui

import (
	"reflect"
	"slices"
	"testing"

	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestKVListRoundTrip(t *testing.T) {
	list := newKVList("test", []workspace.KV{
		{Enabled: true, Key: "one", Value: "1"},
		{Enabled: false, Key: "two", Value: "2"},
	})
	if got := len(list.rows.Peek()); got != 2 {
		t.Fatalf("initial rows = %d, want 2", got)
	}
	list.add()
	rows := list.rows.Peek()
	if len(rows) != 3 {
		t.Fatalf("rows after add = %d, want 3", len(rows))
	}
	if rows[2].id == rows[0].id || rows[2].id == rows[1].id {
		t.Errorf("added row id %q is not unique", rows[2].id)
	}
	list.remove(rows[1].id)

	got := list.toWorkspace()
	want := []workspace.KV{
		{Enabled: true, Key: "one", Value: "1"},
		{Enabled: true, Key: "", Value: ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toWorkspace = %+v, want %+v", got, want)
	}
}

func TestRequestSectionCount(t *testing.T) {
	req := requestFromModel(workspace.Request{ID: "count"})
	req.params = newKVList("count-query", []workspace.KV{
		{Enabled: true, Key: "a", Value: "1"},
		{Enabled: false, Key: "b", Value: "2"},
	})
	req.pathParams = newKVList("count-path", []workspace.KV{
		{Enabled: true, Key: "id", Value: "3"},
	})
	req.headers = newKVList("count-header", []workspace.KV{
		{Enabled: true, Key: "X-A", Value: "1"},
		{Enabled: false, Key: "X-B", Value: "2"},
	})
	if got := requestSectionCount(req, 0); got != 2 {
		t.Errorf("Params count = %d, want 2", got)
	}
	if got := requestSectionCount(req, 1); got != 1 {
		t.Errorf("Headers count = %d, want 1", got)
	}
	if got := requestSectionCount(req, 2); got != 0 {
		t.Errorf("Body count = %d, want 0", got)
	}
	if got := requestSectionCount(req, 3); got != 0 {
		t.Errorf("Auth count = %d, want 0", got)
	}
	req.bodyMode.Set(bodyJSON)
	req.authType.Set(authBearer)
	if got := requestSectionCount(req, 2); got != 1 {
		t.Errorf("Body count with a mode = %d, want 1", got)
	}
	if got := requestSectionCount(req, 3); got != 1 {
		t.Errorf("Auth count with a type = %d, want 1", got)
	}
}

func TestRequestModelRoundTrip(t *testing.T) {
	var source workspace.Request
	fixture := testWorkspaceData()
	var walk func([]workspace.Folder)
	walk = func(folders []workspace.Folder) {
		for _, folder := range folders {
			for _, req := range folder.Requests {
				if req.ID == testLoginID {
					source = req
				}
			}
			walk(folder.Folders)
		}
	}
	walk(fixture.Collections[0].Folders)
	if source.ID == "" {
		t.Fatal("login fixture request not found")
	}
	source.PathParams = []workspace.KV{{Enabled: true, Key: "id", Value: "42"}}

	req := requestFromModel(source)
	if req.name.Peek() != "登录" || req.method.Peek() != "POST" || req.url.Peek() != source.URL {
		t.Errorf("runtime request = %s %s %s", req.name.Peek(), req.method.Peek(), req.url.Peek())
	}
	if len(req.variants.Peek()) != 2 || req.selected.Peek() == nil || req.selected.Peek().status != 200 {
		t.Errorf("runtime variants were not loaded")
	}
	if got := req.body.Buffer.String(); got != source.Body.Text {
		t.Errorf("body = %q, want %q", got, source.Body.Text)
	}

	req.method.Set("PUT")
	req.url.Set("https://api.example.com/v2/login")
	req.body.Buffer.Reset("{\n  \"changed\": true\n}")
	got := req.toWorkspace()
	if got.Method != "PUT" || got.URL != "https://api.example.com/v2/login" {
		t.Errorf("changed request = %s %s", got.Method, got.URL)
	}
	if got.Body.Text != "{\n  \"changed\": true\n}" || got.Body.Mode != workspace.BodyJSON {
		t.Errorf("changed body = %+v", got.Body)
	}
	if !reflect.DeepEqual(got.QueryParams, source.QueryParams) {
		t.Errorf("query params = %+v, want %+v", got.QueryParams, source.QueryParams)
	}
	if !reflect.DeepEqual(got.PathParams, source.PathParams) {
		t.Errorf("path params = %+v, want %+v", got.PathParams, source.PathParams)
	}
	if len(got.ResponseVariants) != 2 || got.ResponseVariants[1].Status != 401 {
		t.Errorf("variants = %+v", got.ResponseVariants)
	}
}

func TestBodyModelRoundTrip(t *testing.T) {
	source := workspace.Body{
		Mode: workspace.BodyMultipart,
		Text: "kept text body",
		Form: []workspace.KV{
			{Enabled: true, Key: "name", Value: "Ada"},
			{Enabled: false, Key: "off", Value: "1"},
		},
		Multipart: []workspace.MultipartPart{
			{Enabled: true, Name: "comment", Kind: "text", Value: "hello"},
			{Enabled: false, Name: "upload", Kind: "file", FilePath: "/tmp/upload.txt", ContentType: "text/plain"},
		},
		FilePath: "/tmp/body.bin",
	}
	req := requestFromModel(workspace.Request{
		ID:     "req-body",
		Kind:   workspace.KindHTTP,
		Name:   "Body",
		Method: "POST",
		URL:    "https://example.com/",
		Body:   source,
	})
	if req.bodyMode.Peek() != bodyMultipart {
		t.Fatalf("runtime body mode = %q", req.bodyMode.Peek())
	}
	if got := len(req.form.rows.Peek()); got != 2 {
		t.Errorf("form rows = %d, want 2", got)
	}
	if got := len(req.multipart.parts.Peek()); got != 2 {
		t.Errorf("multipart parts = %d, want 2", got)
	}
	if got := req.binaryPath.Peek(); got != source.FilePath {
		t.Errorf("binary path = %q", got)
	}
	out := req.toWorkspace()
	if !reflect.DeepEqual(out.Body, source) {
		t.Errorf("body = %+v, want %+v", out.Body, source)
	}
}

func TestAuthModelMapping(t *testing.T) {
	source := workspace.Request{
		ID:     "req-auth",
		Kind:   workspace.KindHTTP,
		Name:   "Auth",
		Method: "GET",
		URL:    "https://example.com/",
		Auth: workspace.Auth{
			Type:  workspace.AuthBearer,
			Token: workspace.SensitiveValue{Value: "{{token}}"},
		},
	}
	req := requestFromModel(source)
	if req.authType.Peek() != authBearer || req.authToken.Peek() != "{{token}}" {
		t.Fatalf("runtime auth = %q %q", req.authType.Peek(), req.authToken.Peek())
	}
	out := req.toWorkspace()
	if out.Auth.Type != workspace.AuthBearer || out.Auth.Token.Value != "{{token}}" || out.Auth.Token.SecretRef != "" {
		t.Fatalf("template auth = %+v", out.Auth)
	}

	req.authToken.Set("literal-secret")
	out = req.toWorkspace()
	if out.Auth.Token.Value != "" || out.Auth.Token.SecretRef != secrets.AuthKey("req-auth", secrets.AuthTokenField) {
		t.Fatalf("literal auth = %+v", out.Auth)
	}
}

func TestBasicAuthModelMapping(t *testing.T) {
	source := workspace.Request{
		ID:     "req-basic",
		Kind:   workspace.KindHTTP,
		Name:   "Basic auth",
		Method: "GET",
		URL:    "https://example.com/",
		Auth: workspace.Auth{
			Type:     workspace.AuthBasic,
			Username: "Ada",
			Password: workspace.SensitiveValue{Value: "{{password}}"},
		},
	}
	req := requestFromModel(source)
	if req.authType.Peek() != authBasic || req.authUsername.Peek() != "Ada" || req.authPassword.Peek() != "{{password}}" {
		t.Fatalf("runtime auth = %q, %q, %q", req.authType.Peek(), req.authUsername.Peek(), req.authPassword.Peek())
	}
	out := req.toWorkspace().Auth
	if out.Type != workspace.AuthBasic || out.Username != "Ada" || out.Password.Value != "{{password}}" || out.Password.SecretRef != "" {
		t.Fatalf("template auth = %+v", out)
	}

	req.authPassword.Set("literal-password")
	out = req.toWorkspace().Auth
	if out.Password.Value != "" || out.Password.SecretRef != secrets.AuthKey("req-basic", secrets.AuthPasswordField) {
		t.Fatalf("literal auth = %+v", out)
	}
}

func TestAPIKeyAuthModelMapping(t *testing.T) {
	source := workspace.Request{
		ID:     "req-apikey",
		Kind:   workspace.KindHTTP,
		Name:   "API key",
		Method: "GET",
		URL:    "https://example.com/",
		Auth: workspace.Auth{
			Type:        workspace.AuthAPIKey,
			APIKeyName:  "X-API-Key",
			APIKeyValue: workspace.SensitiveValue{Value: "literal-key"},
			APIKeyIn:    workspace.APIKeyQuery,
		},
	}
	req := requestFromModel(source)
	if req.authType.Peek() != authAPIKey || req.authAPIKeyName.Peek() != "X-API-Key" || req.authAPIKeyValue.Peek() != "literal-key" || req.authAPIKeyIn.Peek() != apiKeyQuery {
		t.Fatalf("runtime auth = %q, %q, %q, %q", req.authType.Peek(), req.authAPIKeyName.Peek(), req.authAPIKeyValue.Peek(), req.authAPIKeyIn.Peek())
	}
	out := req.toWorkspace().Auth
	if out.Type != workspace.AuthAPIKey || out.APIKeyName != "X-API-Key" || out.APIKeyIn != workspace.APIKeyQuery {
		t.Fatalf("API key auth = %+v", out)
	}
	if out.APIKeyValue.Value != "" || out.APIKeyValue.SecretRef != secrets.AuthKey("req-apikey", secrets.AuthAPIKeyField) {
		t.Fatalf("API key value = %+v", out.APIKeyValue)
	}
}

func TestResolvedAuth(t *testing.T) {
	req := requestFromModel(workspace.Request{ID: "req-auth", Kind: workspace.KindHTTP, Method: "GET", URL: "https://example.com/"})
	auth, err := req.resolvedAuth()
	if err != nil || auth.Type != workspace.AuthNone {
		t.Fatalf("none auth = %+v, %v", auth, err)
	}

	req.authType.Set(authBearer)
	req.authToken.Set("token-1")
	auth, err = req.resolvedAuth()
	if err != nil || auth.Type != workspace.AuthBearer || auth.Token.Value != "token-1" || auth.Token.SecretRef != "" {
		t.Fatalf("bearer auth = %+v, %v", auth, err)
	}

	req.authType.Set(authBasic)
	req.authUsername.Set("Ada")
	req.authPassword.Set("secret")
	auth, err = req.resolvedAuth()
	if err != nil || auth.Type != workspace.AuthBasic || auth.Username != "Ada" || auth.Password.Value != "secret" || auth.Password.SecretRef != "" {
		t.Fatalf("basic auth = %+v, %v", auth, err)
	}

	req.authType.Set(authAPIKey)
	req.authAPIKeyName.Set("X-API-Key")
	req.authAPIKeyValue.Set("key-1")
	req.authAPIKeyIn.Set(apiKeyQuery)
	auth, err = req.resolvedAuth()
	if err != nil || auth.Type != workspace.AuthAPIKey || auth.APIKeyName != "X-API-Key" || auth.APIKeyValue.Value != "key-1" || auth.APIKeyIn != workspace.APIKeyQuery {
		t.Fatalf("API key auth = %+v, %v", auth, err)
	}

	req.authAPIKeyValue.Set("")
	if _, err := req.resolvedAuth(); err == nil {
		t.Fatal("API key without a value resolved")
	}
	req.authType.Set(authBasic)
	req.authUsername.Set("")
	if _, err := req.resolvedAuth(); err == nil {
		t.Fatal("basic auth without a username resolved")
	}
	req.authType.Set(authBearer)
	req.authToken.Set("")
	if _, err := req.resolvedAuth(); err == nil {
		t.Fatal("bearer auth without a token resolved")
	}
}

func TestNewEmptyRequest(t *testing.T) {
	http := newEmptyRequest(modeHTTP)
	if http.kind != modeHTTP || http.name.Peek() != "未命名请求" || http.method.Peek() != "GET" {
		t.Errorf("http defaults = %+v", http)
	}
	if len(http.variants.Peek()) != 0 || http.selected.Peek() != nil {
		t.Error("new HTTP request should not have saved response variants")
	}
	if http.live.Peek() != nil || http.sending.Peek() || http.sendErr.Peek() != "" || http.showLive.Peek() {
		t.Error("new HTTP request should start without a live response or send state")
	}
	if http.authAPIKeyIn.Peek() != apiKeyHeader {
		t.Errorf("default API key location = %q, want header", http.authAPIKeyIn.Peek())
	}
	ws := newEmptyRequest(modeWS)
	if ws.kind != modeWS || ws.name.Peek() != "未命名 WebSocket" || ws.method.Peek() != "WS" {
		t.Errorf("ws defaults = %+v", ws)
	}
}

func requestIDs(nodes []*treeNode) []string {
	var ids []string
	var walk func([]*treeNode)
	walk = func(list []*treeNode) {
		for _, node := range list {
			if node.request != nil {
				ids = append(ids, node.request.id)
				continue
			}
			walk(node.children)
		}
	}
	walk(nodes)
	return ids
}

func TestFilterTree(t *testing.T) {
	collections, _, _ := buildRuntimeWorkspace(testWorkspaceData().Collections)
	all := requestIDs(filterTree(collections, ""))
	if len(all) != 5 {
		t.Fatalf("unfiltered tree has %d requests, want 5", len(all))
	}
	orders := requestIDs(filterTree(collections, "订单"))
	if !slices.Equal(orders, []string{testOrdersID}) {
		t.Fatalf("订单 filter = %v, want [%s]", orders, testOrdersID)
	}
	ws := requestIDs(filterTree(collections, "websocket"))
	if !slices.Equal(ws, []string{testWSID}) {
		t.Fatalf("websocket filter = %v, want [%s]", ws, testWSID)
	}
	if got := filterTree(collections, "no-such-request"); len(got) != 0 {
		t.Fatalf("empty filter returned %d roots", len(got))
	}
}

func TestFilterHistory(t *testing.T) {
	entries := []*historyEntry{
		{HistoryEntry: workspace.HistoryEntry{ID: "1", Method: "GET", Name: "获取用户", URL: "https://api.example.com/users"}},
		{HistoryEntry: workspace.HistoryEntry{ID: "2", Method: "POST", Name: "订单列表", URL: "https://api.example.com/orders"}},
	}
	if got := len(filterHistory(entries, "")); got != 2 {
		t.Fatalf("unfiltered history = %d, want 2", got)
	}
	filtered := filterHistory(entries, "GET")
	if len(filtered) != 1 || filtered[0].ID != "1" {
		t.Fatalf("GET history = %+v", filtered)
	}
}
