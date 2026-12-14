package appui

func (a *App) wsWorkspace(_ *request) {
	emptyState("WS", "WebSocket 工作区尚未接入", "独立 WebSocket 布局将在后续提交加入。")
}
