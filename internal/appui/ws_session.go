package appui

import (
	"context"
	"errors"
	"github.com/liwook/WireReq/locales"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/internal/wsengine"
)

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
