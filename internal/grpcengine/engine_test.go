package grpcengine

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const healthProto = `syntax = "proto3";
package grpc.health.v1;

message HealthCheckRequest { string service = 1; }
message HealthCheckResponse {
  enum ServingStatus {
    UNKNOWN = 0;
    SERVING = 1;
    NOT_SERVING = 2;
    SERVICE_UNKNOWN = 3;
  }
  ServingStatus status = 1;
}
service Health {
  rpc Check(HealthCheckRequest) returns (HealthCheckResponse);
}
`

const streamProto = `syntax = "proto3";
package grpc.health.v1;
message HealthCheckRequest { string service = 1; }
message HealthCheckResponse { string status = 1; }
service HealthStream {
  rpc Watch(HealthCheckRequest) returns (stream HealthCheckResponse);
}
`

type testHealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
	delay time.Duration
}

func (s *testHealthServer) Check(ctx context.Context, req *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		_ = grpc.SetHeader(ctx, metadata.Pairs("x-echo-token", strings.Join(md.Get("x-token"), ",")))
	}
	_ = grpc.SetTrailer(ctx, metadata.Pairs("x-server-trailer", "done"))
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if req.Service == "denied" {
		return nil, status.Error(codes.PermissionDenied, "no access")
	}
	return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
}

func newTestServer(t *testing.T, enableReflection bool, delay time.Duration) ([]grpc.DialOption, string) {
	t.Helper()
	buf := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, &testHealthServer{delay: delay})
	if enableReflection {
		reflection.Register(srv)
	}
	go func() { _ = srv.Serve(buf) }()
	t.Cleanup(func() {
		srv.Stop()
		_ = buf.Close()
	})
	dialer := grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return buf.DialContext(ctx)
	})
	return []grpc.DialOption{dialer}, "passthrough:///bufnet"
}

func writeProto(t *testing.T, name, content string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func reflectionSpec(opts []grpc.DialOption, address string) *workspace.GRPCRequest {
	return &workspace.GRPCRequest{
		Address:     address,
		ProtoSource: workspace.ProtoReflection,
		Service:     "grpc.health.v1.Health",
		Method:      "Check",
		MessageJSON: `{"service":"demo"}`,
		Metadata:    []workspace.KV{{Enabled: true, Key: "x-token", Value: "abc"}, {Enabled: false, Key: "x-skip", Value: "no"}},
	}
}

func TestInvokeViaReflection(t *testing.T) {
	opts, addr := newTestServer(t, true, 0)
	client := New(Options{DialOptions: opts})
	spec := reflectionSpec(opts, addr)
	resp, err := client.Invoke(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 0 || resp.StatusText != "OK" {
		t.Fatalf("status = %d %q, want 0 OK", resp.StatusCode, resp.StatusText)
	}
	if !strings.Contains(string(resp.Body), "SERVING") {
		t.Errorf("body = %s", resp.Body)
	}
	if got := strings.Join(resp.Header.Get("x-echo-token"), ","); got != "abc" {
		t.Errorf("header echo = %q, want abc", got)
	}
	if got := strings.Join(resp.Trailer.Get("x-server-trailer"), ","); got != "done" {
		t.Errorf("trailer = %q, want done", got)
	}
	if resp.Size != len(resp.Body) || resp.Duration <= 0 {
		t.Errorf("response meta = %+v", resp)
	}
}

func TestInvokeViaLocalProto(t *testing.T) {
	opts, addr := newTestServer(t, false, 0)
	dir, _ := writeProto(t, "health.proto", healthProto)
	client := New(Options{DialOptions: opts})
	spec := reflectionSpec(opts, addr)
	spec.ProtoSource = workspace.ProtoFiles
	spec.ProtoFiles = []string{"health.proto"}
	spec.ProtoImportPaths = []string{dir}
	resp, err := client.Invoke(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 0 || !strings.Contains(string(resp.Body), "SERVING") {
		t.Fatalf("response = %+v", resp)
	}
}

func TestMethodsFromBothSources(t *testing.T) {
	opts, addr := newTestServer(t, true, 0)
	client := New(Options{DialOptions: opts})
	methods, err := client.Methods(context.Background(), reflectionSpec(opts, addr))
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) < 1 || methods[0].FullName != "grpc.health.v1.Health/Check" || methods[0].IsStreaming {
		t.Fatalf("reflection methods = %+v", methods)
	}

	dir, _ := writeProto(t, "health.proto", healthProto)
	local := reflectionSpec(opts, addr)
	local.ProtoSource = workspace.ProtoFiles
	local.ProtoFiles = []string{"health.proto"}
	local.ProtoImportPaths = []string{dir}
	methods, err = client.Methods(context.Background(), local)
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 1 || methods[0].FullName != "grpc.health.v1.Health/Check" {
		t.Fatalf("local methods = %+v", methods)
	}
	client.Resolver().Clear()
}

func TestNonOKStatusAndInvalidMessage(t *testing.T) {
	opts, addr := newTestServer(t, true, 0)
	client := New(Options{DialOptions: opts})
	spec := reflectionSpec(opts, addr)
	spec.MessageJSON = `{"service":"denied"}`
	resp, err := client.Invoke(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != int(codes.PermissionDenied) || resp.StatusText != "no access" {
		t.Fatalf("status = %d %q", resp.StatusCode, resp.StatusText)
	}

	spec.MessageJSON = `{"service":`
	_, err = client.Invoke(context.Background(), spec)
	if !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("err = %v, want ErrInvalidMessage", err)
	}
}

func TestValidationAndResponseLimit(t *testing.T) {
	opts, addr := newTestServer(t, true, 0)
	client := New(Options{DialOptions: opts, MaxResponseBytes: 8})
	if _, err := client.Invoke(context.Background(), nil); !errors.Is(err, ErrEmptyAddress) {
		t.Fatalf("nil spec err = %v", err)
	}
	spec := reflectionSpec(opts, addr)
	spec.Service = ""
	if _, err := client.Invoke(context.Background(), spec); !errors.Is(err, ErrMissingMethod) {
		t.Fatalf("missing service err = %v", err)
	}
	spec = reflectionSpec(opts, addr)
	spec.Method = "NotExist"
	if _, err := client.Invoke(context.Background(), spec); !errors.Is(err, ErrMethodNotFound) {
		t.Fatalf("missing method err = %v", err)
	}
	resp, err := client.Invoke(context.Background(), reflectionSpec(opts, addr))
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Truncated || resp.Size != 8 {
		t.Errorf("truncation = %v size = %d", resp.Truncated, resp.Size)
	}
}

func TestReflectionAddressSeparateFromInvokeAddress(t *testing.T) {
	listen := func(reflect bool) string {
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := grpc.NewServer()
		grpc_health_v1.RegisterHealthServer(srv, &testHealthServer{})
		if reflect {
			reflection.Register(srv)
		}
		go func() { _ = srv.Serve(lis) }()
		t.Cleanup(func() { srv.Stop(); _ = lis.Close() })
		return lis.Addr().String()
	}
	invokeAddr := listen(false)
	reflectionAddr := listen(true)

	client := New(Options{})
	spec := &workspace.GRPCRequest{
		Address:           invokeAddr,
		ReflectionAddress: reflectionAddr,
		ProtoSource:       workspace.ProtoReflection,
		Service:           "grpc.health.v1.Health",
		Method:            "Check",
		MessageJSON:       `{"service":"demo"}`,
	}
	resp, err := client.Invoke(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 0 || !strings.Contains(string(resp.Body), "SERVING") {
		t.Fatalf("response = %+v", resp)
	}
}

func TestStreamingMethodRejected(t *testing.T) {
	dir, _ := writeProto(t, "stream.proto", streamProto)
	client := New(Options{})
	spec := &workspace.GRPCRequest{
		Address:          "localhost:1",
		ProtoSource:      workspace.ProtoFiles,
		ProtoFiles:       []string{"stream.proto"},
		ProtoImportPaths: []string{dir},
		Service:          "grpc.health.v1.HealthStream",
		Method:           "Watch",
	}
	if _, err := client.Invoke(context.Background(), spec); !errors.Is(err, ErrUnsupportedStream) {
		t.Fatalf("err = %v, want ErrUnsupportedStream", err)
	}
}

func TestTimeoutAndCancellation(t *testing.T) {
	opts, addr := newTestServer(t, true, 2*time.Second)
	client := New(Options{DialOptions: opts, Timeout: 150 * time.Millisecond})
	_, err := client.Invoke(context.Background(), reflectionSpec(opts, addr))
	if !errors.Is(err, context.DeadlineExceeded) && (status.Code(err) != codes.DeadlineExceeded) {
		t.Fatalf("timeout err = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = client.Invoke(ctx, reflectionSpec(opts, addr))
	if !errors.Is(err, context.Canceled) && status.Code(err) != codes.Canceled {
		t.Fatalf("cancel err = %v", err)
	}
}
