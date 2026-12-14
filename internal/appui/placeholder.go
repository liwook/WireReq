package appui

func (a *App) httpWorkspace(_ *request) {
	emptyState("HTTP", "HTTP 工作区尚未接入", "请求编辑器和响应将在后续提交加入。")
}

func (a *App) wsWorkspace(_ *request) {
	emptyState("WS", "WebSocket 工作区尚未接入", "独立 WebSocket 布局将在后续提交加入。")
}
