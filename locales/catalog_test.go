package locales

import (
	"encoding/json"
	"strings"
	"testing"
)

func readCatalog(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, err := files.ReadFile(name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCatalogsMatchKeysAndParse(t *testing.T) {
	zh := readCatalog(t, "zh-Hans")
	en := readCatalog(t, "en")
	if got := Catalog.Languages(); len(got) < 2 {
		t.Fatalf("languages = %v", got)
	}
	for key := range zh {
		if strings.HasPrefix(key, "@") {
			continue
		}
		if _, ok := en[key]; !ok {
			t.Errorf("en missing key %q", key)
			continue
		}
		for _, lang := range []string{"zh-Hans", "en"} {
			if _, _, ok := Catalog.Message(lang, key); !ok {
				t.Errorf("%s message %q does not parse", lang, key)
			}
		}
	}
	for key := range en {
		if strings.HasPrefix(key, "@") {
			continue
		}
		if _, ok := zh[key]; !ok {
			t.Errorf("zh-Hans missing key %q", key)
		}
	}
}

func TestCatalogFormatsKeyMessages(t *testing.T) {
	cases := []struct {
		key    string
		args   map[string]any
		zh, en string
	}{
		{"msg0001", nil, "保存文件", "Save file"},
		{"msg0218", map[string]any{"p0": "URL", "p1": "missing"}, "URL中使用了未定义的环境变量 {{missing}}", "URL uses an undefined environment variable {{missing}}"},
		{"msg0401", map[string]any{"p0": "请求 MyReq", "p1": "basic"}, `请求 MyReq 的认证类型 "basic" 暂不支持，已忽略`, `Auth type "basic" in 请求 MyReq is unsupported and was ignored`},
		{"msg0393", nil, "文件顶层是数组而不是 {info, item}，已自动按集合处理", "The file root is an array instead of {info, item}; treated as a collection"},
	}
	for _, tc := range cases {
		if got := Catalog.Format("zh-Hans", tc.key, tc.args); got != tc.zh {
			t.Errorf("zh %s = %q, want %q", tc.key, got, tc.zh)
		}
		if got := Catalog.Format("en", tc.key, tc.args); got != tc.en {
			t.Errorf("en %s = %q, want %q", tc.key, got, tc.en)
		}
	}
}
