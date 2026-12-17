package appui

import (
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func TestFormatJSONBody(t *testing.T) {
	in := `{"a":1,"b":[true]}`
	want := "{\n  \"a\": 1,\n  \"b\": [\n    true\n  ]\n}"
	got, ok := formatJSONBody(in)
	if !ok {
		t.Fatal("formatJSONBody rejected valid JSON")
	}
	if got != want {
		t.Errorf("formatted JSON = %q, want %q", got, want)
	}
	if _, ok := formatJSONBody("{bad"); ok {
		t.Error("formatJSONBody accepted invalid JSON")
	}
}

func TestIsImageResponse(t *testing.T) {
	cases := []struct {
		contentType string
		want        bool
	}{
		{"image/png", true},
		{"image/jpeg; charset=binary", true},
		{"image/svg+xml", true},
		{"application/json", false},
		{"text/html", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isImageResponse(tc.contentType); got != tc.want {
			t.Errorf("isImageResponse(%q) = %v, want %v", tc.contentType, got, tc.want)
		}
	}
}

func TestIsJSONResponse(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		body        string
		want        bool
	}{
		{name: "json content type", contentType: "application/json; charset=utf-8", body: "{}", want: true},
		{name: "vendor json content type", contentType: "application/vnd.api+json", body: `{"a":1}`, want: true},
		{name: "json body without content type", contentType: "text/plain", body: `{"a":1}`, want: true},
		{name: "invalid json body", contentType: "text/plain", body: `{"a":`, want: false},
		{name: "text response", contentType: "text/plain", body: "hello", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isJSONResponse(tc.contentType, tc.body); got != tc.want {
				t.Errorf("isJSONResponse = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVariantDisplayAvoidsDuplicateStatus(t *testing.T) {
	cases := []struct {
		name   string
		status int
		raw    string
		label  string
		note   string
	}{
		{name: "status name", status: 200, raw: "200 OK", label: "200 OK", note: ""},
		{name: "numbered status name", status: 200, raw: "200 OK (2)", label: "200 OK (2)", note: "(2)"},
		{name: "custom name", status: 200, raw: "成功", label: "成功", note: "成功"},
		{name: "empty name", status: 201, raw: "", label: "201 Created", note: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := &responseVariant{status: tc.status, name: tc.raw}
			if got := variantDisplayName(v); got != tc.label {
				t.Errorf("variantDisplayName = %q, want %q", got, tc.label)
			}
			if got := variantNameNote(v); got != tc.note {
				t.Errorf("variantNameNote = %q, want %q", got, tc.note)
			}
		})
	}
}

func TestResponseMetaTextOmitsUnknownContentType(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		want        string
	}{
		{name: "empty", contentType: "", want: "10 ms · 128 B"},
		{name: "blank", contentType: "   ", want: "10 ms · 128 B"},
		{name: "json", contentType: "application/json", want: "10 ms · 128 B · JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := responseMetaText(tc.contentType, "10 ms", "128 B"); got != tc.want {
				t.Errorf("responseMetaText = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResponseFormatSelector(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	variant := newResponseVariant(workspace.ResponseVariant{
		ID: "fmt", Name: "格式测试", Status: 200, ContentType: "application/json",
		Body: `{"a":1}`,
	})
	login.showLive.Set(false)
	login.selected.Set(variant)
	tt.Frame()

	if err := tt.Click("响应格式"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("HTML"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := variant.formatKind.Peek(); got != "html" {
		t.Fatalf("format kind = %q, want html", got)
	}

	if err := tt.Click("响应格式"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("显示原文"); err != nil {
		t.Fatal(err)
	}
	if variant.jsonFormatted.Peek() {
		t.Fatal("raw view was not selected")
	}
}

func TestJSONFormatToggleUI(t *testing.T) {
	app, tt := newTestApp(t)
	login := app.requests[testLoginID]
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "compact-json",
		Name:        "紧凑 JSON",
		Status:      200,
		ContentType: "application/json",
		Body:        `{"a":1,"b":[true]}`,
	})
	login.showLive.Set(false)
	login.selected.Set(variant)
	tt.Frame()
	if !variant.canFormatJSON {
		t.Fatal("selected response is not marked as JSON")
	}
	raw := variant.body

	if !variant.jsonFormatted.Get() {
		t.Fatal("formatting should be enabled by default")
	}
	formatted := variant.formattedEditor(true).Buffer.String()
	if formatted == raw {
		t.Error("formatted editor still shows the raw body")
	}
	if variant.body != raw {
		t.Errorf("formatting changed the raw body: %q", variant.body)
	}

	if err := tt.Click("复制响应正文"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != raw {
		t.Errorf("clipboard after formatting = %q, want raw body %q", got, raw)
	}
}
