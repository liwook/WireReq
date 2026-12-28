// Package grpcengine executes gRPC unary calls with Protobuf descriptors
// loaded from server reflection or local .proto files.
package grpcengine

import (
	"errors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

var (
	ErrEmptyAddress      = errors.New("grpcengine: address is empty")
	ErrMissingMethod     = errors.New("grpcengine: service or method is empty")
	ErrNoDescriptors     = errors.New("grpcengine: no proto descriptors")
	ErrMethodNotFound    = errors.New("grpcengine: method not found")
	ErrUnsupportedStream = errors.New("grpcengine: streaming methods are not supported")
	ErrInvalidMessage    = errors.New("grpcengine: invalid request message")
)

const (
	// DefaultTimeout is used when Options.Timeout is zero.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxResponseBytes limits formatted response bodies.
	DefaultMaxResponseBytes = 10 << 20
)

// Options configures a Client.
type Options struct {
	Timeout          time.Duration
	MaxResponseBytes int64
	// DialOptions are appended after TLS credentials; tests use them for
	// custom dialers or credentials.
	DialOptions []grpc.DialOption
}

// Method is one RPC exposed by a descriptor set.
type Method struct {
	Service     string
	Name        string
	FullName    string
	IsStreaming bool
}

// Response is the outcome of one unary gRPC call.
type Response struct {
	StatusCode int
	StatusText string
	Body       []byte
	Header     metadata.MD
	Trailer    metadata.MD
	Duration   time.Duration
	Size       int
	Truncated  bool
}
