package i18n

import "testing"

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

func TestTTranslatesAndFallsBack(t *testing.T) {
	if got := T(English, "保存文件"); got != "Save file" {
		t.Errorf("English translation = %q", got)
	}
	if got := T(Chinese, "保存文件"); got != "保存文件" {
		t.Errorf("Chinese source = %q", got)
	}
	if got := T(English, "not in catalog"); got != "not in catalog" {
		t.Errorf("missing key fallback = %q", got)
	}
}

func TestTFormatsArguments(t *testing.T) {
	got := T(English, "删除环境“%s”？", "dev")
	if got != "Delete environment \"dev\"?" {
		t.Errorf("formatted translation = %q", got)
	}
}

func TestLFollowsCurrentLanguage(t *testing.T) {
	old, _ := current.Load().(Language)
	t.Cleanup(func() { SetLanguage(old) })

	label := L("保存文件")
	SetLanguage(Chinese)
	if got := label(); got != "保存文件" {
		t.Errorf("Chinese label = %q", got)
	}
	SetLanguage(English)
	if got := label(); got != "Save file" {
		t.Errorf("English label = %q", got)
	}
}
