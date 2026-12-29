package grpcengine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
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

// Invoke sends one unary gRPC request and returns its status, metadata, and
// protojson-formatted response body. Non-OK gRPC statuses are returned as a
// Response with StatusCode set, not as a Go error.
func (c *Client) Invoke(ctx context.Context, g *workspace.GRPCRequest) (*Response, error) {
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
	if md.IsStreamingClient() || md.IsStreamingServer() {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedStream, md.FullName())
	}

	reqMsg := dynamicpb.NewMessage(md.Input())
	if text := strings.TrimSpace(g.MessageJSON); text != "" {
		if err := protojson.Unmarshal([]byte(text), reqMsg); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
		}
	}
	respMsg := dynamicpb.NewMessage(md.Output())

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

	var header, trailer metadata.MD
	start := time.Now()
	callErr := conn.Invoke(ctx, "/"+g.Service+"/"+g.Method, reqMsg, respMsg,
		grpc.Header(&header), grpc.Trailer(&trailer))
	duration := time.Since(start)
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
			Header:     header,
			Trailer:    trailer,
			Duration:   duration,
		}, nil
	}

	body, err := protojson.MarshalOptions{Multiline: true, EmitUnpopulated: true}.Marshal(respMsg)
	if err != nil {
		return nil, fmt.Errorf("grpcengine: encode response: %w", err)
	}
	truncated := false
	if c.opts.MaxResponseBytes > 0 && int64(len(body)) > c.opts.MaxResponseBytes {
		body = body[:c.opts.MaxResponseBytes]
		truncated = true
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

// IsStatusError reports whether err is a gRPC status error.
func IsStatusError(err error) bool {
	_, ok := status.FromError(err)
	return ok && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}
