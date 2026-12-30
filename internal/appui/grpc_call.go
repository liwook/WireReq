package appui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (a *App) invokeGRPC(req *request) {
	if req.grpcCalling.Peek() {
		return
	}
	if strings.TrimSpace(req.grpcAddress.Get()) == "" {
		req.grpcLoadErr.Set("")
		req.showLive.Set(true)
		req.live.Set(nil)
		req.sendErr.Set(locales.Msg0543())
		return
	}
	spec, err := a.resolvedGRPCSpec(req)
	if err != nil {
		msg := err.Error()
		if strings.TrimSpace(req.grpcAddress.Get()) == "" {
			msg = locales.Msg0543()
		}
		req.grpcLoadErr.Set("")
		req.showLive.Set(true)
		req.live.Set(nil)
		req.sendErr.Set(msg)
		return
	}
	if m := selectedGRPCMethod(req); m != nil &&
		(m.Stream == grpcengine.StreamClient || m.Stream == grpcengine.StreamBidi) {
		a.startGRPCStream(req, spec)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	req.grpcSeq++
	seq := req.grpcSeq
	req.grpcCancel = cancel
	req.grpcCalling.Set(true)
	req.sending.Set(true)
	req.showLive.Set(true)
	req.live.Set(nil)
	req.sendErr.Set("")
	c := ui.Current()
	var (
		streamed     *responseVariant
		pendingBytes int
		lastPost     time.Time
	)
	go func() {
		resp, err := a.grpcClient.InvokeStream(ctx, spec.GRPC, func(chunk []byte) {
			if streamed == nil {
				streamed = newStreamResponseVariant(fmt.Sprintf("grpc-live-%d", seq), 0, "application/json", "", nil)
			}
			streamed.appendBody(string(chunk))
			pendingBytes += len(chunk)
			now := time.Now()
			if lastPost.IsZero() || pendingBytes >= 32<<10 || now.Sub(lastPost) >= 50*time.Millisecond {
				pendingBytes = 0
				lastPost = now
				live := streamed
				c.Post(func() {
					if req.grpcSeq != seq {
						return
					}
					req.live.Set(live)
					req.sendErr.Set("")
					req.showLive.Set(true)
				})
			}
		})
		cancel()
		c.Post(func() {
			if req.grpcSeq != seq {
				return
			}
			req.grpcCancel = nil
			req.grpcCalling.Set(false)
			req.sending.Set(false)
			if err != nil {
				req.live.Set(nil)
				req.sendErr.Set(formatGRPCError(err))
				return
			}
			req.live.Set(grpcResponseVariant(resp, seq))
		})
	}()
}

func (a *App) startGRPCStream(req *request, spec workspace.Request) {
	ctx, cancel := context.WithCancel(context.Background())
	session, err := a.grpcClient.OpenStream(ctx, spec.GRPC)
	if err != nil {
		cancel()
		req.grpcLoadErr.Set("")
		req.live.Set(nil)
		req.showLive.Set(true)
		req.sendErr.Set(formatGRPCError(err))
		return
	}
	req.grpcSeq++
	seq := req.grpcSeq
	live := newStreamResponseVariant(fmt.Sprintf("grpc-live-%d", seq), 0, "text/plain", "", nil)
	st := &grpcStreamState{
		session: session,
		cancel:  cancel,
		live:    live,
		seq:     seq,
		start:   time.Now(),
	}
	req.grpcStream = st
	req.grpcSection.Set(0)
	req.grpcStreamEnding.Set(false)
	req.grpcStreaming.Set(true)
	req.grpcCalling.Set(true)
	req.sending.Set(false)
	req.showLive.Set(true)
	req.live.Set(live)
	req.sendErr.Set("")
	c := ui.Current()
	go func() {
		callErr := session.RecvLoop(func(chunk []byte) {
			a.grpcStreamAppend(st, "↓ ", string(chunk))
			c.Post(func() {})
		})
		header, trailer := session.Header(), session.Trailer()
		duration := time.Since(st.start)
		c.Post(func() { a.finishGRPCStream(req, st, callErr, header, trailer, duration) })
	}()
}

func (a *App) grpcStreamAppend(st *grpcStreamState, prefix, text string) {
	line := prefix + strings.TrimSpace(text) + "\n"
	st.mu.Lock()
	st.timeline.WriteString(line)
	st.live.appendBody(line)
	st.mu.Unlock()
}

func (a *App) sendGRPCStreamMessage(req *request) {
	st := req.grpcStream
	if st == nil || !req.grpcStreaming.Peek() || req.grpcStreamEnding.Peek() {
		return
	}
	text := req.grpcMessage.Buffer.String()
	if strings.TrimSpace(text) == "" {
		return
	}
	c := ui.Current()
	session := st.session
	go func() {
		sent, err := session.SendMessage(text)
		c.Post(func() {
			if req.grpcStream != st {
				return
			}
			if err != nil {
				a.grpcStreamAppend(st, "! ", formatGRPCError(err))
				c.Post(func() {})
				return
			}
			a.grpcStreamAppend(st, "↑ ", sent)
			if req.grpcClearAfterSend.Get() {
				req.grpcMessage.Buffer.Edit(editor.Edit{Start: 0, End: req.grpcMessage.Buffer.Len(), Text: ""})
			}
			req.sendErr.Set("")
			c.Post(func() {})
		})
	}()
}

func (a *App) endGRPCStream(req *request) {
	st := req.grpcStream
	if st == nil || req.grpcStreamEnding.Peek() {
		return
	}
	req.grpcStreamEnding.Set(true)
	go func() { _ = st.session.CloseSend() }()
}

func (a *App) finishGRPCStream(req *request, st *grpcStreamState, callErr error, header, trailer metadata.MD, duration time.Duration) {
	if req.grpcStream != st {
		return
	}
	req.grpcStream = nil
	req.grpcStreaming.Set(false)
	req.grpcStreamEnding.Set(false)
	req.grpcCalling.Set(false)
	st.cancel()
	st.session.Close()
	statusCode := 0
	statusText := "OK"
	if callErr != nil && !errors.Is(callErr, io.EOF) {
		if errors.Is(callErr, context.Canceled) || status.Code(callErr) == codes.Canceled {
			req.live.Set(nil)
			req.sendErr.Set(locales.Msg0241())
			return
		}
		if errors.Is(callErr, context.DeadlineExceeded) || status.Code(callErr) == codes.DeadlineExceeded {
			req.live.Set(nil)
			req.sendErr.Set(formatGRPCError(callErr))
			return
		}
		if s, ok := status.FromError(callErr); ok {
			statusCode = int(s.Code())
			statusText = fmt.Sprintf("%d %s", statusCode, s.Code().String())
		} else {
			req.live.Set(nil)
			req.sendErr.Set(formatGRPCError(callErr))
			return
		}
	}
	st.mu.Lock()
	body := st.timeline.String()
	st.mu.Unlock()
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          fmt.Sprintf("grpc-live-%d", st.seq),
		Status:      statusCode,
		DurationMS:  int(duration / time.Millisecond),
		Size:        len(body),
		ContentType: "text/plain",
		Headers:     append(grpcMetadataKVs(header, ""), grpcMetadataKVs(trailer, "Trailer: ")...),
		Body:        body,
	})
	variant.statusText = statusText
	variant.live = true
	req.live.Set(variant)
	req.sendErr.Set("")
	req.showLive.Set(true)
}

func (a *App) cancelGRPC(req *request) {
	if st := req.grpcStream; st != nil {
		req.grpcStream = nil
		req.grpcStreaming.Set(false)
		req.grpcStreamEnding.Set(false)
		req.grpcCalling.Set(false)
		req.sending.Set(false)
		st.cancel()
		st.session.Close()
		req.live.Set(nil)
		req.sendErr.Set(locales.Msg0241())
		req.showLive.Set(true)
		return
	}
	if !req.grpcCalling.Peek() {
		return
	}
	req.grpcSeq++
	req.grpcCalling.Set(false)
	req.sending.Set(false)
	if req.grpcCancel != nil {
		req.grpcCancel()
		req.grpcCancel = nil
	}
	req.live.Set(nil)
	req.sendErr.Set(locales.Msg0241())
	req.showLive.Set(true)
}

func (a *App) cancelAllGRPC() {
	for _, req := range a.requests {
		if req.grpcCalling.Peek() {
			a.cancelGRPC(req)
		}
	}
}

func grpcMetadataKVs(md metadata.MD, prefix string) []workspace.KV {
	keys := make([]string, 0, len(md))
	for key := range md {
		keys = append(keys, strings.ToLower(key))
	}
	sort.Strings(keys)
	var out []workspace.KV
	for _, key := range keys {
		for _, value := range md[key] {
			out = append(out, workspace.KV{Enabled: true, Key: prefix + key, Value: value})
		}
	}
	return out
}

func grpcResponseVariant(resp *grpcengine.Response, seq int) *responseVariant {
	statusText := "OK"
	if resp.StatusCode != 0 {
		statusText = fmt.Sprintf("%d %s", resp.StatusCode, codes.Code(resp.StatusCode).String())
	}
	headers := append(grpcMetadataKVs(resp.Header, ""), grpcMetadataKVs(resp.Trailer, "Trailer: ")...)
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          fmt.Sprintf("grpc-live-%d", seq),
		Status:      resp.StatusCode,
		DurationMS:  int(resp.Duration / time.Millisecond),
		Size:        resp.Size,
		Truncated:   resp.Truncated,
		ContentType: "application/json",
		Headers:     headers,
		Body:        string(resp.Body),
	})
	variant.statusText = statusText
	variant.live = true
	return variant
}

func formatGRPCError(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return locales.Msg0241()
	case errors.Is(err, context.DeadlineExceeded) || status.Code(err) == codes.DeadlineExceeded:
		return locales.Msg0242()
	case errors.Is(err, grpcengine.ErrNoDescriptors), errors.Is(err, grpcengine.ErrMethodNotFound):
		return locales.Msg0538()
	case errors.Is(err, grpcengine.ErrInvalidMessage):
		return locales.Msg0517()
	case status.Code(err) == codes.Unavailable:
		return locales.Msg0561()
	default:
		return err.Error()
	}
}
