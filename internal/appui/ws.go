package appui

import (
	"github.com/liwook/WireReq/locales"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) wsWorkspace(req *request) {
	ui.Column().Style(wsPageStyle).Children(func() {
		ui.Row().Style(wsConnectionBarStyle).Children(func() {
			neutralBadge(func() string { return "WS" })
			urlInput := ui.TextInput(req.url).Placeholder(locales.Msg0329()).Label(locales.Msg0330())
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
			ui.Tabs(req.wsSection, locales.Msg0331(), "Headers").Label(locales.Msg0332())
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
		ui.Row().Style(sectionHeaderStyle).Children(func() {
			ui.Text(locales.Msg0333).Style(sectionTitleStyle)
			ui.Spacer()
			ui.Text(func() string { return locales.Msg0334(len(req.messages.Get())) }).
				Style(responseMetaStyle)
		})

		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return len(req.messages.Get()) == 0 },
				func() {
					emptyState("⇢", locales.Msg0335, locales.Msg0336)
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
				ui.Text(locales.Msg0337).Style(bodyModeLabelStyle)
				ui.SelectNamed(req.composeType, []string{composeText, composeJSON, composeBinary}, localizedComposeType).
					Label(locales.Msg0338()).Style(wsComposeTypeStyle)
				ui.Spacer()
				ui.Text(func() string { return wsComposeHint(req) }).Style(wsComposeHintStyle).
					Hidden(func() bool { return wsComposeHint(req) == "" })
			})
			ui.DynamicOn(func() string { return req.composeType.Get() }, func(kind string) {
				if kind == composeBinary {
					ui.TextInput(req.wsBinaryPath).Placeholder(locales.Msg0098()).Label(locales.Msg0229()).
						Style(wsComposePathStyle)
					return
				}
				ui.TextArea(req.compose).Placeholder(locales.Msg0339()).Label(locales.Msg0340()).
					Style(wsComposeStyle)
			})
			ui.Row().Style(wsComposerToolbarStyle).Children(func() {
				ui.Spacer()
				ui.PrimaryButton(locales.Msg0072).Label(locales.Msg0072()).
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
			ui.Text(locales.Msg0341).Style(bodyModeLabelStyle)
			ui.TextInput(req.subprotocol).Placeholder(locales.Msg0342()).Label(locales.Msg0217()).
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
			label := locales.Msg0343()
			color := s.Palette.Success
			if msg.direction == wsSent {
				arrow = "→"
				label = locales.Msg0072()
				color = s.Palette.Accent
			}
			ui.Text(arrow).Style(fontSize(15), s.FontWeight(s.Bold), s.TextColor(color))
			ui.Text(label).Style(fontSize(12), s.TextColor(color))
			tag(msg.kind, wsTypeColor(msg.kind))
			if msg.size > 0 {
				ui.Text(formatBytes(msg.size)).Style(sectionMetaStyle)
			}
			ui.Spacer()
			ui.Text(msg.at).Style(sectionMetaStyle)
		})
		ui.Text(msg.content).Style(wsMessageCodeStyle).Selectable()
	})
}

func wsTypeColor(kind string) s.Color {
	switch strings.ToLower(kind) {
	case "json":
		return s.Palette.Accent
	case composeBinary:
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
		return locales.Msg0344()
	case wsConnected:
		return locales.Msg0345()
	default:
		return locales.Msg0346()
	}
}

func wsComposeHint(req *request) string {
	if req.wsSending.Get() {
		return locales.Msg0347()
	}
	if req.wsState.Get() != wsConnected {
		return locales.Msg0348()
	}
	return ""
}

func wsSendTooltip(req *request) string {
	if req.wsSending.Get() {
		return locales.Msg0349()
	}
	if req.wsState.Get() != wsConnected {
		return locales.Msg0350()
	}
	return locales.Msg0337()
}
