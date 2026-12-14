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
			methodBadge(func() string { return "WS" })
			ui.TextInput(req.url).Placeholder("ws:// 或 wss://").Label("WebSocket 地址").Style(wsURLStyle)
			ui.PrimaryButton("连接").Label("连接").Disabled(true).
				Tooltip("WebSocket 连接将在 M3 接入").Style(wsConnectStyle)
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
			tag("示例会话", s.Palette.TextMuted)
			ui.Spacer()
			ui.Text(fmt.Sprintf("%d 条", len(req.messages))).Style(responseMetaStyle)
		})

		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			if len(req.messages) == 0 {
				emptyState("⇢", "还没有消息", "M3 接入 WebSocket 后，这里会显示收发的消息。")
				return
			}
			ui.ScrollView().Style(wsMessagesStyle).Children(func() {
				ui.For(req.messages, func(msg *wsMessage) string { return msg.id }, func(msg *wsMessage) {
					wsMessageView(msg)
				})
			})
		})

		ui.Column().Style(wsComposerStyle).Children(func() {
			ui.Row().Style(wsComposerToolbarStyle).Children(func() {
				ui.Text("发送消息").Style(bodyModeLabelStyle)
				ui.Select(req.composeType, []string{"文本", "JSON", "二进制"}).
					Label("消息类型").Style(wsComposeTypeStyle)
				ui.Spacer()
				ui.Text("M3 接入发送").Style(wsComposeHintStyle)
			})
			ui.TextArea(req.compose).Placeholder("输入要发送的消息").Label("消息内容").
				Style(wsComposeStyle)
			ui.Row().Style(wsComposerToolbarStyle).Children(func() {
				ui.Spacer()
				ui.PrimaryButton("发送").Label("发送").Disabled(true).
					Tooltip("WebSocket 发送将在 M3 接入")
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
