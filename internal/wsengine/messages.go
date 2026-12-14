package wsengine

import (
	"context"
	"errors"
	"fmt"

	"github.com/coder/websocket"
)

// ErrMessageTooBig reports an incoming message that exceeded the read limit.
var ErrMessageTooBig = errors.New("wsengine: message exceeds the read limit")

// Message is one WebSocket data message.
type Message struct {
	Binary bool
	Data   []byte
}

// Read returns the next text or binary message. It must be called repeatedly
// while the connection is open so control frames are handled.
func (c *Conn) Read(ctx context.Context) (Message, error) {
	kind, data, err := c.conn.Read(ctx)
	if err != nil {
		if errors.Is(err, websocket.ErrMessageTooBig) {
			return Message{}, fmt.Errorf("%w: %w", ErrMessageTooBig, err)
		}
		return Message{}, err
	}
	return Message{Binary: kind == websocket.MessageBinary, Data: data}, nil
}

// SendText sends one UTF-8 text message.
func (c *Conn) SendText(ctx context.Context, text string) error {
	return c.conn.Write(ctx, websocket.MessageText, []byte(text))
}

// SendBinary sends one binary message.
func (c *Conn) SendBinary(ctx context.Context, data []byte) error {
	return c.conn.Write(ctx, websocket.MessageBinary, data)
}

// CloseInfo returns the close code and reason carried by a read error.
func CloseInfo(err error) (code int, reason string, ok bool) {
	var closeErr websocket.CloseError
	if !errors.As(err, &closeErr) {
		return 0, "", false
	}
	return int(closeErr.Code), closeErr.Reason, true
}
