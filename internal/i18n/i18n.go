package i18n

import (
	"fmt"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

// Language identifies a UI language.
type Language string

const (
	Chinese Language = "zh-CN"
	English Language = "en-US"
)

// Current is the process-wide UI language signal used by live text bindings.
// App keeps it in sync with the persisted preference.
var Current = ui.NewSignal(Language(Chinese))

var current atomic.Value

func init() {
	current.Store(Language(Chinese))
}

// SetLanguage updates both the signal and the plain value used by APIs that
// need a string immediately.
func SetLanguage(lang Language) {
	Current.Set(lang)
	current.Store(lang)
}

// ParseLanguage normalizes a persisted value, falling back to Chinese.
func ParseLanguage(value string) Language {
	switch Language(value) {
	case English:
		return English
	case Chinese:
		return Chinese
	default:
		return Chinese
	}
}

// S translates text into the current language. It is for APIs that require a
// plain string, such as accessibility labels and tooltips.
func S(text string, args ...any) string {
	lang, _ := current.Load().(Language)
	return T(lang, text, args...)
}

// L returns a live binding for text, for MyGo APIs that accept func() string.
func L(text string, args ...any) func() string {
	return func() string { return T(Current.Get(), text, args...) }
}

// T translates text into lang. Unknown keys stay in their source form so a
// missing catalog entry never hides information.
func T(lang Language, text string, args ...any) string {
	out := text
	if lang == English {
		if translated, ok := en[text]; ok {
			out = translated
		}
	}
	if len(args) == 0 {
		return out
	}
	return fmt.Sprintf(out, args...)
}
