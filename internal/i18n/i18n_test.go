package i18n

import (
	"errors"
	"testing"
)

func TestParseLanguage(t *testing.T) {
	tests := []struct {
		in   string
		want Language
	}{
		{"", Chinese},
		{"zh-CN", Chinese},
		{"en-US", English},
		{"fr-FR", Chinese},
	}
	for _, tt := range tests {
		if got := ParseLanguage(tt.in); got != tt.want {
			t.Errorf("ParseLanguage(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestToTag(t *testing.T) {
	if got := ToTag(Chinese); got != "zh-Hans" {
		t.Errorf("ToTag(Chinese) = %q", got)
	}
	if got := ToTag(English); got != "en" {
		t.Errorf("ToTag(English) = %q", got)
	}
}

func TestWrapKeepsErrorChain(t *testing.T) {
	sentinel := errors.New("boom")
	wrapped := Wrap(sentinel, "本地化消息")
	if wrapped.Error() != "本地化消息" || !errors.Is(wrapped, sentinel) {
		t.Fatalf("wrapped = %q, errors.Is = %v", wrapped.Error(), errors.Is(wrapped, sentinel))
	}
}
