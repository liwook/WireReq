package i18n

import (
	"regexp"
	"slices"
	"strconv"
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

var fmtVerb = regexp.MustCompile(`%(\[(\d+)\])?([a-zA-Z%])`)

// placeholderKinds returns the verb of each positional argument, in argument
// order, honoring fmt's explicit [n] indexing.
func placeholderKinds(s string) []string {
	matches := fmtVerb.FindAllStringSubmatch(s, -1)
	kinds := make([]string, 0, len(matches))
	next := 1
	for _, m := range matches {
		if m[3] == "%" {
			continue
		}
		idx := next
		if m[2] != "" {
			n, err := strconv.Atoi(m[2])
			if err != nil {
				continue
			}
			idx = n
		}
		next = idx + 1
		for len(kinds) < idx {
			kinds = append(kinds, "")
		}
		kinds[idx-1] = m[3]
	}
	return kinds
}

func TestCatalogPlaceholdersMatchSource(t *testing.T) {
	for key, translation := range en {
		want, got := placeholderKinds(key), placeholderKinds(translation)
		if !slices.Equal(want, got) {
			t.Errorf("%q: English placeholders %v do not match source %v", key, got, want)
		}
	}
}

func TestTFormatsPostmanWarnings(t *testing.T) {
	tests := []struct {
		key  string
		args []any
		want string
	}{
		{
			"%s 的认证类型 %q 暂不支持，已忽略",
			[]any{"请求 MyReq", "basic"},
			`Auth type "basic" in 请求 MyReq is unsupported and was ignored`,
		},
		{
			"请求 %q 的第 %d 个%s字段格式异常，已跳过",
			[]any{"MyReq", 2, "查询"},
			`Field 2 (查询) in request "MyReq" is malformed; skipped`,
		},
		{
			"请求 %q 的第 %d 个%s字段 %q 的值是数组，已自动取第一项",
			[]any{"MyReq", 2, "查询", "token"},
			`The value of 查询 field "token" at index 2 in request "MyReq" is an array; used the first item`,
		},
		{
			"请求 %q 的第 %d 个 header %q 的值是数组，已自动取第一项",
			[]any{"MyReq", 2, "Authorization"},
			`Header "Authorization" at index 2 in request "MyReq" has an array value; used the first item`,
		},
		{
			"请求 %q 的第 %d 个 multipart 字段格式异常，已跳过",
			[]any{"MyReq", 2},
			`Multipart field 2 in request "MyReq" is malformed; skipped`,
		},
		{
			"请求 %q 的第 %d 个响应示例格式异常，已跳过",
			[]any{"MyReq", 2},
			`Response example 2 in request "MyReq" is malformed; skipped`,
		},
	}
	for _, tt := range tests {
		if got := T(English, tt.key, tt.args...); got != tt.want {
			t.Errorf("T(English, %q, %v) = %q, want %q", tt.key, tt.args, got, tt.want)
		}
	}
}
