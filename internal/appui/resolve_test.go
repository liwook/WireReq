package appui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestResolveRequestUsesActiveEnvironment(t *testing.T) {
	app, _ := newTestAppWithSecrets(t, newMemorySecrets())
	env := app.activeEnvironment()
	for _, variable := range []struct{ name, value string }{
		{"host", "api.example.com"},
		{"userId", "42"},
		{"qName", "source"},
		{"qVal", "web"},
		{"hName", "Trace"},
		{"hVal", "abc123"},
		{"user", "Ada"},
		{"pass", "s3cret"},
		{"bodyName", "Ada Lovelace"},
		{"proto", "json"},
	} {
		addRuntimeEnvironmentVariable(env, variable.name, variable.value)
	}

	spec := workspace.Request{
		Kind:   workspace.KindHTTP,
		Method: "POST",
		URL:    "https://{{host}}/v1/{id}",
		PathParams: []workspace.KV{
			{Enabled: true, Key: "id", Value: "{{userId}}"},
			{Enabled: false, Key: "unused", Value: "{{notDefined}}"},
		},
		QueryParams: []workspace.KV{
			{Enabled: true, Key: "q-{{qName}}", Value: "{{qVal}}"},
			{Enabled: false, Key: "{{notDefined}}", Value: "{{notDefined}}"},
		},
		Headers: []workspace.KV{
			{Enabled: true, Key: "X-{{hName}}", Value: "{{hVal}}"},
			{Enabled: false, Key: "{{notDefined}}", Value: "{{notDefined}}"},
		},
		Subprotocol: "{{proto}}",
		Auth: workspace.Auth{
			Type:     workspace.AuthBasic,
			Username: "{{user}}",
			Password: workspace.SensitiveValue{Value: "{{pass}}"},
		},
		Body: workspace.Body{
			Mode: workspace.BodyJSON,
			Text: `{"name":"{{bodyName}}"}`,
			Form: []workspace.KV{
				{Enabled: true, Key: "{{notDefined}}", Value: "{{notDefined}}"},
			},
			Multipart: []workspace.MultipartPart{
				{Enabled: true, Name: "{{notDefined}}", Value: "{{notDefined}}"},
			},
			FilePath: "{{notDefined}}",
		},
	}

	resolved, err := app.resolveRequest(spec)
	if err != nil {
		t.Fatal(err)
	}
	if spec.URL != "https://{{host}}/v1/{id}" {
		t.Errorf("resolution mutated the input request URL: %q", spec.URL)
	}
	if resolved.URL != "https://api.example.com/v1/{id}" {
		t.Errorf("resolved URL = %q", resolved.URL)
	}
	if resolved.PathParams[0].Value != "42" {
		t.Errorf("path parameter = %q", resolved.PathParams[0].Value)
	}
	if resolved.PathParams[1].Value != "{{notDefined}}" {
		t.Errorf("disabled path parameter was resolved: %+v", resolved.PathParams[1])
	}
	if resolved.QueryParams[0].Key != "q-source" || resolved.QueryParams[0].Value != "web" {
		t.Errorf("query parameter = %+v", resolved.QueryParams[0])
	}
	if resolved.QueryParams[1].Key != "{{notDefined}}" {
		t.Errorf("disabled query parameter was resolved: %+v", resolved.QueryParams[1])
	}
	if resolved.Headers[0].Key != "X-Trace" || resolved.Headers[0].Value != "abc123" {
		t.Errorf("header = %+v", resolved.Headers[0])
	}
	if resolved.Auth.Username != "Ada" || resolved.Auth.Password.Value != "s3cret" {
		t.Errorf("auth = %+v", resolved.Auth)
	}
	if resolved.Subprotocol != "json" {
		t.Errorf("subprotocol = %q", resolved.Subprotocol)
	}
	if resolved.Body.Text != `{"name":"Ada Lovelace"}` {
		t.Errorf("body text = %q", resolved.Body.Text)
	}
	if resolved.Body.Form[0].Key != "{{notDefined}}" || resolved.Body.Multipart[0].Name != "{{notDefined}}" || resolved.Body.FilePath != "{{notDefined}}" {
		t.Errorf("inactive body fields were resolved: %+v", resolved.Body)
	}
}

func TestResolveRequestBodyModes(t *testing.T) {
	app, _ := newTestAppWithSecrets(t, newMemorySecrets())
	env := app.activeEnvironment()
	for _, variable := range []struct{ name, value string }{
		{"whole", "world"},
		{"formKey", "field"},
		{"formVal", "value"},
		{"partName", "comment"},
		{"partVal", "hello"},
		{"partType", "text/plain"},
		{"partFile", "avatar.png"},
	} {
		addRuntimeEnvironmentVariable(env, variable.name, variable.value)
	}

	text, err := app.resolveRequest(workspace.Request{
		URL:  "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyText, Text: "hello {{whole}}"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if text.Body.Text != "hello world" {
		t.Errorf("text body = %q", text.Body.Text)
	}

	form, err := app.resolveRequest(workspace.Request{
		URL: "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyForm, Form: []workspace.KV{
			{Enabled: true, Key: "{{formKey}}", Value: "{{formVal}}"},
			{Enabled: false, Key: "{{formKey}}", Value: "{{formVal}}"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if form.Body.Form[0].Key != "field" || form.Body.Form[0].Value != "value" {
		t.Errorf("form row = %+v", form.Body.Form[0])
	}
	if form.Body.Form[1].Key != "{{formKey}}" {
		t.Errorf("disabled form row was resolved: %+v", form.Body.Form[1])
	}

	multipart, err := app.resolveRequest(workspace.Request{
		URL: "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyMultipart, Multipart: []workspace.MultipartPart{
			{
				Enabled:     true,
				Kind:        "text",
				Name:        "{{partName}}",
				Value:       "{{partVal}}",
				FilePath:    "{{notDefined}}",
				ContentType: "{{partType}}",
			},
			{
				Enabled:     true,
				Kind:        "file",
				Name:        "upload",
				Value:       "{{notDefined}}",
				FilePath:    "{{partFile}}",
				ContentType: "{{partType}}",
			},
			{
				Enabled: false,
				Kind:    "text",
				Name:    "{{notDefined}}",
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	textPart := multipart.Body.Multipart[0]
	if textPart.Name != "comment" || textPart.Value != "hello" || textPart.ContentType != "text/plain" {
		t.Errorf("text multipart part = %+v", textPart)
	}
	if textPart.FilePath != "{{notDefined}}" {
		t.Errorf("unused text part file path was resolved: %+v", textPart)
	}
	filePart := multipart.Body.Multipart[1]
	if filePart.FilePath != "avatar.png" || filePart.ContentType != "text/plain" {
		t.Errorf("file multipart part = %+v", filePart)
	}
	if filePart.Value != "{{notDefined}}" {
		t.Errorf("unused file part value was resolved: %+v", filePart)
	}
	if multipart.Body.Multipart[2].Name != "{{notDefined}}" {
		t.Errorf("disabled multipart part was resolved: %+v", multipart.Body.Multipart[2])
	}

	binary, err := app.resolveRequest(workspace.Request{
		URL:  "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyBinary, FilePath: "{{partFile}}"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if binary.Body.FilePath != "avatar.png" {
		t.Errorf("binary file path = %q", binary.Body.FilePath)
	}
}

func TestResolveRequestMissingVariables(t *testing.T) {
	app, _ := newTestAppWithSecrets(t, newMemorySecrets())
	cases := []struct {
		name string
		spec workspace.Request
		want string
	}{
		{
			name: "URL",
			spec: workspace.Request{URL: "https://{{missing}}/"},
			want: "URL",
		},
		{
			name: "query value",
			spec: workspace.Request{
				URL:         "https://example.com/",
				QueryParams: []workspace.KV{{Enabled: true, Key: "q", Value: "{{missing}}"}},
			},
			want: "查询参数",
		},
		{
			name: "JSON body",
			spec: workspace.Request{
				URL:  "https://example.com/",
				Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"value":"{{missing}}"}`},
			},
			want: "请求体",
		},
		{
			name: "multipart file path",
			spec: workspace.Request{
				URL: "https://example.com/",
				Body: workspace.Body{Mode: workspace.BodyMultipart, Multipart: []workspace.MultipartPart{
					{Enabled: true, Kind: "file", Name: "file", FilePath: "{{missing}}"},
				}},
			},
			want: "Multipart",
		},
		{
			name: "WebSocket subprotocol",
			spec: workspace.Request{
				URL:         "ws://example.com/",
				Subprotocol: "{{missing}}",
			},
			want: "WebSocket 子协议",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := app.resolveRequest(tc.spec)
			if err == nil {
				t.Fatal("request with a missing variable resolved")
			}
			if !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "{{missing}}") {
				t.Fatalf("error = %q, want context %q and the variable name", err, tc.want)
			}
		})
	}

	staging := app.environmentByID(testStagingEnvID)
	addRuntimeEnvironmentVariable(staging, "onlyStaging", "staging-value")
	if _, err := app.resolveRequest(workspace.Request{
		URL: "https://example.com/{{onlyStaging}}",
	}); err == nil {
		t.Fatal("a variable from an inactive environment resolved")
	}
	app.env.Set(testStagingEnvID)
	resolved, err := app.resolveRequest(workspace.Request{
		URL: "https://example.com/{{onlyStaging}}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.URL != "https://example.com/staging-value" {
		t.Fatalf("resolved URL = %q", resolved.URL)
	}
}

func TestResolvedURLPreview(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	env := app.activeEnvironment()
	addRuntimeEnvironmentVariable(env, "host", "localhost:8080")
	tt.Frame()

	if got, missing := app.resolvedURLPreview("https://example.com/api/users"); got != "" || missing {
		t.Fatalf("plain URL preview = %q, %v", got, missing)
	}
	if got, missing := app.resolvedURLPreview("http://{{host}}/api/users"); got != "http://localhost:8080/api/users" || missing {
		t.Fatalf("resolved preview = %q, %v", got, missing)
	}
	if got, missing := app.resolvedURLPreview("http://{{missingHost}}/api/users"); !missing || !strings.Contains(got, "{{missingHost}}") {
		t.Fatalf("undefined preview = %q, %v", got, missing)
	}

	req := app.requests[testLoginID]
	req.url.Set("http://{{host}}/api/users")
	tt.Frame()
	if !tt.HasText("localhost:8080") || !tt.HasText("/api/users") {
		t.Errorf("URL preview not shown for templated URL: %v", tt.Texts())
	}
	req.url.Set("http://{{missingHost}}/api/users")
	tt.Frame()
	if !tt.HasText("{{missingHost}}") {
		t.Errorf("URL preview not shown for undefined variable")
	}
	req.url.Set("https://example.com/api/users")
	tt.Frame()
	if tt.HasText("localhost:8080") {
		t.Errorf("URL preview remained after removing variables")
	}
}

func TestURLVariableRanges(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	env := app.activeEnvironment()
	addRuntimeEnvironmentVariable(env, "host", "localhost:8080")
	addRuntimeEnvironmentVariable(env, "TOKEN", "s3cret")
	// Mark TOKEN as a secret variable.
	for _, variable := range env.variables.Get() {
		if variable.name.Get() == "TOKEN" {
			variable.secret.Set(true)
		}
	}
	tt.Frame()

	raw := "http://{{host}}/{{missing}}/{{TOKEN}}"
	ranges := app.urlVariableRanges(raw)
	if len(ranges) != 3 {
		t.Fatalf("ranges = %d, want 3", len(ranges))
	}
	wantSpans := [][2]int{{7, 15}, {16, 27}, {28, 37}}
	for i, r := range ranges {
		if r.Start != wantSpans[i][0] || r.End != wantSpans[i][1] {
			t.Errorf("range %d = [%d,%d), want %v", i, r.Start, r.End, wantSpans[i])
		}
	}
	if ranges[0].Color != s.Palette.Text || ranges[1].Color != s.Palette.Danger || ranges[2].Color != accentStrong {
		t.Errorf("unexpected state colors: %v, %v, %v", ranges[0].Color, ranges[1].Color, ranges[2].Color)
	}
	if ranges[2].BorderWidth <= 0 {
		t.Errorf("secret range missing border: %+v", ranges[2])
	}

	segs := app.urlPreviewSegments("http://{{host}}/api/{{TOKEN}}/{{missing}}")
	if len(segs) != 1 || !segs[0].Undefined || !strings.Contains(segs[0].Text, "{{missing}}") {
		t.Fatalf("undefined preview segments = %+v", segs)
	}
	segs = app.urlPreviewSegments("http://{{host}}/api/{{TOKEN}}")
	var got strings.Builder
	for _, seg := range segs {
		got.WriteString(seg.Text)
	}
	if got.String() != "http://localhost:8080/api/••••" {
		t.Errorf("masked preview = %q", got.String())
	}
	foundSecret := false
	for _, seg := range segs {
		if seg.Secret && seg.Text == "••••" {
			foundSecret = true
		}
	}
	if !foundSecret {
		t.Errorf("masked secret segment missing: %+v", segs)
	}
}

func TestCopyResolvedURLButton(t *testing.T) {
	var clipboard string
	app, err := New(Options{
		DataDir: writeTestWorkspace(t, testWorkspaceData()),
		Secrets: newMemorySecrets(),
		WriteClipboard: func(text string) error {
			clipboard = text
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	openInitialTabs(app)
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	env := app.activeEnvironment()
	addRuntimeEnvironmentVariable(env, "host", "localhost:8080")
	addRuntimeEnvironmentVariable(env, "TOKEN", "s3cret")
	req := app.requests[testLoginID]
	req.url.Set("http://{{host}}/api/{{TOKEN}}")
	tt.Frame()
	if err := tt.Click("复制实际 URL"); err != nil {
		t.Fatal(err)
	}
	if clipboard != "http://localhost:8080/api/s3cret" {
		t.Errorf("copied URL = %q, want full resolved value including secret", clipboard)
	}
	req.url.Set("http://{{missingHost}}/api")
	tt.Frame()
	if err := tt.Click("复制实际 URL"); err == nil {
		t.Error("copy button should be hidden when a variable is undefined")
	}
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
}
