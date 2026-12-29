package grpcengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// Client invokes gRPC requests using dynamically loaded descriptors.
type Client struct {
	opts     Options
	resolver *Resolver
}

func New(opts Options) *Client {
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	max := opts.MaxResponseBytes
	if max == 0 {
		max = DefaultMaxResponseBytes
	}
	return &Client{
		opts:     Options{Timeout: timeout, MaxResponseBytes: max, DialOptions: opts.DialOptions},
		resolver: NewResolver(),
	}
}

// Resolver exposes descriptor caching for manual refresh.
func (c *Client) Resolver() *Resolver { return c.resolver }

// Methods lists the RPC methods discovered for g.
func (c *Client) Methods(ctx context.Context, g *workspace.GRPCRequest) ([]Method, error) {
	files, err := c.resolver.Files(ctx, g, c.opts.DialOptions)
	if err != nil {
		return nil, err
	}
	return listMethods(files), nil
}

// Invoke sends one gRPC request and returns its status, metadata, and
// protojson-formatted response body. Non-OK gRPC statuses are returned as a
// Response with StatusCode set, not as a Go error.
func (c *Client) Invoke(ctx context.Context, g *workspace.GRPCRequest) (*Response, error) {
	return c.InvokeStream(ctx, g, nil)
}

// InvokeStream behaves like Invoke but calls onMessage for each response
// message as it arrives. For streaming calls, Body contains the messages in
// order as newline-delimited JSON objects. MessageJSON may be a JSON array or
// consecutive JSON objects when the method streams from the client.
func (c *Client) InvokeStream(ctx context.Context, g *workspace.GRPCRequest, onMessage func([]byte)) (*Response, error) {
	if g == nil || strings.TrimSpace(g.Address) == "" {
		return nil, ErrEmptyAddress
	}
	if strings.TrimSpace(g.Service) == "" || strings.TrimSpace(g.Method) == "" {
		return nil, ErrMissingMethod
	}
	files, err := c.resolver.Files(ctx, g, c.opts.DialOptions)
	if err != nil {
		return nil, err
	}
	md, err := findMethod(files, g.Service, g.Method)
	if err != nil {
		return nil, err
	}
	stream := streamType(md)
	reqs, err := requestMessages(g.MessageJSON, md.Input(), stream == StreamClient || stream == StreamBidi)
	if err != nil {
		return nil, err
	}

	opts, err := dialOptions(g, c.opts.DialOptions)
	if err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient(dialTarget(g.Address), opts...)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	outgoing := metadata.New(nil)
	for _, row := range g.Metadata {
		if row.Enabled && row.Key != "" {
			outgoing.Append(row.Key, row.Value)
		}
	}
	if len(outgoing) > 0 {
		ctx = metadata.NewOutgoingContext(ctx, outgoing)
	}
	if c.opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.opts.Timeout)
		defer cancel()
	}

	fullMethod := "/" + g.Service + "/" + g.Method
	if stream == StreamUnary {
		var header, trailer metadata.MD
		respMsg := dynamicpb.NewMessage(md.Output())
		start := time.Now()
		callErr := conn.Invoke(ctx, fullMethod, reqs[0], respMsg,
			grpc.Header(&header), grpc.Trailer(&trailer))
		duration := time.Since(start)
		var body []byte
		truncated := false
		if callErr == nil {
			body, err = protojson.MarshalOptions{Multiline: true, EmitUnpopulated: true}.Marshal(respMsg)
			if err != nil {
				return nil, fmt.Errorf("grpcengine: encode response: %w", err)
			}
			if c.opts.MaxResponseBytes > 0 && int64(len(body)) > c.opts.MaxResponseBytes {
				body = body[:int(c.opts.MaxResponseBytes)]
				truncated = true
			}
			if onMessage != nil {
				onMessage(body)
			}
		}
		return responseFromCall(callErr, header, trailer, body, duration, truncated)
	}
	return c.invokeStream(ctx, conn, fullMethod, md, stream, reqs, onMessage)
}

func (c *Client) invokeStream(
	ctx context.Context,
	conn *grpc.ClientConn,
	fullMethod string,
	md protoreflect.MethodDescriptor,
	stream StreamType,
	reqs []proto.Message,
	onMessage func([]byte),
) (*Response, error) {
	cs, err := conn.NewStream(ctx, &grpc.StreamDesc{
		StreamName:    string(md.Name()),
		ClientStreams: stream == StreamClient || stream == StreamBidi,
		ServerStreams: stream == StreamServer || stream == StreamBidi,
	}, fullMethod)
	if err != nil {
		return nil, err
	}

	var (
		header, trailer metadata.MD
		body            []byte
		truncated       bool
		callErr         error
	)
	start := time.Now()
	emit := func(msg proto.Message) {
		if truncated {
			return
		}
		data, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(msg)
		if err != nil {
			callErr = fmt.Errorf("grpcengine: encode response: %w", err)
			return
		}
		chunk := append(data, '\n')
		remaining := int64(len(chunk))
		if c.opts.MaxResponseBytes > 0 {
			if left := c.opts.MaxResponseBytes - int64(len(body)); left < remaining {
				chunk = chunk[:max(0, left)]
				truncated = true
			}
		}
		body = append(body, chunk...)
		if onMessage != nil && len(chunk) > 0 {
			onMessage(append([]byte(nil), chunk...))
		}
	}
	recvAll := func() {
		for {
			respMsg := dynamicpb.NewMessage(md.Output())
			err := cs.RecvMsg(respMsg)
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				callErr = err
				return
			}
			emit(respMsg)
			if callErr != nil {
				return
			}
		}
	}

	switch stream {
	case StreamServer:
		if err := cs.SendMsg(reqs[0]); err != nil {
			callErr = err
			break
		}
		if err := cs.CloseSend(); err != nil {
			callErr = err
			break
		}
		recvAll()
	case StreamClient:
		for _, req := range reqs {
			if err := cs.SendMsg(req); err != nil {
				callErr = err
				break
			}
		}
		if callErr == nil {
			if err := cs.CloseSend(); err != nil {
				callErr = err
			} else {
				respMsg := dynamicpb.NewMessage(md.Output())
				if err := cs.RecvMsg(respMsg); err != nil {
					callErr = err
				} else {
					emit(respMsg)
				}
			}
		}
	case StreamBidi:
		sendErr := make(chan error, 1)
		go func() {
			for _, req := range reqs {
				if err := cs.SendMsg(req); err != nil {
					sendErr <- err
					return
				}
			}
			sendErr <- cs.CloseSend()
		}()
		recvAll()
		err = <-sendErr
		if callErr == nil && err != nil && !errors.Is(err, io.EOF) {
			callErr = err
		}
	}
	header, _ = cs.Header()
	trailer = cs.Trailer()
	return responseFromCall(callErr, header, trailer, body, time.Since(start), truncated)
}

func requestMessages(text string, input protoreflect.MessageDescriptor, allowMultiple bool) ([]proto.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		if allowMultiple {
			return nil, nil
		}
		return []proto.Message{dynamicpb.NewMessage(input)}, nil
	}
	if !allowMultiple {
		msg := dynamicpb.NewMessage(input)
		if err := protojson.Unmarshal([]byte(text), msg); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
		}
		return []proto.Message{msg}, nil
	}

	var raws []json.RawMessage
	if strings.HasPrefix(text, "[") {
		if err := json.Unmarshal([]byte(text), &raws); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
		}
	} else {
		dec := json.NewDecoder(strings.NewReader(text))
		for {
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
			}
			raws = append(raws, raw)
		}
	}
	msgs := make([]proto.Message, 0, len(raws))
	for _, raw := range raws {
		msg := dynamicpb.NewMessage(input)
		if err := protojson.Unmarshal(raw, msg); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

func responseFromCall(callErr error, header, trailer metadata.MD, body []byte, duration time.Duration, truncated bool) (*Response, error) {
	if callErr != nil {
		if errors.Is(callErr, context.Canceled) || errors.Is(callErr, context.DeadlineExceeded) ||
			status.Code(callErr) == codes.Canceled || status.Code(callErr) == codes.DeadlineExceeded {
			return nil, callErr
		}
		st, ok := status.FromError(callErr)
		if !ok {
			return nil, callErr
		}
		return &Response{
			StatusCode: int(st.Code()),
			StatusText: st.Message(),
			Body:       body,
			Header:     header,
			Trailer:    trailer,
			Duration:   duration,
			Size:       len(body),
			Truncated:  truncated,
		}, nil
	}
	return &Response{
		StatusCode: 0,
		StatusText: "OK",
		Body:       body,
		Header:     header,
		Trailer:    trailer,
		Duration:   duration,
		Size:       len(body),
		Truncated:  truncated,
	}, nil
}

// StreamSession is an interactive client-streaming or bidirectional gRPC call.
type StreamSession struct {
	stream        grpc.ClientStream
	input, output protoreflect.MessageDescriptor
	cancel        context.CancelFunc
	conn          *grpc.ClientConn
}

// OpenStream opens an interactive stream for a client-streaming or
// bidirectional method. Call SendMessage for each request message, CloseSend
// when no more messages will be sent, and RecvLoop to read responses.
func (c *Client) OpenStream(ctx context.Context, g *workspace.GRPCRequest) (*StreamSession, error) {
	if g == nil || strings.TrimSpace(g.Address) == "" {
		return nil, ErrEmptyAddress
	}
	if strings.TrimSpace(g.Service) == "" || strings.TrimSpace(g.Method) == "" {
		return nil, ErrMissingMethod
	}
	files, err := c.resolver.Files(ctx, g, c.opts.DialOptions)
	if err != nil {
		return nil, err
	}
	md, err := findMethod(files, g.Service, g.Method)
	if err != nil {
		return nil, err
	}
	if !md.IsStreamingClient() {
		return nil, fmt.Errorf("%w: %s", ErrNotClientStream, md.FullName())
	}
	opts, err := dialOptions(g, c.opts.DialOptions)
	if err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient(dialTarget(g.Address), opts...)
	if err != nil {
		return nil, err
	}
	runCtx, runCancel := context.WithCancel(ctx)
	cancel := runCancel
	if c.opts.Timeout > 0 {
		var timeoutCancel context.CancelFunc
		runCtx, timeoutCancel = context.WithTimeout(runCtx, c.opts.Timeout)
		cancel = func() { timeoutCancel(); runCancel() }
	}
	outgoing := metadata.New(nil)
	for _, row := range g.Metadata {
		if row.Enabled && row.Key != "" {
			outgoing.Append(row.Key, row.Value)
		}
	}
	if len(outgoing) > 0 {
		runCtx = metadata.NewOutgoingContext(runCtx, outgoing)
	}
	stream, err := conn.NewStream(runCtx, &grpc.StreamDesc{
		StreamName:    string(md.Name()),
		ClientStreams: true,
		ServerStreams: md.IsStreamingServer(),
	}, "/"+g.Service+"/"+g.Method)
	if err != nil {
		cancel()
		_ = conn.Close()
		return nil, err
	}
	return &StreamSession{
		stream: stream,
		input:  md.Input(),
		output: md.Output(),
		cancel: cancel,
		conn:   conn,
	}, nil
}

// SendMessage sends one JSON-encoded request message and returns its compact
// JSON representation for display.
func (s *StreamSession) SendMessage(text string) (string, error) {
	msg := dynamicpb.NewMessage(s.input)
	if err := protojson.Unmarshal([]byte(strings.TrimSpace(text)), msg); err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidMessage, err)
	}
	if err := s.stream.SendMsg(msg); err != nil {
		return "", err
	}
	data, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("grpcengine: encode request message: %w", err)
	}
	return string(data), nil
}

// RecvLoop reads response messages until EOF or an error, calling onMessage
// for each received message as compact JSON with a trailing newline.
func (s *StreamSession) RecvLoop(onMessage func([]byte)) error {
	for {
		resp := dynamicpb.NewMessage(s.output)
		err := s.stream.RecvMsg(resp)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if onMessage != nil {
			data, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(resp)
			if err != nil {
				return fmt.Errorf("grpcengine: encode response: %w", err)
			}
			onMessage(append(data, '\n'))
		}
	}
}

// CloseSend signals that no more request messages will be sent.
func (s *StreamSession) CloseSend() error { return s.stream.CloseSend() }

// Header returns response headers, available after the stream completes.
func (s *StreamSession) Header() metadata.MD {
	h, _ := s.stream.Header()
	return h
}

// Trailer returns response trailers, available after the stream completes.
func (s *StreamSession) Trailer() metadata.MD { return s.stream.Trailer() }

// Close cancels the stream and releases its connection.
func (s *StreamSession) Close() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.conn != nil {
		_ = s.conn.Close()
	}
}
