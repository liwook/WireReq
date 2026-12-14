package appui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
