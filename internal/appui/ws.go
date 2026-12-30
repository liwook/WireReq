package appui

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/internal/wsengine"
	"github.com/liwook/WireReq/locales"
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
func (a *App) wsSpec(req *request) (workspace.Request, error) {
	if strings.TrimSpace(req.url.Peek()) == "" {
		return workspace.Request{}, errors.New(locales.Msg0351())
	}
	return a.resolveRequest(req.toWorkspace())
}

func (a *App) connectWebSocket(req *request) {
	if req == nil || a.requests[req.id] != req {
		return
	}
	if state := req.wsState.Peek(); state == wsConnecting || state == wsConnected {
		return
	}
	spec, err := a.wsSpec(req)
	if err != nil {
		req.wsState.Set(wsDisconnected)
		req.wsError.Set(locales.Msg0352() + err.Error())
		return
	}

	req.wsSeq++
	seq := req.wsSeq
	ctx, cancel := context.WithCancel(context.Background())
	req.wsCtx = ctx
	req.wsCancel = cancel
	req.wsState.Set(wsConnecting)
	req.wsError.Set("")
	req.wsCloseCode.Set(0)
	req.wsCloseReason.Set("")
	req.wsSending.Set(false)
	req.messages.Set([]*wsMessage{})
	c := ui.Current()

	go func() {
		conn, err := a.wsClient.Dial(ctx, spec)
		if err != nil {
			cancel()
			c.Post(func() {
				if req.wsSeq != seq {
					return
				}
				req.wsConn = nil
				req.wsCtx = nil
				req.wsCancel = nil
				req.wsState.Set(wsDisconnected)
				req.wsError.Set(locales.Msg0352() + formatWSError(err))
			})
			return
		}
		c.Post(func() {
			if req.wsSeq != seq {
				_ = conn.CloseNow()
				cancel()
				return
			}
			req.wsConn = conn
			req.wsCtx = ctx
			req.wsCancel = cancel
			req.wsState.Set(wsConnected)
			go a.readWebSocket(req, conn, ctx, seq, c)
		})
	}()
}

func (a *App) readWebSocket(req *request, conn *wsengine.Conn, ctx context.Context, seq int, c *ui.Context) {
	for {
		message, err := conn.Read(ctx)
		if err != nil {
			c.Post(func() { a.wsReadEnded(req, seq, err) })
			return
		}
		entry := newWSMessage(message.Data, message.Binary, wsReceived, "")
		c.Post(func() { a.appendWSMessage(req, seq, entry) })
	}
}

func (a *App) appendWSMessage(req *request, seq int, message *wsMessage) {
	if req.wsSeq != seq || message == nil {
		return
	}
	messages := append(append([]*wsMessage(nil), req.messages.Peek()...), message)
	req.messages.Set(messages)
}

func (a *App) wsReadEnded(req *request, seq int, err error) {
	if req.wsSeq != seq {
		return
	}
	if req.wsCancel != nil {
		req.wsCancel()
		req.wsCancel = nil
	}
	req.wsCtx = nil
	req.wsConn = nil
	req.wsSending.Set(false)

	code, reason, hasClose := wsengine.CloseInfo(err)
	if hasClose {
		req.wsCloseCode.Set(code)
		req.wsCloseReason.Set(reason)
	}
	switch {
	case errors.Is(err, wsengine.ErrMessageTooBig):
		req.wsCloseCode.Set(1009)
		req.wsCloseReason.Set(locales.Msg0353())
		req.wsError.Set(locales.Msg0354(formatBytes(int(wsengine.DefaultMaxMessageBytes))))
	case errors.Is(err, context.Canceled):
		req.wsError.Set("")
	case hasClose:
		req.wsError.Set("")
	default:
		req.wsError.Set(locales.Msg0355() + formatWSError(err))
	}
	req.wsState.Set(wsDisconnected)
}

func (a *App) disconnectWebSocket(req *request) {
	if req == nil {
		return
	}
	req.wsSeq++
	conn := req.wsConn
	cancel := req.wsCancel
	req.wsConn = nil
	req.wsCtx = nil
	req.wsCancel = nil
	req.wsSending.Set(false)
	req.wsState.Set(wsDisconnected)
	req.wsError.Set("")
	if conn != nil {
		req.wsCloseCode.Set(1000)
		req.wsCloseReason.Set(locales.Msg0356())
	}
	if conn != nil {
		go func() {
			_ = conn.Close(1000, locales.Msg0356())
			if cancel != nil {
				cancel()
			}
		}()
	} else if cancel != nil {
		cancel()
	}
}

func (a *App) closeAllWebSockets() {
	for _, req := range a.requests {
		if req.wsState.Peek() != wsDisconnected || req.wsConn != nil {
			a.disconnectWebSocket(req)
		}
	}
}

func (a *App) closeWebSocketsForIDs(requestIDs map[string]bool) {
	for id := range requestIDs {
		if req := a.requests[id]; req != nil {
			a.disconnectWebSocket(req)
		}
	}
}

func (a *App) sendWebSocket(req *request) {
	if req == nil || req.wsState.Peek() != wsConnected || req.wsSending.Peek() {
		return
	}
	conn := req.wsConn
	ctx := req.wsCtx
	if conn == nil || ctx == nil {
		return
	}
	kind := req.composeType.Peek()
	binary := kind == composeBinary
	input := req.compose.Peek()
	if binary {
		input = req.wsBinaryPath.Peek()
	}
	if binary && strings.TrimSpace(input) == "" {
		req.wsError.Set(locales.Msg0357())
		return
	}
	seq := req.wsSeq
	req.wsSending.Set(true)
	req.wsError.Set("")
	c := ui.Current()

	go func() {
		data := []byte(input)
		if binary {
			content, err := os.ReadFile(strings.TrimSpace(input))
			if err != nil {
				c.Post(func() {
					if req.wsSeq != seq {
						return
					}
					req.wsSending.Set(false)
					req.wsError.Set(locales.Msg0358() + err.Error())
				})
				return
			}
			data = content
		}
		message := newWSMessage(data, binary, wsSent, kind)
		c.Post(func() {
			if req.wsSeq != seq {
				return
			}
			a.appendWSMessage(req, seq, message)
		})
		var err error
		if binary {
			err = conn.SendBinary(ctx, data)
		} else {
			err = conn.SendText(ctx, input)
		}
		if err != nil {
			c.Post(func() {
				if req.wsSeq != seq {
					return
				}
				req.wsSending.Set(false)
				req.wsError.Set(locales.Msg0359() + formatWSError(err))
			})
			return
		}
		c.Post(func() {
			if req.wsSeq != seq {
				return
			}
			req.wsSending.Set(false)
		})
	}()
}

func newWSMessage(data []byte, binary bool, direction wsDirection, kind string) *wsMessage {
	if kind == "" {
		if binary {
			kind = composeBinary
		} else {
			kind = composeText
		}
	}
	content := string(data)
	if binary {
		content = hexPreview(content)
	}
	size := 0
	if binary {
		size = len(data)
	}
	return &wsMessage{
		id:        workspace.NewID("msg"),
		direction: direction,
		kind:      kind,
		size:      size,
		at:        time.Now().Format("15:04:05"),
		content:   content,
	}
}

func wsConnectLabel(req *request) string {
	switch req.wsState.Get() {
	case wsConnecting:
		return locales.Msg0018()
	case wsConnected:
		return locales.Msg0360()
	default:
		return locales.Msg0361()
	}
}

func wsStatusLabel(req *request) string {
	switch req.wsState.Get() {
	case wsConnecting:
		return locales.Msg0362()
	case wsConnected:
		return locales.Msg0363()
	}
	if code := req.wsCloseCode.Get(); code != 0 {
		if reason := req.wsCloseReason.Get(); reason != "" {
			return locales.Msg0364(code, reason)
		}
		return locales.Msg0365(code)
	}
	return locales.Msg0366()
}

func formatWSError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, wsengine.ErrNotWebSocket):
		return locales.Msg0367()
	case errors.Is(err, wsengine.ErrEmptyURL):
		return locales.Msg0351()
	case errors.Is(err, wsengine.ErrInvalidURL):
		return locales.Msg0368()
	case errors.Is(err, wsengine.ErrMessageTooBig):
		return locales.Msg0369()
	case errors.Is(err, context.Canceled):
		return locales.Msg0370()
	case errors.Is(err, context.DeadlineExceeded):
		return locales.Msg0371()
	default:
		detail := strings.TrimPrefix(err.Error(), "wsengine: ")
		detail = strings.TrimPrefix(detail, "dial: ")
		return detail
	}
}

type wsDirection int

const (
	wsSent wsDirection = iota
	wsReceived
)

type wsMessage struct {
	id        string
	direction wsDirection
	kind      string
	size      int
	at        string
	content   string
}
