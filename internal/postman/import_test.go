package postman

import (
	"errors"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func importT(t *testing.T, doc string) *ImportResult {
	t.Helper()
	result, err := Import([]byte(doc))
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	return result
}

func collectRequests(nodes []workspace.Node) []workspace.Request {
	var out []workspace.Request
	for _, node := range nodes {
		if node.Request != nil {
			out = append(out, *node.Request)
		}
		out = append(out, collectRequests(node.Children)...)
	}
	return out
}

func allRequests(result *ImportResult) []workspace.Request {
	return collectRequests(result.Root.Children)
}

func childNodeByName(nodes []workspace.Node, name string) workspace.Node {
	for _, node := range nodes {
		if node.Name == name {
			return node
		}
	}
	return workspace.Node{}
}

func findRequest(t *testing.T, result *ImportResult, name string) workspace.Request {
	t.Helper()
	for _, req := range allRequests(result) {
		if req.Name == name {
			return req
		}
	}
	t.Fatalf("request %q not found in %+v", name, allRequests(result))
	return workspace.Request{}
}

func hasWarning(result *ImportResult, substr string) bool {
	for _, warning := range result.Warnings {
		if strings.Contains(warning, substr) {
			return true
		}
	}
	return false
}

func TestDetect(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want bool
	}{
		{
			name: "postman v2.1",
			doc:  `{"info":{"name":"x","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[]}`,
			want: true,
		},
		{name: "top-level array", doc: `[{"name":"a","request":{"method":"GET","url":"http://x"}}]`, want: true},
		{name: "openapi", doc: `{"openapi":"3.1.0","paths":{}}`, want: false},
		{name: "swagger", doc: `{"swagger":"2.0","paths":{}}`, want: false},
		{name: "empty object", doc: `{}`, want: false},
		{name: "invalid json", doc: `not json`, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Detect([]byte(tc.doc)); got != tc.want {
				t.Errorf("Detect() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestImportStandardV21(t *testing.T) {
	doc := `{
	  "info": {"name":"个人项目","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
	  "variable": [{"key":"baseUrl","value":"https://api.example.com"}],
	  "item": [
	    {"name":"用户","item":[
	      {"name":"登录","request":{
	        "method":"post",
	        "header":[{"key":"Content-Type","value":"application/json"}],
	        "url":{"raw":"{{baseUrl}}/v1/login","host":["{{baseUrl}}"],"path":["v1","login"],
	               "query":[{"key":"from","value":"web"},{"key":"skip","value":"1","disabled":true},{"key":"q","value":"a b"}]},
	        "body":{"mode":"raw","raw":"{\"user\":\"a\"}","options":{"raw":{"language":"json"}}},
	        "auth":{"type":"bearer","bearer":[{"key":"token","value":"TOKEN"}]},
	        "response":[{"name":"ok","code":201,"header":[{"key":"Content-Type","value":"application/json"}],"body":"{\"ok\":true}"}]
	      }},
	      {"name":"获取验证码","request":{"method":"GET","url":"https://api.example.com/code?from=web"}}
	    ]}
	  ]
	}`
	result := importT(t, doc)
	if result.Root.Name != "个人项目" {
		t.Fatalf("collection name = %q", result.Root.Name)
	}
	if result.Environment == nil || result.Environment.Name != "个人项目" || len(result.Environment.Variables) != 1 {
		t.Fatalf("environment = %+v", result.Environment)
	}
	if result.Environment.Variables[0].Name != "baseUrl" || result.Environment.Variables[0].Value != "https://api.example.com" {
		t.Fatalf("environment variable = %+v", result.Environment.Variables[0])
	}
	folder := childNodeByName(result.Root.Children, "用户")
	if folder.Kind != workspace.NodeFolder {
		t.Fatalf("folders = %+v", result.Root.Children)
	}

	login := findRequest(t, result, "登录")
	if login.Method != "POST" || login.URL != "{{baseUrl}}/v1/login" {
		t.Fatalf("login = %+v", login)
	}
	if len(login.QueryParams) != 3 {
		t.Fatalf("login query params = %+v", login.QueryParams)
	}
	if !login.QueryParams[0].Enabled || login.QueryParams[0].Key != "from" || login.QueryParams[0].Value != "web" {
		t.Errorf("query[0] = %+v", login.QueryParams[0])
	}
	if login.QueryParams[1].Enabled || login.QueryParams[1].Key != "skip" {
		t.Errorf("query[1] should be disabled: %+v", login.QueryParams[1])
	}
	if login.QueryParams[2].Value != "a b" {
		t.Errorf("query[2] = %+v", login.QueryParams[2])
	}
	if login.Body.Mode != workspace.BodyJSON || login.Body.Text != `{"user":"a"}` {
		t.Errorf("login body = %+v", login.Body)
	}
	if login.Auth.Type != workspace.AuthBearer || login.Auth.Token.Value != "TOKEN" {
		t.Errorf("login auth = %+v", login.Auth)
	}
	if len(login.ResponseVariants) != 1 {
		t.Fatalf("response variants = %+v", login.ResponseVariants)
	}
	variant := login.ResponseVariants[0]
	if variant.Name != "ok" || variant.Status != 201 || variant.ContentType != "application/json" || variant.Body != `{"ok":true}` {
		t.Errorf("response variant = %+v", variant)
	}

	captcha := findRequest(t, result, "获取验证码")
	if captcha.Method != "GET" || captcha.URL != "https://api.example.com/code" {
		t.Fatalf("captcha URL = %q method %q", captcha.URL, captcha.Method)
	}
	if len(captcha.QueryParams) != 1 || captcha.QueryParams[0].Key != "from" || captcha.QueryParams[0].Value != "web" {
		t.Fatalf("captcha query params = %+v", captcha.QueryParams)
	}
}

func TestFoldersNested(t *testing.T) {
	doc := `{"info":{"name":"x"},"item":[
	  {"name":"根请求","request":{"method":"GET","url":"https://a.b/root"}},
	  {"name":"A","item":[
	    {"name":"A1","request":{"method":"GET","url":"https://a.b/a1"}},
	    {"name":"B","item":[
	      {"name":"B1","request":{"method":"GET","url":"https://a.b/b1"}}
	    ]}
	  ]},
	  {"name":"空目录","item":[]}
	]}`
	result := importT(t, doc)
	directRequests := 0
	for _, node := range result.Root.Children {
		if node.Kind == workspace.NodeRequest {
			directRequests++
		}
	}
	if directRequests != 1 {
		t.Fatalf("top-level request count = %d: %+v", directRequests, result.Root.Children)
	}
	rootRequest := childNodeByName(result.Root.Children, "根请求")
	if rootRequest.Kind != workspace.NodeRequest || rootRequest.Request == nil || rootRequest.Request.Name != "根请求" {
		t.Fatalf("top-level request = %+v", rootRequest)
	}
	a := childNodeByName(result.Root.Children, "A")
	if a.Kind != workspace.NodeFolder {
		t.Fatalf("root folders = %+v", result.Root.Children)
	}
	a1 := childNodeByName(a.Children, "A1")
	if a1.Kind != workspace.NodeRequest || a1.Request == nil || a1.Request.Name != "A1" {
		t.Fatalf("folder A requests = %+v", a.Children)
	}
	b := childNodeByName(a.Children, "B")
	if b.Kind != workspace.NodeFolder {
		t.Fatalf("folder A children = %+v", a.Children)
	}
	b1 := childNodeByName(b.Children, "B1")
	if b1.Kind != workspace.NodeRequest || b1.Request == nil || b1.Request.Name != "B1" {
		t.Fatalf("folder B requests = %+v", b.Children)
	}
}

func TestSameURLDifferentHeaders(t *testing.T) {
	doc := `{"info":{"name":"x"},"item":[
	  {"name":"A","request":{"method":"POST","url":"https://gps.example.com/","header":[{"key":"X-Mode","value":"a"}]}},
	  {"name":"B","request":{"method":"POST","url":"https://gps.example.com/","header":[{"key":"X-Mode","value":"b"}]}},
	  {"name":"C","request":{"method":"POST","url":"https://gps.example.com/","header":[{"key":"X-Mode","value":"c"}]}}
	]}`
	result := importT(t, doc)
	reqs := allRequests(result)
	if len(reqs) != 3 {
		t.Fatalf("dedup happened: got %d requests", len(reqs))
	}
	seen := map[string]bool{}
	for _, req := range reqs {
		seen[req.Headers[0].Value] = true
	}
	for _, want := range []string{"a", "b", "c"} {
		if !seen[want] {
			t.Fatalf("header variant %q lost: %+v", want, reqs)
		}
	}
}

func TestArrayHeaderValue(t *testing.T) {
	doc := `{"info":{"name":"x"},"item":[{"name":"r","request":{
	  "method":"GET","url":"https://a.b/c",
	  "header":[{"key":"Authorization","value":["Bearer eyJhbGciOi..."]}]
	}}]}`
	result := importT(t, doc)
	req := findRequest(t, result, "r")
	if got := req.Headers[0].Value; got != "Bearer eyJhbGciOi..." {
		t.Fatalf("header value = %q", got)
	}
	if !hasWarning(result, "数组") {
		t.Fatalf("missing array header warning: %+v", result.Warnings)
	}
}

func TestBareTopLevelArray(t *testing.T) {
	doc := `[{"name":"a","request":"https://a.b"},
	         {"name":"b","request":{"method":"PUT","url":{"host":["a.b"],"path":["v1"]}}}]`
	result := importT(t, doc)
	if len(allRequests(result)) != 2 {
		t.Fatalf("requests = %d", len(allRequests(result)))
	}
	a := findRequest(t, result, "a")
	b := findRequest(t, result, "b")
	if a.URL != "https://a.b" || b.Method != "PUT" || b.URL != "a.b/v1" {
		t.Fatalf("requests = %+v", allRequests(result))
	}
	if !hasWarning(result, "顶层是数组") {
		t.Fatalf("missing top-level array warning: %+v", result.Warnings)
	}
}

func TestURLVariants(t *testing.T) {
	cases := []struct {
		name          string
		url           string
		wantURL       string
		wantQueryLen  int
		wantPathParam bool
	}{
		{name: "raw priority", url: `{"raw":"{{baseUrl}}/v1/login","host":["wrong"],"path":["wrong"]}`, wantURL: "{{baseUrl}}/v1/login"},
		{name: "protocol host path", url: `{"protocol":"https","host":["api","example","com"],"path":["v1","login"]}`, wantURL: "https://api.example.com/v1/login"},
		{name: "port", url: `{"protocol":"http","host":["localhost"],"port":"8080","path":["health"]}`, wantURL: "http://localhost:8080/health"},
		{name: "path with slash", url: `{"host":["a.b"],"path":"/v1/login"}`, wantURL: "a.b/v1/login"},
		{name: "query disabled", url: `{"host":["a.b"],"path":["c"],"query":[{"key":"a","value":"1"},{"key":"skip","value":"2","disabled":true}]}`, wantURL: "a.b/c", wantQueryLen: 2},
		{name: "host with scheme", url: `{"host":["https://a.b"],"path":["v1"]}`, wantURL: "https://a.b/v1"},
		{name: "empty path", url: `{"host":["a.b"]}`, wantURL: "a.b"},
		{name: "string url", url: `"https://a.b/x"`, wantURL: "https://a.b/x"},
		{name: "path variable", url: `{"host":["https://a.b"],"path":["users",":id"],"variable":[{"key":"id","value":"7"}]}`, wantURL: "https://a.b/users/{id}", wantPathParam: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := `{"info":{"name":"x"},"item":[{"name":"r","request":{"method":"GET","url":` + tc.url + `}}]}`
			result := importT(t, doc)
			req := findRequest(t, result, "r")
			if req.URL != tc.wantURL {
				t.Fatalf("URL = %q, want %q", req.URL, tc.wantURL)
			}
			if len(req.QueryParams) != tc.wantQueryLen {
				t.Fatalf("query params = %+v, want len %d", req.QueryParams, tc.wantQueryLen)
			}
			if tc.wantQueryLen == 2 && (req.QueryParams[1].Enabled || req.QueryParams[1].Key != "skip") {
				t.Errorf("disabled query not preserved: %+v", req.QueryParams)
			}
			if tc.wantPathParam && (len(req.PathParams) != 1 || req.PathParams[0].Key != "id" || req.PathParams[0].Value != "7") {
				t.Errorf("path params = %+v", req.PathParams)
			}
		})
	}
}

func TestBodyModes(t *testing.T) {
	doc := `{"info":{"name":"x"},"item":[
	  {"name":"json","request":{"method":"POST","url":"https://a.b","body":{"mode":"raw","raw":"{\"a\":1}","options":{"raw":{"language":"json"}}}}},
	  {"name":"text","request":{"method":"POST","url":"https://a.b","body":{"mode":"raw","raw":"hello","options":{"raw":{"language":"text"}}}}},
	  {"name":"form","request":{"method":"POST","url":"https://a.b","body":{"mode":"urlencoded","urlencoded":[{"key":"a","value":"1"},{"key":"b","value":"2","disabled":true}]}}},
	  {"name":"multipart","request":{"method":"POST","url":"https://a.b","body":{"mode":"formdata","formdata":[
	    {"key":"name","value":"Ada","type":"text"},
	    {"key":"file","type":"file","src":"C:/tmp/a.txt","contentType":"text/plain"},
	    {"key":"nofile","type":"file"}
	  ]}}},
	  {"name":"file","request":{"method":"POST","url":"https://a.b","body":{"mode":"file","src":"C:/tmp/a.bin"}}},
	  {"name":"graphql","request":{"method":"POST","url":"https://a.b","body":{"mode":"graphql","graphql":{"query":"query Q($id: ID!) { user(id: $id) }","variables":"{\"id\":\"42\"}"}}}},
	  {"name":"unknown","request":{"method":"POST","url":"https://a.b","body":{"mode":"weird"}}}
	]}`
	result := importT(t, doc)
	if body := findRequest(t, result, "json").Body; body.Mode != workspace.BodyJSON || body.Text != `{"a":1}` {
		t.Errorf("json body = %+v", body)
	}
	if body := findRequest(t, result, "text").Body; body.Mode != workspace.BodyText || body.Text != "hello" {
		t.Errorf("text body = %+v", body)
	}
	form := findRequest(t, result, "form").Body
	if form.Mode != workspace.BodyForm || len(form.Form) != 2 || form.Form[0].Key != "a" || form.Form[1].Enabled {
		t.Errorf("form body = %+v", form)
	}
	multipart := findRequest(t, result, "multipart").Body
	if multipart.Mode != workspace.BodyMultipart || len(multipart.Multipart) != 3 {
		t.Fatalf("multipart body = %+v", multipart)
	}
	if multipart.Multipart[0].Kind != "text" || multipart.Multipart[0].Value != "Ada" {
		t.Errorf("multipart text part = %+v", multipart.Multipart[0])
	}
	if multipart.Multipart[1].Kind != "file" || multipart.Multipart[1].FilePath != "C:/tmp/a.txt" || multipart.Multipart[1].ContentType != "text/plain" {
		t.Errorf("multipart file part = %+v", multipart.Multipart[1])
	}
	if !hasWarning(result, "没有本地文件路径") {
		t.Errorf("missing multipart file warning: %+v", result.Warnings)
	}
	file := findRequest(t, result, "file").Body
	if file.Mode != workspace.BodyBinary || file.FilePath != "C:/tmp/a.bin" {
		t.Errorf("file body = %+v", file)
	}
	if body := findRequest(t, result, "graphql").Body; body.Mode != workspace.BodyGraphQL ||
		body.GraphQL == nil || body.GraphQL.Query != "query Q($id: ID!) { user(id: $id) }" ||
		body.GraphQL.Variables != `{"id":"42"}` {
		t.Errorf("graphql body = %+v", body)
	}
	if body := findRequest(t, result, "unknown").Body; body.Mode != workspace.BodyNone {
		t.Errorf("unknown body = %+v", body)
	}
	if hasWarning(result, "GraphQL") || !hasWarning(result, "weird") {
		t.Errorf("body warnings = %+v", result.Warnings)
	}
}

func TestAuthInheritance(t *testing.T) {
	doc := `{
	  "info":{"name":"x"},
	  "auth":{"type":"bearer","bearer":[{"key":"token","value":"COLL"}]},
	  "item":[
	    {"name":"collection-inherited","request":{"method":"GET","url":"https://a.b"}},
	    {"name":"Folder","item":[{"name":"F","auth":{"type":"basic","basic":[{"key":"username","value":"Ada"},{"key":"password","value":"secret"}]},"item":[
	      {"name":"folder-inherited","request":{"method":"GET","url":"https://a.b"}},
	      {"name":"override-key","request":{"method":"GET","url":"https://a.b","auth":{"type":"apikey","apikey":[{"key":"key","value":"X-Key"},{"key":"value","value":"key-value"},{"key":"in","value":"query"}]}}},
	      {"name":"noauth","request":{"method":"GET","url":"https://a.b","auth":{"type":"noauth"}}}
	    ]}]},
	    {"name":"unsupported","request":{"method":"GET","url":"https://a.b","auth":{"type":"digest"}}}
	  ]
	}`
	result := importT(t, doc)

	coll := findRequest(t, result, "collection-inherited")
	if coll.Auth.Type != workspace.AuthBearer || coll.Auth.Token.Value != "COLL" {
		t.Errorf("collection auth = %+v", coll.Auth)
	}
	folder := findRequest(t, result, "folder-inherited")
	if folder.Auth.Type != workspace.AuthBasic || folder.Auth.Username != "Ada" || folder.Auth.Password.Value != "secret" {
		t.Errorf("folder auth = %+v", folder.Auth)
	}
	key := findRequest(t, result, "override-key")
	if key.Auth.Type != workspace.AuthAPIKey || key.Auth.APIKeyName != "X-Key" || key.Auth.APIKeyValue.Value != "key-value" || key.Auth.APIKeyIn != workspace.APIKeyQuery {
		t.Errorf("request API key auth = %+v", key.Auth)
	}
	noauth := findRequest(t, result, "noauth")
	if noauth.Auth.Type != workspace.AuthNone {
		t.Errorf("noauth = %+v", noauth.Auth)
	}
	unsupported := findRequest(t, result, "unsupported")
	if unsupported.Auth.Type != "" {
		t.Errorf("unsupported auth = %+v", unsupported.Auth)
	}
	if !hasWarning(result, "digest") {
		t.Errorf("unsupported auth warning = %+v", result.Warnings)
	}
}

func TestVariablesEnvironment(t *testing.T) {
	doc := `{"info":{"name":"演示"},"variable":[{"key":"baseUrl","value":"https://a"},{"key":"baseUrl","value":"https://b"},{"key":"token","value":"abc"}],"item":[{"name":"r","request":{"method":"GET","url":"{{baseUrl}}/x"}}]}`
	result := importT(t, doc)
	if result.Environment == nil || result.Environment.Name != "演示" {
		t.Fatalf("environment = %+v", result.Environment)
	}
	if len(result.Environment.Variables) != 2 {
		t.Fatalf("variables = %+v", result.Environment.Variables)
	}
	if result.Environment.Variables[0].Name != "baseUrl" || result.Environment.Variables[0].Value != "https://a" {
		t.Errorf("first variable = %+v", result.Environment.Variables[0])
	}
	if !hasWarning(result, "重复") {
		t.Errorf("duplicate variable warning = %+v", result.Warnings)
	}

	noVars := importT(t, `{"info":{"name":"x"},"item":[{"name":"r","request":{"method":"GET","url":"https://a.b"}}]}`)
	if noVars.Environment != nil {
		t.Errorf("collection without variables created environment: %+v", noVars.Environment)
	}
}

func TestScriptsAndResponseWarnings(t *testing.T) {
	doc := `{"info":{"name":"x"},"item":[{"name":"r","request":{
	  "method":"GET","url":"https://a.b",
	  "event":[{"listen":"test","script":{"exec":["pm.test('x',()=>{})"]}}],
	  "response":[{"name":"ok","code":"200","body":"{\"ok\":true}"},{"name":"bad"}, "not-an-object"]
	}}]}`
	result := importT(t, doc)
	req := findRequest(t, result, "r")
	if len(req.ResponseVariants) != 2 {
		t.Fatalf("response variants = %+v", req.ResponseVariants)
	}
	if req.ResponseVariants[0].Body != `{"ok":true}` || req.ResponseVariants[0].Status != 200 {
		t.Errorf("first response variant = %+v", req.ResponseVariants[0])
	}
	if !hasWarning(result, "脚本") {
		t.Errorf("script warning = %+v", result.Warnings)
	}
	if !hasWarning(result, "响应示例格式异常") {
		t.Errorf("response warning = %+v", result.Warnings)
	}
}

func TestRejectsOpenAPIAndEmptyCollections(t *testing.T) {
	if _, err := Import([]byte(`{"openapi":"3.1.0","paths":{}}`)); !errors.Is(err, ErrNotPostman) {
		t.Fatalf("OpenAPI error = %v, want ErrNotPostman", err)
	}
	if _, err := Import([]byte(`{"info":{"name":"empty"},"item":[]}`)); err == nil {
		t.Fatal("empty collection import succeeded")
	}
}
