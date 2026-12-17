package appui

import (
	"strings"
	"testing"
)

func TestFormatBodyByKind(t *testing.T) {
	jsonBody := `{"a":1,"b":[2,3]}`
	got, ok := formatBodyByKind(jsonBody, "json")
	if !ok || !strings.Contains(got, "\n") || !strings.Contains(got, `"a": 1`) {
		t.Fatalf("json formatting = %q, ok=%v", got, ok)
	}

	htmlBody := `<html><body><p>hi</p></body></html>`
	got, ok = formatBodyByKind(htmlBody, "html")
	if !ok || !strings.Contains(got, "\n  <body>") || !strings.Contains(got, "<p>") || !strings.Contains(got, "hi") {
		t.Fatalf("html formatting = %q, ok=%v", got, ok)
	}

	text := "line1\nline2"
	got, ok = formatBodyByKind(text, "text")
	if !ok || got != text {
		t.Fatalf("text formatting = %q, ok=%v", got, ok)
	}

	if _, ok := formatBodyByKind(jsonBody, "auto"); ok {
		t.Fatal("auto must be resolved before formatting")
	}
}

func TestFormatHTMLMalformedFallsBack(t *testing.T) {
	if _, ok := formatBodyByKind("just plain text", "html"); ok {
		t.Fatal("plain text should not be reported as formatted HTML")
	}
}
