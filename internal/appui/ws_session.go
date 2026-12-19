package appui

import (
	"context"
	"errors"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/internal/wsengine"
)

func (a *App) wsSpec(req *request) (workspace.Request, error) {
	if strings.TrimSpace(req.url.Peek()) == "" {
		return workspace.Request{}, errors.New(i18n.S("请输入 WebSocket 地址"))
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
		req.wsError.Set(i18n.S("连接失败：") + err.Error())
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
				req.wsError.Set(i18n.S("连接失败：") + formatWSError(err))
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
		req.wsCloseReason.Set(i18n.S("消息超过上限"))
		req.wsError.Set(fmt.Sprintf(i18n.S("消息超过 %s 上限，连接已关闭。"), formatBytes(int(wsengine.DefaultMaxMessageBytes))))
	case errors.Is(err, context.Canceled):
		req.wsError.Set("")
	case hasClose:
		req.wsError.Set("")
	default:
		req.wsError.Set(i18n.S("连接已断开：") + formatWSError(err))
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
		req.wsCloseReason.Set(i18n.S("客户端断开"))
	}
	if conn != nil {
		go func() {
			_ = conn.Close(1000, i18n.S("客户端断开"))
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
		req.wsError.Set(i18n.S("请输入二进制文件路径"))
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
					req.wsError.Set(i18n.S("读取文件失败：") + err.Error())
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
				req.wsError.Set(i18n.S("发送失败：") + formatWSError(err))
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
		return i18n.S("取消")
	case wsConnected:
		return i18n.S("断开")
	default:
		return i18n.S("连接")
	}
}

func wsStatusLabel(req *request) string {
	switch req.wsState.Get() {
	case wsConnecting:
		return i18n.S("连接中…")
	case wsConnected:
		return i18n.S("已连接")
	}
	if code := req.wsCloseCode.Get(); code != 0 {
		if reason := req.wsCloseReason.Get(); reason != "" {
			return fmt.Sprintf(i18n.S("已断开（%d %s）"), code, reason)
		}
		return fmt.Sprintf(i18n.S("已断开（%d）"), code)
	}
	return i18n.S("未连接")
}

func formatWSError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, wsengine.ErrNotWebSocket):
		return i18n.S("当前请求不是 WebSocket 请求")
	case errors.Is(err, wsengine.ErrEmptyURL):
		return i18n.S("请输入 WebSocket 地址")
	case errors.Is(err, wsengine.ErrInvalidURL):
		return i18n.S("WebSocket 地址必须使用 ws:// 或 wss://，并包含主机名")
	case errors.Is(err, wsengine.ErrMessageTooBig):
		return i18n.S("消息超过大小上限")
	case errors.Is(err, context.Canceled):
		return i18n.S("连接已取消")
	case errors.Is(err, context.DeadlineExceeded):
		return i18n.S("连接超时")
	default:
		detail := strings.TrimPrefix(err.Error(), "wsengine: ")
		detail = strings.TrimPrefix(detail, "dial: ")
		return detail
	}
}
