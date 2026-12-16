package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) wsWorkspace(req *request) {
	ui.Column().Style(wsPageStyle).Children(func() {
		ui.Row().Style(wsConnectionBarStyle).Children(func() {
			neutralBadge(func() string { return "WS" })
			urlInput := ui.TextInput(req.url).Placeholder("ws:// 或 wss://").Label("WebSocket 地址")
			urlInput.Disabled(func() bool { return req.wsState.Get() != wsDisconnected })
			urlInput.Style(wsURLStyle)
			ui.Text(func() string { return wsStatusLabel(req) }).Style(wsStatusStyle).
				Style(s.Dynamic(func() s.Attr { return s.TextColor(wsStatusColor(req)) }))
			ui.PrimaryButton(func() string { return wsConnectLabel(req) }).
				Label(func() string { return wsConnectLabel(req) }).
				Tooltip(func() string { return wsConnectTooltip(req) }).
				OnClick(func() {
					if req.wsState.Peek() == wsDisconnected {
						a.connectWebSocket(req)
					} else {
						a.disconnectWebSocket(req)
					}
				}).
				Style(wsConnectStyle)
		})

		ui.Show(func() bool { return req.wsError.Get() != "" }, func() {
			ui.Box().Style(wsErrorBarStyle).Children(func() {
				ui.Text(req.wsError).Style(wsErrorTextStyle).Selectable()
			})
		})

		ui.Row().Style(optionTabsRowStyle).Children(func() {
			ui.Tabs(req.wsSection, "消息", "Headers").Label("WebSocket 内容")
		})

		ui.Box().Style(wsSectionContentStyle).Children(func() {
			a.wsMessagesPanel(req).Hidden(func() bool { return req.wsSection.Get() != 0 })
			a.wsHeadersPanel(req).Hidden(func() bool { return req.wsSection.Get() != 1 })
		})
	})
}

func (a *App) wsMessagesPanel(req *request) ui.Element {
	panel := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8))
	panel.Children(func() {
		ui.Row().Style(variantsHeaderStyle).Children(func() {
			ui.Text("消息流").Style(variantsTitleStyle)
			ui.Spacer()
			ui.Text(func() string { return fmt.Sprintf("%d 条", len(req.messages.Get())) }).
				Style(responseMetaStyle)
		})

		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return len(req.messages.Get()) == 0 },
				func() {
					emptyState("⇢", "还没有消息", "连接后，发送或接收的消息会显示在这里。")
				},
				func() {
					ui.ScrollView().Style(wsMessagesStyle).Children(func() {
						ui.For(req.messages, func(msg *wsMessage) string { return msg.id }, func(msg *wsMessage) {
							wsMessageView(msg)
						})
					})
				})
		})

		ui.Column().Style(wsComposerStyle).Children(func() {
			ui.Row().Style(wsComposerToolbarStyle).Children(func() {
				ui.Text("发送消息").Style(bodyModeLabelStyle)
				ui.Select(req.composeType, []string{"文本", "JSON", "二进制"}).
					Label("消息类型").Style(wsComposeTypeStyle)
				ui.Spacer()
				ui.Text(func() string { return wsComposeHint(req) }).Style(wsComposeHintStyle).
					Hidden(func() bool { return wsComposeHint(req) == "" })
			})
			ui.DynamicOn(func() string { return req.composeType.Get() }, func(kind string) {
				if kind == "二进制" {
					ui.TextInput(req.wsBinaryPath).Placeholder("输入文件路径").Label("二进制文件路径").
						Style(wsComposePathStyle)
					return
				}
				ui.TextArea(req.compose).Placeholder("输入要发送的消息").Label("消息内容").
					Style(wsComposeStyle)
			})
			ui.Row().Style(wsComposerToolbarStyle).Children(func() {
				ui.Spacer()
				ui.PrimaryButton("发送").Label("发送").
					Tooltip(func() string { return shortcutTooltip(wsSendTooltip(req), ui.Cmd, ui.KeyEnter) }).
					Disabled(func() bool {
						return req.wsState.Get() != wsConnected || req.wsSending.Get()
					}).
					OnClick(func() { a.sendWebSocket(req) })
			})
		})
	})
	return panel
}

func (a *App) wsHeadersPanel(req *request) ui.Element {
	panel := ui.Column().Style(wsHeaderPanelStyle)
	panel.Children(func() {
		ui.Row().Style(bodyToolbarStyle).Children(func() {
			ui.Text("子协议").Style(bodyModeLabelStyle)
			ui.TextInput(req.subprotocol).Placeholder("例如 json").Label("WebSocket 子协议").
				Style(s.Width(260))
		})
		kvPanel(req.headers)
	})
	return panel
}

func wsMessageView(msg *wsMessage) {
	ui.Column().Style(wsMessageStyle).Children(func() {
		ui.Row().Style(wsMessageMetaStyle).Children(func() {
			arrow := "←"
			label := "接收"
			color := s.Palette.Success
			if msg.direction == wsSent {
				arrow = "→"
				label = "发送"
				color = s.Palette.Accent
			}
			ui.Text(arrow).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(color))
			ui.Text(label).Style(s.FontSize(12), s.TextColor(color))
			tag(msg.kind, wsTypeColor(msg.kind))
			if msg.size > 0 {
				ui.Text(formatBytes(msg.size)).Style(variantMetaStyle)
			}
			ui.Spacer()
			ui.Text(msg.at).Style(variantMetaStyle)
		})
		ui.Text(msg.content).Style(wsMessageCodeStyle).Selectable()
	})
}

func wsTypeColor(kind string) s.Color {
	switch strings.ToLower(kind) {
	case "json":
		return s.Palette.Accent
	case "二进制":
		return purple
	default:
		return s.Palette.TextMuted
	}
}

func wsStatusColor(req *request) s.Color {
	switch req.wsState.Get() {
	case wsConnected:
		return s.Palette.Success
	case wsConnecting:
		return s.Palette.Accent
	}
	if req.wsError.Get() != "" {
		return s.Palette.Danger
	}
	if code := req.wsCloseCode.Get(); code != 0 {
		if code == 1000 {
			return s.Palette.TextMuted
		}
		return s.Palette.Warning
	}
	return s.Palette.TextMuted
}

func wsConnectTooltip(req *request) string {
	switch req.wsState.Get() {
	case wsConnecting:
		return "取消连接"
	case wsConnected:
		return "断开连接"
	default:
		return "连接 WebSocket"
	}
}

func wsComposeHint(req *request) string {
	if req.wsSending.Get() {
		return "发送中…"
	}
	if req.wsState.Get() != wsConnected {
		return "连接后发送"
	}
	return ""
}

func wsSendTooltip(req *request) string {
	if req.wsSending.Get() {
		return "发送中"
	}
	if req.wsState.Get() != wsConnected {
		return "连接后才能发送"
	}
	return "发送消息"
}
