package appui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/graphql"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/logging"
	"github.com/liwook/WireReq/internal/resolve"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

func (a *App) sendSpec(req *request) (workspace.Request, error) {
	if strings.TrimSpace(req.url.Peek()) == "" {
		return workspace.Request{}, errors.New(locales.Msg0235())
	}
	auth, err := req.resolvedAuth()
	if err != nil {
		return workspace.Request{}, err
	}
	spec := req.toWorkspace()
	spec.Auth = auth
	resolved, err := a.resolveRequest(spec)
	if err != nil {
		return workspace.Request{}, err
	}
	return resolved, nil
}

func (r *request) resolvedAuth() (workspace.Auth, error) {
	switch r.authType.Peek() {
	case "", authNone:
		return workspace.Auth{Type: workspace.AuthNone}, nil
	case authBearer:
		token := r.authToken.Peek()
		if strings.TrimSpace(token) == "" {
			return workspace.Auth{}, errors.New(locales.Msg0236())
		}
		return workspace.Auth{
			Type:  workspace.AuthBearer,
			Token: workspace.SensitiveValue{Value: token},
		}, nil
	case authBasic:
		username := r.authUsername.Peek()
		if strings.TrimSpace(username) == "" {
			return workspace.Auth{}, errors.New(locales.Msg0237())
		}
		return workspace.Auth{
			Type:     workspace.AuthBasic,
			Username: username,
			Password: workspace.SensitiveValue{Value: r.authPassword.Peek()},
		}, nil
	case authAPIKey:
		name := strings.TrimSpace(r.authAPIKeyName.Peek())
		if name == "" {
			return workspace.Auth{}, errors.New(locales.Msg0238())
		}
		value := r.authAPIKeyValue.Peek()
		if strings.TrimSpace(value) == "" {
			return workspace.Auth{}, errors.New(locales.Msg0239())
		}
		return workspace.Auth{
			Type:        workspace.AuthAPIKey,
			APIKeyName:  name,
			APIKeyValue: workspace.SensitiveValue{Value: value},
			APIKeyIn:    apiKeyLocationToWorkspace(r.authAPIKeyIn.Peek()),
		}, nil
	default:
		return workspace.Auth{}, fmt.Errorf("%s", locales.Msg0240(r.authType.Peek()))
	}
}

// sendRequest sends the request off the UI thread. It must be called from a
// UI handler, which supplies the window context used to post the result back.
func (a *App) sendRequest(req *request) {
	if req.sending.Peek() {
		return
	}
	spec, err := a.sendSpec(req)
	req.showLive.Set(true)
	if err != nil {
		a.logger.Warn("prepare request failed",
			"requestID", req.id,
			"url", logging.SafeURL(req.url.Peek()),
			"err", err,
		)
		req.live.Set(nil)
		req.sendErr.Set(err.Error())
		req.sending.Set(false)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	req.sendSeq++
	seq := req.sendSeq
	req.cancel = cancel
	req.sending.Set(true)
	req.sendErr.Set("")
	req.live.Set(nil)
	c := ui.Current()
	snapshot := historySnapshot{
		requestID: req.id,
		name:      req.name.Peek(),
		method:    spec.Method,
		url:       req.url.Peek(),
		at:        time.Now(),
	}
	go func() {
		var (
			streamed     *responseVariant
			pendingBytes int
			lastPost     time.Time
		)
		resp, err := a.httpClient.DoStream(
			ctx,
			spec,
			func(meta httpengine.StreamMeta) {
				streamed = newStreamResponseVariant(
					fmt.Sprintf("live-%d", seq),
					meta.StatusCode,
					meta.Headers.Get("Content-Type"),
					meta.FinalURL,
					responseHeaderKV(meta.Headers),
				)
				live := streamed
				c.Post(func() {
					if req.sendSeq != seq {
						return
					}
					req.live.Set(live)
					req.sendErr.Set("")
					req.showLive.Set(true)
				})
			},
			func(chunk []byte) error {
				if streamed == nil {
					return nil
				}
				streamed.appendBody(string(chunk))
				pendingBytes += len(chunk)
				now := time.Now()
				if pendingBytes >= 32<<10 || now.Sub(lastPost) >= 50*time.Millisecond {
					pendingBytes = 0
					lastPost = now
					c.Post(func() {})
				}
				return nil
			},
		)
		cancel()
		c.Post(func() {
			if req.sendSeq != seq {
				return
			}
			req.cancel = nil
			req.sending.Set(false)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					a.logger.Error("send request failed",
						"requestID", req.id,
						"method", spec.Method,
						"url", logging.SafeURL(spec.URL),
						"err", err,
					)
				}
				req.live.Set(nil)
				req.sendErr.Set(formatSendError(err))
				req.showLive.Set(true)
				return
			}
			req.live.Set(newLiveResponse(resp, seq))
			req.sendErr.Set("")
			req.showLive.Set(true)
			a.recordHistory(snapshot, resp)
		})
	}()
}

// cancelRequest stops the in-flight request and makes its late result stale.
func (a *App) cancelRequest(req *request) {
	if !req.sending.Peek() {
		return
	}
	req.sendSeq++
	req.sending.Set(false)
	if req.cancel != nil {
		req.cancel()
		req.cancel = nil
	}
	req.live.Set(nil)
	req.sendErr.Set(locales.Msg0241())
	req.showLive.Set(true)
}

func newLiveResponse(resp *httpengine.Response, seq int) *responseVariant {
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          fmt.Sprintf("live-%d", seq),
		Status:      resp.StatusCode,
		DurationMS:  int(resp.Duration / time.Millisecond),
		Size:        resp.Size,
		Truncated:   resp.Truncated,
		ContentType: resp.Headers.Get("Content-Type"),
		Headers:     responseHeaderKV(resp.Headers),
		Body:        string(resp.Body),
		FinalURL:    resp.FinalURL,
		Redirects:   append([]string(nil), resp.Redirects...),
	})
	variant.live = true
	return variant
}

func formatSendError(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return locales.Msg0241()
	case errors.Is(err, context.DeadlineExceeded):
		return locales.Msg0242()
	case errors.Is(err, httpengine.ErrMissingPathParam):
		detail := strings.TrimPrefix(err.Error(), "httpengine: missing path parameter: ")
		if detail != err.Error() {
			return locales.Msg0243() + detail
		}
		return locales.Msg0244()
	case errors.Is(err, httpengine.ErrIncompleteAuth):
		return locales.Msg0245()
	case errors.Is(err, httpengine.ErrUnresolvedSecret):
		return locales.Msg0246()
	case errors.Is(err, httpengine.ErrUnsupportedAuth):
		return locales.Msg0247()
	case errors.Is(err, httpengine.ErrUnsupportedBody):
		return locales.Msg0248()
	case errors.Is(err, graphql.ErrEmptyQuery):
		return locales.Msg0516()
	case errors.Is(err, graphql.ErrInvalidVariables):
		return locales.Msg0517()
	case errors.Is(err, fs.ErrNotExist):
		return locales.Msg0249()
	case strings.Contains(err.Error(), "has no file path"):
		return locales.Msg0250()
	default:
		detail := strings.TrimPrefix(err.Error(), "httpengine: ")
		detail = strings.TrimPrefix(detail, "send request: ")
		return locales.Msg0251() + detail
	}
}

var urlVariablePattern = regexp.MustCompile(`\{\{([^{}]+)\}\}`)

// urlVarRef locates one {{variable}} in a URL by rune offsets and classifies
// it against the active environment.
type urlVarRef struct {
	Start, End int
	Name       string
	Defined    bool
	Secret     bool
}

func (a *App) urlVariableRefs(raw string) []urlVarRef {
	vars := map[string]bool{}
	env := a.activeEnvironment()
	if env != nil {
		for _, variable := range env.variables.Get() {
			name := strings.TrimSpace(variable.name.Get())
			if name != "" {
				vars[name] = variable.secret.Get()
			}
		}
	}
	var out []urlVarRef
	for _, loc := range urlVariablePattern.FindAllStringSubmatchIndex(raw, -1) {
		name := strings.TrimSpace(raw[loc[2]:loc[3]])
		secret, defined := vars[name]
		out = append(out, urlVarRef{
			Start:   utf8.RuneCountInString(raw[:loc[0]]),
			End:     utf8.RuneCountInString(raw[:loc[1]]),
			Name:    name,
			Defined: defined,
			Secret:  defined && secret,
		})
	}
	return out
}

// urlVariableRanges styles {{variables}} in the URL input: neutral for
// defined plain variables, accent for secrets, and danger for undefined ones.
func (a *App) urlVariableRanges(raw string) []ui.TextRange {
	var out []ui.TextRange
	for _, ref := range a.urlVariableRefs(raw) {
		r := ui.TextRange{Start: ref.Start, End: ref.End, Radius: 4, PaddingX: 2}
		switch {
		case !ref.Defined:
			r.Color = s.Palette.Danger
			r.Background = s.Palette.Danger.Alpha(0.12)
		case ref.Secret:
			r.Color = accentStrong
			r.Background = accentTint
			r.BorderWidth = 1
			r.BorderColor = accentStrong.Alpha(0.35)
		default:
			r.Color = s.Palette.Text
			r.Background = s.Palette.SurfaceHover
		}
		out = append(out, r)
	}
	return out
}

func (a *App) interpolationVars() map[string]string {
	values := map[string]string{}
	env := a.activeEnvironment()
	if env == nil {
		return values
	}
	for _, variable := range env.variables.Get() {
		name := strings.TrimSpace(variable.name.Get())
		if name == "" {
			continue
		}
		values[name] = variable.value.Get()
	}
	return values
}

func appResolveLabels() resolve.Labels {
	return resolve.Labels{
		URL:          "URL",
		PathParams:   locales.Msg0078(),
		QueryParams:  locales.Msg0077(),
		Headers:      locales.Msg0216(),
		Subprotocol:  locales.Msg0217(),
		AuthUsername: locales.Msg0222(),
		BearerToken:  "Bearer Token",
		AuthPassword: locales.Msg0223(),
		APIKeyName:   locales.Msg0106(),
		APIKeyValue:  locales.Msg0108(),
		Body:         locales.Msg0224(),
		Form:         locales.Msg0206(),
		Multipart:    "Multipart",
		BinaryFile:   locales.Msg0229(),
		GraphQLQuery: locales.Msg0513(),
		GraphQLVars:  locales.Msg0514(),
		GraphQLOp:    locales.Msg0515(),
		RowKey: func(where string, i int) string {
			return locales.Msg0219(where, i+1) + locales.Msg0220()
		},
		RowValue: func(where string, i int) string {
			return locales.Msg0219(where, i+1) + locales.Msg0221()
		},
		PartName: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0226()
		},
		PartContentType: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0227()
		},
		PartFilePath: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0228()
		},
		PartValue: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0221()
		},
	}
}

// resolveRequest is a thin adapter over the pure resolver: it collects
// interpolation values from the active environment, then localizes errors.
func (a *App) resolveRequest(spec workspace.Request) (workspace.Request, error) {
	labels := appResolveLabels()
	resolved, err := resolve.Request(spec, a.interpolationVars(), &labels)
	if err != nil {
		var missing *resolve.UndefinedVariableError
		if errors.As(err, &missing) {
			return workspace.Request{}, errors.New(locales.Msg0218(missing.Where, missing.Name))
		}
		return workspace.Request{}, err
	}
	return resolved, nil
}

type urlPreviewSegment struct {
	Text      string
	Undefined bool
	Secret    bool
}

// urlPreviewSegments expands {{variables}} in raw for display, replacing
// secret values with bullets so they never appear in the preview.
func (a *App) urlPreviewSegments(raw string) []urlPreviewSegment {
	refs := a.urlVariableRefs(raw)
	if len(refs) == 0 {
		return nil
	}
	values := a.interpolationVars()
	runes := []rune(raw)
	out := make([]urlPreviewSegment, 0, len(refs)*2+1)
	prev := 0
	for _, ref := range refs {
		if !ref.Defined {
			return []urlPreviewSegment{{Text: locales.Msg0218("URL", "{{"+ref.Name+"}}"), Undefined: true}}
		}
		if ref.Start > prev {
			out = append(out, urlPreviewSegment{Text: string(runes[prev:ref.Start])})
		}
		if ref.Secret {
			out = append(out, urlPreviewSegment{Text: "••••", Secret: true})
		} else {
			out = append(out, urlPreviewSegment{Text: values[ref.Name]})
		}
		prev = ref.End
	}
	if prev < len(runes) {
		out = append(out, urlPreviewSegment{Text: string(runes[prev:])})
	}
	return out
}

func equalURLPreviewSegments(a, b []urlPreviewSegment) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func urlPreviewKey(segs []urlPreviewSegment) string {
	var b strings.Builder
	for _, seg := range segs {
		switch {
		case seg.Undefined:
			b.WriteByte('!')
		case seg.Secret:
			b.WriteByte('s')
		default:
			b.WriteByte('v')
		}
		b.WriteByte(':')
		b.WriteString(seg.Text)
		b.WriteByte('\x00')
	}
	return b.String()
}

func urlPreviewHasUndefined(segs []urlPreviewSegment) bool {
	for _, seg := range segs {
		if seg.Undefined {
			return true
		}
	}
	return false
}

// resolvedURLPreview expands {{variables}} in raw for the active environment.
// The second return value reports an undefined variable, so the UI can
// highlight the message. Raw URLs without variables return an empty string.
func (a *App) resolvedURLPreview(raw string) (string, bool) {
	if !strings.Contains(raw, "{{") {
		return "", false
	}
	resolved, err := resolve.Request(workspace.Request{URL: raw}, a.interpolationVars(), nil)
	if err == nil {
		return resolved.URL, false
	}
	var missing *resolve.UndefinedVariableError
	if errors.As(err, &missing) {
		return locales.Msg0218("URL", missing.Name), true
	}
	return err.Error(), true
}

// copyResolvedURL copies the full expanded URL, including secret values, to
// the clipboard. It is only called when all variables are defined.
func (a *App) copyResolvedURL(raw string) {
	url, missing := a.resolvedURLPreview(raw)
	if missing || url == "" {
		return
	}
	if err := a.writeClipboard(url); err != nil {
		a.notice.Set(locales.Msg0043() + err.Error())
		return
	}
	a.notice.Set(locales.Msg0512())
}
