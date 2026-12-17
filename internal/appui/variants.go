package appui

import (
	"fmt"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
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
			return "二进制响应暂不支持保存为变体"
		}
		return "将当前实时响应保存为变体"
	case responseLoadingView:
		return "请求完成后可保存响应"
	case responseSavedView:
		if state.canShowLive {
			return "切换到实时响应后可保存"
		}
		return "发送请求后可保存响应"
	default:
		return "发送请求后可保存响应"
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
