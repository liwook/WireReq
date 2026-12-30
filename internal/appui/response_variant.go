package appui

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

func canSaveCurrentResponse(req *request) bool {
	if req == nil {
		return false
	}
	state := responseState(req)
	return state.view == responseLiveView && state.live != nil && !state.live.binary
}

func variantSaveHint(req *request) string {
	state := responseState(req)
	switch state.view {
	case responseLiveView:
		if state.live != nil && state.live.binary {
			return locales.Msg0323()
		}
		return locales.Msg0324()
	case responseLoadingView:
		return locales.Msg0325()
	case responseSavedView:
		if state.canShowLive {
			return locales.Msg0326()
		}
		return locales.Msg0327()
	default:
		return locales.Msg0327()
	}
}

func nextVariantName(req *request, status int) string {
	base := statusLabel(status)
	used := make(map[string]bool)
	for _, variant := range req.variants.Peek() {
		used[variant.name] = true
	}
	if !used[base] {
		return base
	}
	for n := 2; ; n++ {
		name := fmt.Sprintf("%s (%d)", base, n)
		if !used[name] {
			return name
		}
	}
}

func (a *App) saveCurrentResponse(req *request) {
	if req == nil || (!req.ephemeral && a.requests[req.id] != req) {
		return
	}
	if responseState(req).view != responseLiveView {
		return
	}
	live := req.live.Peek()
	if live == nil || live.binary {
		return
	}
	model := live.toWorkspace()
	model.ID = workspace.NewID("variant")
	model.Name = nextVariantName(req, live.status)
	model.SavedAt = time.Now()
	saved := newResponseVariant(model)

	variants := append([]*responseVariant(nil), req.variants.Peek()...)
	variants = append(variants, saved)
	req.variants.Set(variants)
	req.selected.Set(saved)
	req.showLive.Set(false)
}

const asyncFormatThresholdBytes = 500 << 10 // 500 KB

type responseVariant struct {
	id          string
	name        string
	status      int
	statusText  string
	duration    int
	size        int
	contentType string
	headers     []workspace.KV
	body        string
	finalURL    string
	redirects   []string
	binary      bool
	truncated   bool
	savedAt     time.Time
	live        bool
	ed          *editor.State
	variantFormatState
	variantImageState
}

// variantFormatState is the lazy formatting state of a response body.
type variantFormatState struct {
	canFormatJSON   bool
	jsonFormatted   *ui.Signal[bool]
	formatKind      *ui.Signal[string]
	formatBusy      *ui.Signal[bool]
	formattedEd     *editor.State
	formatTried     bool
	formatKindCache string
	asyncLaunched   map[string]bool
}

// variantImageState is the image preview and hex fallback state.
type variantImageState struct {
	canPreviewImage bool
	showHex         *ui.Signal[bool]
	imageSource     ui.ImageSource
	imageErr        error
	imageTried      bool
	imageWarned     bool
}

func newResponseVariant(v workspace.ResponseVariant) *responseVariant {
	binary := isBinaryResponse(v.ContentType, v.Body)
	var ed *editor.State
	if !binary {
		buf := editor.NewBuffer(v.Body)
		if lang := languageForContentType(v.ContentType); lang != nil {
			buf.SetLanguage(lang)
		}
		ed = &editor.State{
			Buffer:       buf,
			Font:         editor.Font{Size: editorFontSize()},
			ReadOnly:     true,
			SoftWrap:     true,
			Label:        locales.Msg0211(),
			NoActiveLine: true,
		}
	}
	size := v.Size
	if size == 0 {
		size = len(v.Body)
	}
	return &responseVariant{
		id:          v.ID,
		name:        v.Name,
		status:      v.Status,
		duration:    v.DurationMS,
		size:        size,
		contentType: v.ContentType,
		headers:     append([]workspace.KV(nil), v.Headers...),
		body:        v.Body,
		finalURL:    v.FinalURL,
		redirects:   append([]string(nil), v.Redirects...),
		binary:      binary,
		truncated:   v.Truncated,
		savedAt:     v.SavedAt,
		ed:          ed,
		variantFormatState: variantFormatState{
			canFormatJSON: isJSONResponse(v.ContentType, v.Body),
			jsonFormatted: ui.NewSignal(true),
			formatKind:    ui.NewSignal("auto"),
			formatBusy:    ui.NewSignal(false),
		},
		variantImageState: variantImageState{
			canPreviewImage: isImageResponse(v.ContentType),
			showHex:         ui.NewSignal(false),
		},
	}
}

func (v *responseVariant) toWorkspace() workspace.ResponseVariant {
	return workspace.ResponseVariant{
		ID:          v.id,
		Name:        v.name,
		Status:      v.status,
		DurationMS:  v.duration,
		Size:        v.size,
		Truncated:   v.truncated,
		ContentType: v.contentType,
		Headers:     append([]workspace.KV(nil), v.headers...),
		Body:        v.body,
		FinalURL:    v.finalURL,
		Redirects:   append([]string(nil), v.redirects...),
		SavedAt:     v.savedAt,
	}
}

func responseHeaderKV(headers http.Header) []workspace.KV {
	out := make([]workspace.KV, 0, len(headers))
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range headers[key] {
			out = append(out, workspace.KV{Enabled: true, Key: key, Value: value})
		}
	}
	return out
}

func newStreamResponseVariant(id string, status int, contentType, finalURL string, headers []workspace.KV) *responseVariant {
	buf := editor.NewBuffer("")
	if lang := languageForContentType(contentType); lang != nil {
		buf.SetLanguage(lang)
	}
	return &responseVariant{
		id:          id,
		status:      status,
		contentType: contentType,
		headers:     headers,
		finalURL:    finalURL,
		live:        true,
		variantFormatState: variantFormatState{
			jsonFormatted: ui.NewSignal(true),
			formatKind:    ui.NewSignal("auto"),
			formatBusy:    ui.NewSignal(false),
		},
		variantImageState: variantImageState{
			showHex: ui.NewSignal(false),
		},
		ed: &editor.State{
			Buffer:       buf,
			Font:         editor.Font{Size: editorFontSize()},
			ReadOnly:     true,
			SoftWrap:     true,
			Label:        locales.Msg0211(),
			NoActiveLine: true,
		},
	}
}

func (v *responseVariant) appendBody(text string) {
	if v == nil || v.ed == nil || v.ed.Buffer == nil {
		return
	}
	v.ed.Buffer.Edit(editor.Edit{Start: v.ed.Buffer.Len(), Text: text})
}

// effectiveFormat resolves "auto" to a concrete kind from the content type.
func (v *responseVariant) effectiveFormat() string {
	kind := "text"
	if v.formatKind != nil {
		kind = v.formatKind.Peek()
	}
	if kind != "auto" {
		return kind
	}
	ct := strings.ToLower(v.contentType)
	switch {
	case strings.Contains(ct, "json"):
		return "json"
	case strings.Contains(ct, "html"):
		return "html"
	default:
		return "text"
	}
}

// formattedEditor returns the editor to display. Formatting is lazy: the
// first call for a kind formats synchronously for small bodies and starts a
// background job for large ones, showing the raw body until it is done.
func (v *responseVariant) formattedEditor(formatted bool) *editor.State {
	if v == nil || v.ed == nil || !formatted {
		return v.ed
	}
	kind := v.effectiveFormat()
	if kind == "text" {
		return v.ed
	}
	if v.formatTried && v.formatKindCache == kind && v.formattedEd != nil {
		return v.formattedEd
	}
	if !v.formatTried || v.formatKindCache != kind {
		v.formatTried = true
		v.formatKindCache = kind
		v.formattedEd = nil
		if len(v.body) > asyncFormatThresholdBytes {
			// The UI layer marks the busy state and starts the background job
			// from an effect; writing a signal here would be a view-body write.
		} else if formatted, ok := formatBodyByKind(v.body, kind); ok {
			v.formattedEd = newFormattedEditor(formatted, kind)
		}
	}
	if v.formattedEd != nil {
		return v.formattedEd
	}
	return v.ed
}

// setFormattedEditor applies a background formatting result. Call on the UI
// thread. It ignores results for a kind that is no longer selected.
func (v *responseVariant) setFormattedEditor(body, kind string, ok bool) {
	if v == nil {
		return
	}
	if ok && v.effectiveFormat() == kind {
		v.formattedEd = newFormattedEditor(body, kind)
		v.formatKindCache = kind
		v.formatTried = true
	}
	if v.formatBusy != nil {
		v.formatBusy.Set(false)
	}
}

func newFormattedEditor(body, kind string) *editor.State {
	buf := editor.NewBuffer(body)
	switch kind {
	case "json":
		buf.SetLanguage(editor.LanguageNamed("JSON"))
	case "html":
		buf.SetLanguage(editor.LanguageNamed("HTML"))
	}
	return &editor.State{Buffer: buf, Font: editor.Font{Size: editorFontSize()}, ReadOnly: true, SoftWrap: true, Label: locales.Msg0211(), NoActiveLine: true}
}

func languageForContentType(contentType string) *editor.Language {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "json"):
		return editor.LanguageNamed("JSON")
	case strings.Contains(ct, "xml"):
		return editor.LanguageNamed("XML")
	case strings.Contains(ct, "html"):
		return editor.LanguageNamed("HTML")
	}
	return nil
}
