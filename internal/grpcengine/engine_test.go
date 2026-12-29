package grpcengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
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

const echoProto = `syntax = "proto3";
package demo;
message EchoRequest {
  string message = 1;
  int32 count = 2;
}
message EchoResponse { string message = 1; }
service Echo {
  rpc Unary(EchoRequest) returns (EchoResponse);
  rpc ServerStream(EchoRequest) returns (stream EchoResponse);
  rpc ClientStream(stream EchoRequest) returns (EchoResponse);
  rpc BidiStream(stream EchoRequest) returns (stream EchoResponse);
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

type echoServer struct {
	in, out protoreflect.MessageDescriptor
}

func (s *echoServer) response(text string) proto.Message {
	msg := dynamicpb.NewMessage(s.out)
	if err := protojson.Unmarshal([]byte(fmt.Sprintf(`{"message":%q}`, text)), msg); err != nil {
		panic(err)
	}
	return msg
}

func (s *echoServer) requestText(m proto.Message) (string, int32) {
	raw, err := protojson.Marshal(m)
	if err != nil {
		panic(err)
	}
	var req struct {
		Message string `json:"message"`
		Count   int32  `json:"count"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		panic(err)
	}
	return req.Message, req.Count
}

func (s *echoServer) unary(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
	req := dynamicpb.NewMessage(s.in)
	if err := dec(req); err != nil {
		return nil, err
	}
	text, _ := s.requestText(req)
	_ = grpc.SendHeader(ctx, metadata.Pairs("x-echo-header", "yes"))
	grpc.SetTrailer(ctx, metadata.Pairs("x-echo-trailer", "done"))
	if text == "denied" {
		return nil, status.Error(codes.PermissionDenied, "no access")
	}
	return s.response("echo:" + text), nil
}

func (s *echoServer) serverStream(_ any, stream grpc.ServerStream) error {
	req := dynamicpb.NewMessage(s.in)
	if err := stream.RecvMsg(req); err != nil {
		return err
	}
	text, count := s.requestText(req)
	if count <= 0 {
		count = 2
	}
	_ = stream.SendHeader(metadata.Pairs("x-echo-header", "yes"))
	for i := int32(0); i < count; i++ {
		if err := stream.SendMsg(s.response(fmt.Sprintf("echo:%s:%d", text, i))); err != nil {
			return err
		}
	}
	stream.SetTrailer(metadata.Pairs("x-echo-trailer", "done"))
	return nil
}

func (s *echoServer) clientStream(_ any, stream grpc.ServerStream) error {
	var parts []string
	for {
		req := dynamicpb.NewMessage(s.in)
		err := stream.RecvMsg(req)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		text, _ := s.requestText(req)
		parts = append(parts, text)
	}
	_ = stream.SendHeader(metadata.Pairs("x-echo-header", "yes"))
	stream.SetTrailer(metadata.Pairs("x-echo-trailer", "done"))
	return stream.SendMsg(s.response("collected:" + strings.Join(parts, ",")))
}

func (s *echoServer) bidiStream(_ any, stream grpc.ServerStream) error {
	_ = stream.SendHeader(metadata.Pairs("x-echo-header", "yes"))
	for {
		req := dynamicpb.NewMessage(s.in)
		err := stream.RecvMsg(req)
		if errors.Is(err, io.EOF) {
			stream.SetTrailer(metadata.Pairs("x-echo-trailer", "done"))
			return nil
		}
		if err != nil {
			return err
		}
		text, _ := s.requestText(req)
		if err := stream.SendMsg(s.response("echo:" + text)); err != nil {
			return err
		}
	}
}

func newEchoServer(t *testing.T) ([]grpc.DialOption, string, string) {
	t.Helper()
	dir, _ := writeProto(t, "echo.proto", echoProto)
	files, err := filesFromProto(&workspace.GRPCRequest{ProtoFiles: []string{"echo.proto"}, ProtoImportPaths: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	svc := files[0].UnwrapFile().Services().ByName("Echo")
	echo := &echoServer{in: svc.Methods().ByName("Unary").Input(), out: svc.Methods().ByName("Unary").Output()}
	buf := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	srv.RegisterService(&grpc.ServiceDesc{
		ServiceName: "demo.Echo",
		HandlerType: (*interface{})(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "Unary", Handler: echo.unary}},
		Streams: []grpc.StreamDesc{
			{StreamName: "ServerStream", Handler: echo.serverStream, ServerStreams: true},
			{StreamName: "ClientStream", Handler: echo.clientStream, ClientStreams: true},
			{StreamName: "BidiStream", Handler: echo.bidiStream, ClientStreams: true, ServerStreams: true},
		},
	}, echo)
	go func() { _ = srv.Serve(buf) }()
	t.Cleanup(func() {
		srv.Stop()
		_ = buf.Close()
	})
	dialer := grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return buf.DialContext(ctx)
	})
	return []grpc.DialOption{dialer}, "passthrough:///bufnet", dir
}

func TestStreamingInvoke(t *testing.T) {
	opts, addr, dir := newEchoServer(t)
	client := New(Options{DialOptions: opts})
	spec := func(method, message string) *workspace.GRPCRequest {
		return &workspace.GRPCRequest{
			Address:          addr,
			ProtoSource:      workspace.ProtoFiles,
			ProtoFiles:       []string{"echo.proto"},
			ProtoImportPaths: []string{dir},
			Service:          "demo.Echo",
			Method:           method,
			MessageJSON:      message,
		}
	}
	methods, err := client.Methods(context.Background(), spec("Unary", ""))
	if err != nil {
		t.Fatal(err)
	}
	wantStreams := map[string]StreamType{
		"demo.Echo/Unary":        StreamUnary,
		"demo.Echo/ServerStream": StreamServer,
		"demo.Echo/ClientStream": StreamClient,
		"demo.Echo/BidiStream":   StreamBidi,
	}
	if len(methods) != len(wantStreams) {
		t.Fatalf("methods = %d, want %d", len(methods), len(wantStreams))
	}
	for _, m := range methods {
		if want, ok := wantStreams[m.FullName]; !ok || m.Stream != want || m.IsStreaming != (want != StreamUnary) {
			t.Errorf("method %q = %+v, want stream %v", m.FullName, m, want)
		}
	}

	cases := []struct {
		name, method, message string
		chunks                int
		contains              []string
	}{
		{"unary", "Unary", `{"message":"hi"}`, 1, []string{`echo:hi`}},
		{"server stream", "ServerStream", `{"message":"hi","count":3}`, 3, []string{`echo:hi:0`, `echo:hi:1`, `echo:hi:2`}},
		{"client stream", "ClientStream", `[{"message":"a"},{"message":"b"}]`, 1, []string{`collected:a,b`}},
		{"bidi stream", "BidiStream", `{"message":"a"}` + "\n" + `{"message":"b"}`, 2, []string{`echo:a`, `echo:b`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			resp, err := client.InvokeStream(context.Background(), spec(tc.method, tc.message), func(chunk []byte) {
				got = append(got, string(chunk))
			})
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != 0 || resp.StatusText != "OK" {
				t.Fatalf("status = %d %q", resp.StatusCode, resp.StatusText)
			}
			if len(got) != tc.chunks {
				t.Errorf("chunks = %d, want %d: %q", len(got), tc.chunks, got)
			}
			for _, want := range tc.contains {
				if !strings.Contains(string(resp.Body), want) {
					t.Errorf("body %q missing %q", resp.Body, want)
				}
			}
			if resp.Header.Get("x-echo-header")[0] != "yes" || resp.Trailer.Get("x-echo-trailer")[0] != "done" {
				t.Errorf("metadata header=%v trailer=%v", resp.Header, resp.Trailer)
			}
		})
	}

	resp, err := client.Invoke(context.Background(), spec("Unary", `{"message":"denied"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != int(codes.PermissionDenied) || resp.StatusText != "no access" {
		t.Errorf("status = %d %q, want PermissionDenied", resp.StatusCode, resp.StatusText)
	}
	if _, err := client.Invoke(context.Background(), spec("ClientStream", `[{"message":`)); !errors.Is(err, ErrInvalidMessage) {
		t.Errorf("err = %v, want ErrInvalidMessage", err)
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

func TestInteractiveStreamSession(t *testing.T) {
	opts, addr, dir := newEchoServer(t)
	client := New(Options{DialOptions: opts})
	spec := func(method string) *workspace.GRPCRequest {
		return &workspace.GRPCRequest{
			Address:          addr,
			ProtoSource:      workspace.ProtoFiles,
			ProtoFiles:       []string{"echo.proto"},
			ProtoImportPaths: []string{dir},
			Service:          "demo.Echo",
			Method:           method,
		}
	}
	if _, err := client.OpenStream(context.Background(), spec("Unary")); !errors.Is(err, ErrNotClientStream) {
		t.Fatalf("OpenStream(unary) err = %v, want ErrNotClientStream", err)
	}

	session, err := client.OpenStream(context.Background(), spec("ClientStream"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.SendMessage(`{"message":`); !errors.Is(err, ErrInvalidMessage) {
		t.Errorf("SendMessage(invalid) err = %v, want ErrInvalidMessage", err)
	}
	recv := make(chan string, 8)
	done := make(chan error, 1)
	go func() {
		done <- session.RecvLoop(func(chunk []byte) { recv <- string(chunk) })
	}()
	for _, text := range []string{`{"message":"a"}`, `{"message":"b"}`} {
		if _, err := session.SendMessage(text); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.CloseSend(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("client stream recv = %v", err)
	}
	got := <-recv
	if !strings.Contains(got, "collected:a,b") {
		t.Errorf("client stream response = %q", got)
	}
	if session.Header().Get("x-echo-header")[0] != "yes" || session.Trailer().Get("x-echo-trailer")[0] != "done" {
		t.Errorf("client stream metadata header=%v trailer=%v", session.Header(), session.Trailer())
	}
	session.Close()

	bidi, err := client.OpenStream(context.Background(), spec("BidiStream"))
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		done <- bidi.RecvLoop(func(chunk []byte) { recv <- string(chunk) })
	}()
	for _, tc := range []struct{ send, expect string }{
		{`{"message":"first"}`, `echo:first`},
		{`{"message":"second"}`, `echo:second`},
	} {
		if _, err := bidi.SendMessage(tc.send); err != nil {
			t.Fatal(err)
		}
		select {
		case reply := <-recv:
			if !strings.Contains(reply, tc.expect) {
				t.Errorf("bidi reply for %s = %q, want %q", tc.send, reply, tc.expect)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for bidi reply")
		}
	}
	if err := bidi.CloseSend(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("bidi recv = %v", err)
	}
	bidi.Close()
}
