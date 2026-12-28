package appui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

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
	req := app.httpActive.Peek()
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
