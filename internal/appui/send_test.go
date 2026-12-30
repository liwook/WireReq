package appui

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/workspace"
)

func waitForUI(t *testing.T, tt *ui.Tester, want string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		tt.Frame()
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", want)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

type sentRequest struct {
	method      string
	path        string
	rawQuery    string
	body        string
	contentType string
	accept      string
}

func TestSendShowsLoadingThenLiveResponse(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]

	captured := make(chan sentRequest, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		captured <- sentRequest{
			method:      r.Method,
			path:        r.URL.EscapedPath(),
			rawQuery:    r.URL.RawQuery,
			body:        string(raw),
			contentType: r.Header.Get("Content-Type"),
			accept:      r.Header.Get("Accept"),
		}
		<-release
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Reply", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"live":true}`))
	}))
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		server.Close()
	})

	login.url.Set(server.URL + "/v1/login")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-captured:
		if got.method != "POST" || got.path != "/v1/login" || got.rawQuery != "source=web&remember=true" {
			t.Errorf("sent request = %s %s?%s", got.method, got.path, got.rawQuery)
		}
		if got.contentType != "application/json" || got.accept != "application/json" {
			t.Errorf("sent headers = Content-Type %q, Accept %q", got.contentType, got.accept)
		}
		if got.body != login.body.Buffer.String() {
			t.Errorf("sent body = %q, want %q", got.body, login.body.Buffer.String())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach the server")
	}

	tt.Frame()
	if !tt.HasText("正在发送请求") {
		t.Error("loading state is not shown")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "取消"); !ok {
		t.Error("cancel button is not shown while sending")
	}

	releaseOnce.Do(func() { close(release) })
	waitForUI(t, tt, "live response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})

	live := login.live.Peek()
	if live == nil || !live.live || live.status != http.StatusCreated {
		t.Fatalf("live response = %+v", live)
	}
	if live.body != `{"live":true}` || live.contentType != "application/json" {
		t.Errorf("live response content = %q, %q", live.body, live.contentType)
	}
	if !hasHeader(live.headers, "X-Reply", "yes") {
		t.Errorf("live headers do not contain X-Reply: %+v", live.headers)
	}
	for _, want := range []string{"201 Created", "实时"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in the live response view", want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "发送"); !ok {
		t.Error("send button did not return after the response")
	}

	login.responseTab.Set(1)
	tt.Frame()
	if !tt.HasText("X-Reply") {
		t.Error("live response headers are not shown")
	}
	login.responseTab.Set(0)
	tt.Frame()

	if err := tt.Click("状态变体"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("用户名或密码错误"); err != nil {
		t.Fatal(err)
	}
	if login.showLive.Peek() {
		t.Error("selecting a saved variant did not leave the live view")
	}
	if got := login.selected.Peek(); got == nil || got.status != http.StatusUnauthorized {
		t.Fatalf("selected variant = %+v, want 401", got)
	}
	if _, ok := tt.AccessNamed("401 Unauthorized"); !ok {
		t.Error("saved variant status is not shown")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "查看实时响应"); !ok {
		t.Error("no control returns to the live response")
	}
	if err := tt.Click("查看实时响应"); err != nil {
		t.Fatal(err)
	}
	if !login.showLive.Peek() {
		t.Error("clicking the live control did not return to the live response")
	}
	if _, ok := tt.AccessNamed("201 Created"); !ok {
		t.Error("live response is not shown again")
	}
}

func hasHeader(headers []workspace.KV, key, value string) bool {
	for _, header := range headers {
		if strings.EqualFold(header.Key, key) && header.Value == value {
			return true
		}
	}
	return false
}

func TestCancelRequest(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]

	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startOnce.Do(func() { close(started) })
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		server.Close()
	})

	login.url.Set(server.URL + "/slow")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach the server")
	}
	tt.Frame()
	if !tt.HasText("正在发送请求") {
		t.Error("loading state is not shown before cancelling")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if login.sending.Peek() {
		t.Error("request is still marked as sending after cancel")
	}
	if got := login.sendErr.Peek(); got != "请求已取消" {
		t.Errorf("send error = %q, want 请求已取消", got)
	}
	if login.live.Peek() != nil {
		t.Error("a response remains after cancelling")
	}
	for _, want := range []string{"请求未完成", "请求已取消"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q after cancelling", want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "发送"); !ok {
		t.Error("send button did not return after cancelling")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "取消"); ok {
		t.Error("cancel button is still shown after cancelling")
	}
}

func TestSendValidationError(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	login.url.Set("")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if login.sending.Peek() {
		t.Error("validation failure left the request sending")
	}
	if got := login.sendErr.Peek(); got != "请输入请求 URL" {
		t.Errorf("validation error = %q", got)
	}
	for _, want := range []string{"请求未完成", "请输入请求 URL"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in the error state", want)
		}
	}
}

func TestPathParametersAreSent(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]

	if err := tt.Click("路径参数"); err != nil {
		t.Fatal(err)
	}
	if got := login.paramsTab.Peek(); got != 1 {
		t.Fatalf("params tab = %d, want path parameters", got)
	}
	if !tt.HasText("URL 路径中使用 {name} 占位") {
		t.Error("path parameter hint is not shown")
	}
	if err := tt.Click("添加一行"); err != nil {
		t.Fatal(err)
	}
	rows := login.pathParams.rows.Peek()
	if len(rows) != 1 {
		t.Fatalf("path parameter rows = %d, want 1", len(rows))
	}
	rows[0].key.Set("id")
	rows[0].value.Set("42")

	paths := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.EscapedPath()
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/users/{id}/orders")
	login.method.Set("GET")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "path request response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	select {
	case got := <-paths:
		if got != "/users/42/orders" {
			t.Errorf("request path = %q, want /users/42/orders", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("path request did not reach the server")
	}
}

type receivedMultipartPart struct {
	name        string
	filename    string
	contentType string
	body        string
}

func TestMultipartBodyUIAndSend(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "avatar.txt")
	if err := os.WriteFile(filePath, []byte("avatar-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	type result struct {
		topType string
		parts   []receivedMultipartPart
		err     string
	}
	resultCh := make(chan result, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := result{topType: r.Header.Get("Content-Type")}
		reader, err := r.MultipartReader()
		if err != nil {
			res.err = err.Error()
		} else {
			for {
				part, err := reader.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					res.err = err.Error()
					break
				}
				raw, _ := io.ReadAll(part)
				res.parts = append(res.parts, receivedMultipartPart{
					name:        part.FormName(),
					filename:    part.FileName(),
					contentType: part.Header.Get("Content-Type"),
					body:        string(raw),
				})
			}
		}
		resultCh <- res
		if res.err != "" {
			http.Error(w, res.err, http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}
	if got := login.section.Peek(); got != 2 {
		t.Fatalf("request section = %d, want body", got)
	}
	chooseBodyMode(t, tt, "Multipart")
	if err := tt.Click("添加文本字段"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("添加文件"); err != nil {
		t.Fatal(err)
	}
	parts := login.multipart.parts.Peek()
	if len(parts) != 2 {
		t.Fatalf("multipart parts = %d, want 2", len(parts))
	}
	parts[0].name.Set("comment")
	parts[0].value.Set("hello multipart")
	parts[1].name.Set("upload")
	parts[1].filePath.Set(filePath)
	parts[1].contentType.Set("text/custom")

	login.url.Set(server.URL + "/v1/profile")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "multipart response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	res := <-resultCh
	if res.err != "" {
		t.Fatalf("multipart parse failed: %s", res.err)
	}
	if !strings.HasPrefix(res.topType, "multipart/form-data; boundary=") {
		t.Errorf("top Content-Type = %q, want a generated multipart boundary", res.topType)
	}
	if len(res.parts) != 2 {
		t.Fatalf("received parts = %+v, want 2", res.parts)
	}
	byName := make(map[string]receivedMultipartPart, len(res.parts))
	for _, part := range res.parts {
		byName[part.name] = part
	}
	if got := byName["comment"]; got.body != "hello multipart" || got.contentType != "" {
		t.Errorf("comment part = %+v", got)
	}
	if got := byName["upload"]; got.body != "avatar-bytes" || got.filename != "avatar.txt" || got.contentType != "text/custom" {
		t.Errorf("upload part = %+v", got)
	}
	if got := login.live.Peek(); got == nil || got.status != http.StatusOK {
		t.Errorf("live response = %+v", got)
	}
}

func TestGraphQLSend(t *testing.T) {
	type result struct {
		contentType string
		body        string
	}
	resultCh := make(chan result, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		resultCh <- result{contentType: r.Header.Get("Content-Type"), body: string(raw)}
		_, _ = w.Write([]byte(`{"data":{"hello":"Ada"}}`))
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	v := app.activeEnvironment().addVariable()
	v.name.Set("who")
	v.value.Set("Ada")
	app.newGraphQLRequest()
	req := app.tabs[modeHTTP].active.Peek()
	if req == nil {
		t.Fatal("GraphQL request was not opened")
	}
	req.url.Set(server.URL + "/graphql")
	req.gqlQuery.Buffer.Edit(editor.Edit{Start: 0, Text: "query Q($name: String) { hello(name: $name) }"})
	req.gqlVariables.Buffer.Edit(editor.Edit{Start: 0, Text: `{"name": "{{who}}"}`})
	req.gqlOperation.Set("Q")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "graphql response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})
	got := <-resultCh
	wantBody := `{"operationName":"Q","query":"query Q($name: String) { hello(name: $name) }","variables":{"name":"Ada"}}`
	if got.contentType != "application/json" || got.body != wantBody {
		t.Errorf("request = %q / %s, want application/json / %s", got.contentType, got.body, wantBody)
	}
	if live := req.live.Peek(); live == nil || live.status != http.StatusOK || live.body != `{"data":{"hello":"Ada"}}` {
		t.Errorf("live response = %+v", live)
	}
}

func TestGraphQLSendErrors(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	req := newEmptyGraphQLRequest()
	req.url.Set("https://api.example.com/graphql")

	spec, err := app.sendSpec(req)
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.httpClient.Do(context.Background(), spec)
	if err == nil || formatSendError(err) != "GraphQL 查询不能为空" {
		t.Fatalf("empty query err = %v, formatted = %v", err, formatSendError(err))
	}
	req.gqlQuery.Buffer.Edit(editor.Edit{Start: 0, Text: "{ hello }"})
	req.gqlVariables.Buffer.Edit(editor.Edit{Start: 0, Text: `{"id": `})
	tt.Frame()
	spec, err = app.sendSpec(req)
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.httpClient.Do(context.Background(), spec)
	if err == nil || formatSendError(err) != "GraphQL 变量必须是合法的 JSON 对象" {
		t.Fatalf("invalid variables err = %v, formatted = %v", err, formatSendError(err))
	}
}
func TestBasicAuthUISend(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Basic Auth")
	typeAuthField(t, tt, "用户名", "Ada")
	typeAuthField(t, tt, "密码", "ui-basic-password")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	authorization := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization <- r.Header.Get("Authorization")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/basic")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "basic auth response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("Ada:ui-basic-password"))
	if got := <-authorization; got != want {
		t.Errorf("Authorization = %q, want %q", got, want)
	}
}

func TestAPIKeyHeaderUISend(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "API Key")
	typeAuthField(t, tt, "API Key 名称", "X-UI-API-Key")
	typeAuthField(t, tt, "API Key 值", "ui-header-key")
	chooseAPIKeyLocation(t, tt, "请求头")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	apiKey := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey <- r.Header.Get("X-UI-API-Key")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/header-key")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "API key header response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	if got := <-apiKey; got != "ui-header-key" {
		t.Errorf("X-UI-API-Key = %q, want ui-header-key", got)
	}
}

func TestAPIKeyQueryUISend(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "API Key")
	typeAuthField(t, tt, "API Key 名称", "ui_api_key")
	typeAuthField(t, tt, "API Key 值", "ui-query-key")
	chooseAPIKeyLocation(t, tt, "查询参数")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	apiKey := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey <- r.URL.Query().Get("ui_api_key")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/query-key")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "API key query response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	if got := <-apiKey; got != "ui-query-key" {
		t.Errorf("ui_api_key = %q, want ui-query-key", got)
	}
}
