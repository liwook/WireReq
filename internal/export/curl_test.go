package export

import (
	"strings"
	"testing"
)

func TestCURLExport(t *testing.T) {
	result, err := CURL(postmanTestTree(), "示例项目")
	if err != nil {
		t.Fatal(err)
	}
	if result.Exported != 1 || result.SkippedWS != 1 {
		t.Fatalf("summary = %+v", result)
	}
	text := string(result.Data)
	for _, want := range []string{
		"curl -g -X 'POST'",
		"https://api.example.com/v1/login?from=app",
		"Authorization: Bearer {{token}}",
		`--data-raw '{"user":"demo"}'`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("cURL output missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"auth/req_1/token", "wss://api.example.com/ws"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("cURL output leaked %q", unwanted)
		}
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("it's ok"); got != `'it'\''s ok'` {
		t.Errorf("shellQuote = %q", got)
	}
}

func TestEncodeQueryKeepsPlaceholders(t *testing.T) {
	if got := encodeQuery("{{token}}"); got != "{{token}}" {
		t.Errorf("encodeQuery = %q", got)
	}
	if got := encodeQuery("a b"); got != "a+b" {
		t.Errorf("encodeQuery = %q", got)
	}
}
