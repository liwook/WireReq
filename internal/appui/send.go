package appui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
)

// sendSpec prepares a request for the HTTP engine. Environment variables,
// authentication, and full body modes are added in later milestones.
func (a *App) sendSpec(req *request) (workspace.Request, error) {
	if strings.TrimSpace(req.url.Peek()) == "" {
		return workspace.Request{}, errors.New("请输入请求 URL")
	}
	if got := req.authType.Peek(); got != authNone {
		return workspace.Request{}, fmt.Errorf("%s 鉴权将在 M2.9 接入", got)
	}
	return req.toWorkspace(), nil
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
	go func() {
		resp, err := a.httpClient.Do(ctx, spec)
		cancel()
		c.Post(func() {
			if req.sendSeq != seq {
				return
			}
			req.cancel = nil
			req.sending.Set(false)
			if err != nil {
				req.live.Set(nil)
				req.sendErr.Set(formatSendError(err))
				req.showLive.Set(true)
				return
			}
			req.live.Set(newLiveResponse(resp, seq))
			req.sendErr.Set("")
			req.showLive.Set(true)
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
	req.sendErr.Set("请求已取消")
	req.showLive.Set(true)
}

func newLiveResponse(resp *httpengine.Response, seq int) *responseVariant {
	headers := make([]workspace.KV, 0, len(resp.Headers))
	keys := make([]string, 0, len(resp.Headers))
	for key := range resp.Headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range resp.Headers[key] {
			headers = append(headers, workspace.KV{Enabled: true, Key: key, Value: value})
		}
	}
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          fmt.Sprintf("live-%d", seq),
		Status:      resp.StatusCode,
		DurationMS:  int(resp.Duration / time.Millisecond),
		Size:        resp.Size,
		ContentType: resp.Headers.Get("Content-Type"),
		Headers:     headers,
		Body:        string(resp.Body),
	})
	variant.live = true
	return variant
}

func formatSendError(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "请求已取消"
	case errors.Is(err, context.DeadlineExceeded):
		return "请求超时"
	case errors.Is(err, httpengine.ErrMissingPathParam):
		detail := strings.TrimPrefix(err.Error(), "httpengine: missing path parameter: ")
		if detail != err.Error() {
			return "缺少路径参数：" + detail
		}
		return "缺少路径参数"
	case errors.Is(err, httpengine.ErrUnsupportedAuth):
		return "暂不支持该鉴权方式"
	case errors.Is(err, httpengine.ErrUnsupportedBody):
		return "暂不支持该请求体类型"
	default:
		return "请求失败：" + err.Error()
	}
}
