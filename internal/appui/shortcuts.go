package appui

import "github.com/egoist/mygo/ui"

// installShortcuts registers the window-level keyboard shortcuts. They are
// attached to the root layer, so a modal dialog holds them while it is open.
func (a *App) installShortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		a.newRequest(a.mode.Peek())
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		a.sendActiveRequest()
	})
	ui.Shortcut(ui.Cmd, ui.KeyPeriod, func() {
		a.cancelActiveRequest()
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		a.cancelActiveRequest()
	})
	ui.Shortcut(ui.Cmd, ui.Key1, func() {
		a.sidebarTab.Set(sidebarCollections)
	})
	ui.Shortcut(ui.Cmd, ui.Key2, func() {
		a.sidebarTab.Set(sidebarHistory)
	})
	ui.Shortcut(ui.Cmd, ui.Key3, func() {
		a.envManagerOpen.Set(true)
	})
	ui.Shortcut(ui.Cmd, ui.KeyI, func() {
		a.openImportDialog()
	})
}

func (a *App) activeRequest() *request {
	switch a.mode.Peek() {
	case modeWS:
		return a.wsActive.Peek()
	case modeGRPC:
		return a.grpcActive.Peek()
	default:
		return a.httpActive.Peek()
	}
}

func (a *App) sendActiveRequest() {
	req := a.activeRequest()
	if req == nil {
		return
	}
	switch req.kind {
	case modeWS:
		if req.wsState.Peek() == wsConnected {
			a.sendWebSocket(req)
		}
		return
	case modeGRPC:
		if req.grpcStreaming.Peek() {
			a.sendGRPCStreamMessage(req)
		} else {
			a.invokeGRPC(req)
		}
		return
	}
	if req.sending.Peek() {
		return
	}
	a.sendRequest(req)
}

func (a *App) cancelActiveRequest() {
	req := a.activeRequest()
	if req == nil {
		return
	}
	switch req.kind {
	case modeWS:
		if req.wsState.Peek() == wsConnecting {
			a.disconnectWebSocket(req)
		}
		return
	case modeGRPC:
		a.cancelGRPC(req)
		return
	}
	if !req.sending.Peek() {
		return
	}
	a.cancelRequest(req)
}

// shortcutTooltip appends a shortcut hint to a tooltip label.
func shortcutTooltip(label string, mods ui.Modifiers, key ui.Key) string {
	return label + " (" + ui.ShortcutText(mods, key) + ")"
}
