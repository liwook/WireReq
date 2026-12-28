package appui

import (
	"context"
	"errors"
	"fmt"
	"github.com/liwook/WireReq/locales"
	"io/fs"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/graphql"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/logging"
	"github.com/liwook/WireReq/internal/workspace"
)

// sendSpec prepares a request for the HTTP engine with credentials and
// {{variable}} references resolved from the active environment.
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
