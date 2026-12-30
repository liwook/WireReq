// Package i18n is a thin adapter between WireReq's persisted language
// preference and MyGo's catalog locale system.
package i18n

import (
	"sync/atomic"

	"github.com/egoist/mygo"
	mygoi18n "github.com/egoist/mygo/i18n"
)

// Language identifies a UI language stored in workspace preferences.
type Language string

const (
	Chinese Language = "zh-CN"
	English Language = "en-US"
)

var current atomic.Value

func init() {
	current.Store(Chinese)
	// WireReq chooses its language explicitly from the persisted preference.
	// Keep catalog lookups on that chosen language even before the native
	// event loop applies mygo.App.SetLocale (headless tests, startup), while
	// SetLanguage still calls mygo.App.SetLocale so native controls and UI
	// bindings follow the change.
	mygoi18n.SetLocaleFunc(func() string { return ToTag(Current()) })
}

// Current returns the language last applied by SetLanguage.
func Current() Language {
	lang, _ := current.Load().(Language)
	return lang
}

// SetLanguage applies the persisted preference to MyGo's locale, which drives
// the generated catalogs and native UI bindings.
func SetLanguage(lang Language) {
	current.Store(lang)
	mygo.App.SetLanguages("zh-Hans", "en")
	mygo.App.SetLocale(ToTag(lang))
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

// ToTag maps a persisted language to the BCP 47 tag of the MyGo catalogs.
func ToTag(lang Language) string {
	if lang == English {
		return "en"
	}
	return "zh-Hans"
}

// Wrap returns an error with a localized message while keeping err in the
// chain so errors.Is and errors.As still match.
func Wrap(err error, message string) error {
	return &wrappedError{msg: message, err: err}
}

type wrappedError struct {
	msg string
	err error
}

func (e *wrappedError) Error() string { return e.msg }
func (e *wrappedError) Unwrap() error { return e.err }
