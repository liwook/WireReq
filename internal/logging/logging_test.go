package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewWritesLogFile(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closer.Close() })

	logger.Warn("test warning", "count", 2)
	data, err := os.ReadFile(filepath.Join(dir, logFileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"level=WARN", "msg=\"test warning\"", "count=2"} {
		if !strings.Contains(text, want) {
			t.Errorf("log does not contain %q: %s", want, text)
		}
	}
}

func TestNewRejectsEmptyDirectory(t *testing.T) {
	if _, _, err := New(""); err == nil {
		t.Fatal("New accepted an empty directory")
	}
}

func TestSafeURL(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "secrets removed",
			in:   "https://user:pass@api.example.com:8443/v1/items?token=abc#frag",
			want: "https://api.example.com:8443/v1/items",
		},
		{
			name: "empty path",
			in:   "http://example.com?token=abc",
			want: "http://example.com",
		},
		{
			name: "relative URL",
			in:   "{{baseUrl}}/v1/login?token=abc",
			want: "",
		},
		{
			name: "invalid URL",
			in:   "http://[::1?token=abc",
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SafeURL(tc.in); got != tc.want {
				t.Errorf("SafeURL(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSafeHost(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "host and port",
			in:   "https://user:pass@api.example.com:8443/v1?token=abc#frag",
			want: "api.example.com:8443",
		},
		{name: "host only", in: "http://example.com/path", want: "example.com"},
		{name: "relative URL", in: "{{baseUrl}}/v1", want: ""},
		{name: "invalid URL", in: "http://[::1", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SafeHost(tc.in); got != tc.want {
				t.Errorf("SafeHost(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestDiscard(t *testing.T) {
	logger := Discard()
	if logger == nil {
		t.Fatal("Discard returned nil")
	}
	logger.Error("discarded", "token", "secret")
}

func TestRotation(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	chunk := strings.Repeat("x", 700<<10)
	logger.Error("filler", "payload", chunk)
	logger.Error("second write", "payload", chunk)
	if err := closer.Close(); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "wirereq-*.log"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no rotated log file was created")
	}
}
