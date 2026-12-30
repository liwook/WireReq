package appui

import (
	"reflect"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/graphql"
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
	var walk func([]workspace.Node)
	walk = func(nodes []workspace.Node) {
		for _, node := range nodes {
			if node.Request != nil && node.Request.ID == testLoginID {
				source = *node.Request
			}
			walk(node.Children)
		}
	}
	walk(fixture.Nodes)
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
	collections, _, _ := buildRuntimeWorkspace(testWorkspaceData().Nodes)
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
func chooseBodyMode(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "Body 类型")
	if !ok {
		t.Fatal("body mode select not found")
	}
	tt.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	if err := tt.Click(want); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func TestBodyTypePanelsAndPersistence(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}

	chooseBodyMode(t, tt, "表单")
	if req.bodyMode.Peek() != bodyForm {
		t.Fatalf("body mode = %q, want form", req.bodyMode.Peek())
	}
	if err := tt.Click("添加一行"); err != nil {
		t.Fatal(err)
	}
	rows := req.form.rows.Peek()
	if len(rows) != 1 {
		t.Fatalf("form rows = %d, want 1", len(rows))
	}
	rows[0].key.Set("name")
	rows[0].value.Set("Ada")

	chooseBodyMode(t, tt, "Multipart")
	if req.bodyMode.Peek() != bodyMultipart {
		t.Fatalf("body mode = %q, want multipart", req.bodyMode.Peek())
	}
	if err := tt.Click("添加文本字段"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("添加文件"); err != nil {
		t.Fatal(err)
	}
	parts := req.multipart.parts.Peek()
	if len(parts) != 2 {
		t.Fatalf("multipart parts = %d, want 2", len(parts))
	}
	if parts[0].kind.Peek() != multipartText || parts[1].kind.Peek() != multipartFile {
		t.Fatalf("multipart kinds = %q, %q", parts[0].kind.Peek(), parts[1].kind.Peek())
	}
	parts[0].name.Set("comment")
	parts[0].value.Set("hello")
	parts[1].name.Set("upload")
	parts[1].filePath.Set("/tmp/upload.txt")
	parts[1].contentType.Set("text/plain")

	chooseBodyMode(t, tt, "二进制")
	if req.bodyMode.Peek() != bodyBinary {
		t.Fatalf("body mode = %q, want binary", req.bodyMode.Peek())
	}
	req.binaryPath.Set("/tmp/payload.bin")
	tt.Frame()

	reloaded := reopenApp(t, app, newMemorySecrets())
	got := reloaded.requests[req.id]
	if got == nil {
		t.Fatalf("request %q was not persisted", req.id)
	}
	if got.bodyMode.Peek() != bodyBinary {
		t.Errorf("reloaded body mode = %q", got.bodyMode.Peek())
	}
	formRows := got.form.rows.Peek()
	if len(formRows) != 1 || formRows[0].key.Peek() != "name" || formRows[0].value.Peek() != "Ada" {
		t.Errorf("persisted form rows = %+v", formRows)
	}
	mparts := got.multipart.parts.Peek()
	if len(mparts) != 2 {
		t.Fatalf("persisted multipart parts = %d, want 2", len(mparts))
	}
	if mparts[0].name.Peek() != "comment" || mparts[0].value.Peek() != "hello" || mparts[0].kind.Peek() != multipartText {
		t.Errorf("persisted text part = %+v", mparts[0])
	}
	if mparts[1].name.Peek() != "upload" || mparts[1].filePath.Peek() != "/tmp/upload.txt" || mparts[1].contentType.Peek() != "text/plain" || mparts[1].kind.Peek() != multipartFile {
		t.Errorf("persisted file part = %+v", mparts[1])
	}
	if got.binaryPath.Peek() != "/tmp/payload.bin" {
		t.Errorf("persisted binary path = %q", got.binaryPath.Peek())
	}
}

func TestGraphQLBodyModeAndNewRequest(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("GraphQL 请求"); err != nil {
		t.Fatal(err)
	}
	req := app.tabs[modeHTTP].active.Peek()
	if req == nil {
		t.Fatal("GraphQL request was not opened")
	}
	if req.bodyMode.Peek() != bodyGraphQL || req.method.Peek() != "POST" {
		t.Fatalf("mode = %q, method = %q, want GraphQL / POST", req.bodyMode.Peek(), req.method.Peek())
	}
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}
	req.gqlQuery.Buffer.Edit(editor.Edit{Start: 0, Text: "query Q($id: ID!) { user(id: $id) { name } }"})
	req.gqlVariables.Buffer.Edit(editor.Edit{Start: 0, Text: `{"id": "42"}`})
	req.gqlOperation.Set("Q")
	tt.Frame()

	reloaded := reopenApp(t, app, newMemorySecrets())
	got := reloaded.requests[req.id]
	if got == nil {
		t.Fatalf("request %q was not persisted", req.id)
	}
	model := got.toWorkspace()
	if model.Kind != workspace.KindHTTP || model.Body.Mode != workspace.BodyGraphQL || model.Body.GraphQL == nil {
		t.Fatalf("persisted GraphQL body = %+v", model.Body)
	}
	payload, err := graphql.Payload(model.Body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"operationName":"Q","query":"query Q($id: ID!) { user(id: $id) { name } }","variables":{"id":"42"}}`
	if string(payload) != want {
		t.Errorf("payload = %s, want %s", payload, want)
	}
}

func TestGraphQLBadgeSearchAndSplit(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.newGraphQLRequest()
	req := app.tabs[modeHTTP].active.Peek()
	if req == nil {
		t.Fatal("GraphQL request was not opened")
	}
	req.name.Set("用户查询")
	tt.Frame()

	if !matchesRequest(req, "gql") || !matchesRequest(req, "POST") {
		t.Errorf("GraphQL request should match both GQL and POST")
	}
	if req.gqlSplit.Peek() != 65 {
		t.Errorf("gqlSplit = %v, want 65", req.gqlSplit.Peek())
	}
	if !tt.HasText("GQL") {
		t.Errorf("GQL badge not rendered")
	}

	req.bodyMode.Set(bodyJSON)
	tt.Frame()
	if tt.HasText("GQL") {
		t.Errorf("GQL badge still rendered after switching to JSON")
	}
	if matchesRequest(req, "gql") {
		t.Errorf("plain JSON request should not match GQL")
	}
}

func TestSwitchExistingHTTPRequestToGraphQL(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	newHTTPRequest(t, tt)
	req := app.tabs[modeHTTP].active.Peek()
	if req == nil {
		t.Fatal("new request was not opened")
	}
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}
	chooseBodyMode(t, tt, "GraphQL")
	if req.bodyMode.Peek() != bodyGraphQL {
		t.Fatalf("body mode = %q, want graphql", req.bodyMode.Peek())
	}
	if req.method.Peek() != "POST" {
		t.Errorf("method = %q, want POST", req.method.Peek())
	}
}
