package appui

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

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestGRPCNewRequestAndPersistence(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("gRPC 请求"); err != nil {
		t.Fatal(err)
	}
	req := app.tabs[modeGRPC].active.Peek()
	if req == nil {
		t.Fatal("gRPC request was not opened")
	}
	if app.mode.Peek() != modeGRPC || req.method.Peek() != "GRPC" {
		t.Fatalf("mode = %d, method = %q", app.mode.Peek(), req.method.Peek())
	}
	req.grpcAddress.Set("localhost:50051")
	req.grpcService.Set("helloworld.Greeter")
	req.grpcMethod.Set("SayHello")
	req.grpcMessage.Buffer.Edit(editor.Edit{Start: 0, End: req.grpcMessage.Buffer.Len(), Text: `{"name":"Ada"}`})
	req.grpcMetadata.add()
	req.grpcMetadata.rows.Peek()[0].key.Set("x-token")
	req.grpcMetadata.rows.Peek()[0].value.Set("{{TOKEN}}")
	tt.Frame()

	reloaded := reopenApp(t, app, newMemorySecrets())
	if reloaded.mode.Peek() != modeGRPC || len(reloaded.tabs[modeGRPC].tabs.Peek()) != 1 {
		t.Fatalf("restored mode = %d, tabs = %d", reloaded.mode.Peek(), len(reloaded.tabs[modeGRPC].tabs.Peek()))
	}
	got := reloaded.requests[req.id]
	if got == nil || got.toWorkspace().Kind != workspace.KindGRPC {
		t.Fatalf("gRPC request %q was not persisted", req.id)
	}
	model := got.toWorkspace().GRPC
	if model.Address != "localhost:50051" || model.Service != "helloworld.Greeter" ||
		model.Method != "SayHello" || model.MessageJSON != `{"name":"Ada"}` ||
		len(model.Metadata) != 1 || model.Metadata[0].Value != "{{TOKEN}}" {
		t.Fatalf("persisted gRPC = %+v", model)
	}
}

func TestGRPCInvokeViaLocalServer(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, &grpcHealthServer{})
	reflection.Register(srv)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(func() { srv.Stop(); _ = lis.Close() })

	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	req := app.tabs[modeGRPC].active.Peek()
	req.grpcAddress.Set(lis.Addr().String())
	req.grpcService.Set("grpc.health.v1.Health")
	req.grpcMethod.Set("Check")
	req.grpcMessage.Buffer.Edit(editor.Edit{Start: 0, End: req.grpcMessage.Buffer.Len(), Text: `{"service":"demo"}`})
	tt.Frame()

	if err := tt.Click("调用"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "grpc invoke", func() bool {
		return !req.grpcCalling.Peek() && (req.live.Peek() != nil || req.sendErr.Peek() != "")
	})
	if err := req.sendErr.Peek(); err != "" {
		t.Fatalf("invoke error = %q", err)
	}
	live := req.live.Peek()
	if live == nil || live.status != 0 || !strings.Contains(live.body, "SERVING") {
		t.Fatalf("live response = %+v", live)
	}
}

func TestGRPCLoadMethodsFromLocalProtoWithoutAddress(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "health.proto")
	content := `syntax = "proto3";
package demo;
message PingRequest { string name = 1; }
message PingResponse { string message = 1; }
service Pinger { rpc Ping(PingRequest) returns (PingResponse); }
`
	if err := os.WriteFile(protoPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	req := app.tabs[modeGRPC].active.Peek()
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("导入文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	app.grpcProto.filesDraft.Set(protoPath)
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	waitForUI(t, tt, "load local proto methods", func() bool {
		return !req.grpcLoading.Peek() && len(req.grpcMethods.Peek()) > 0
	})
	if got := req.grpcMethods.Peek()[0]; got.Service != "demo.Pinger" || got.Name != "Ping" || got.IsStreaming {
		t.Errorf("method = %+v", got)
	}
	if req.grpcService.Peek() != "demo.Pinger" || req.grpcMethod.Peek() != "Ping" {
		t.Errorf("selected = %q / %q", req.grpcService.Peek(), req.grpcMethod.Peek())
	}
}

func TestGRPCProtoDialogAndCombinedMethod(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	req := app.tabs[modeGRPC].active.Peek()
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.grpcProto.open.Peek() {
		t.Fatal("proto dialog did not open")
	}
	if err := tt.Click("使用服务器反射"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	var dialogBounds, okBounds ui.Rect
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleDialog {
			dialogBounds = info.Bounds
		}
		if info.Name == "确定" {
			okBounds = info.Bounds
		}
	}
	if dialogBounds.W > 0 && okBounds.W > 0 && okBounds.X+okBounds.W > dialogBounds.X+dialogBounds.W {
		t.Errorf("dialog OK button overflows panel: button=%+v dialog=%+v", okBounds, dialogBounds)
	}
	app.grpcProto.urlDraft.Set("127.0.0.1:50051")
	app.grpcProto.securityDraft.Set(grpcTLSMode)
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.grpcProto.open.Peek() {
		t.Fatal("proto dialog did not close")
	}
	if req.grpcProtoSrc.Get() != protoReflection || req.grpcReflectionAddr.Get() != "127.0.0.1:50051" ||
		req.grpcAddress.Get() != "" || !req.grpcTLS.Get() || req.grpcSecurity.Get() != grpcTLSMode {
		t.Fatalf("applied proto = %q reflection=%q address=%q tls=%v security=%q",
			req.grpcProtoSrc.Get(), req.grpcReflectionAddr.Get(), req.grpcAddress.Get(), req.grpcTLS.Get(), req.grpcSecurity.Get())
	}
	req.grpcFullMethod.Set("demo.DemoService/UnaryEcho")
	if req.grpcService.Peek() != "demo.DemoService" || req.grpcMethod.Peek() != "UnaryEcho" {
		t.Errorf("split method = %q / %q", req.grpcService.Peek(), req.grpcMethod.Peek())
	}
}

func TestGRPCProtoDialogValidation(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("导入文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.grpcProto.open.Peek() || app.grpcProto.err.Get() == "" {
		t.Fatalf("empty file config should stay open with an error: open=%v err=%q", app.grpcProto.open.Peek(), app.grpcProto.err.Get())
	}
	if err := tt.Click("使用服务器反射"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.grpcProto.err.Get() != "" {
		t.Errorf("switching tabs should clear the error: %q", app.grpcProto.err.Get())
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.grpcProto.open.Peek() || app.grpcProto.err.Get() == "" {
		t.Fatalf("empty reflection config should stay open with an error: open=%v err=%q", app.grpcProto.open.Peek(), app.grpcProto.err.Get())
	}
}

func TestGRPCSecurityDropdownCompact(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleMenuButton, "使用 TLS")
	if !ok {
		t.Fatal("security select not found")
	}
	if info.Bounds.W < 35 || info.Bounds.W > 80 || info.Bounds.H < 28 {
		t.Errorf("security menu button bounds = %+v, expected compact label+chevron", info.Bounds)
	}
	if err := tt.Click("使用 TLS"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, label := range []string{"gRPC", "gRPC TLS"} {
		if mi, found := tt.AccessByRole(ui.RoleMenuItem, label); !found || mi.Bounds.H > 32 {
			t.Errorf("menu item %q missing or too tall: %+v found=%v", label, mi, found)
		}
	}
}

func TestGRPCPathPickerStoresPathsOnly(t *testing.T) {
	app, _ := newEmptyTestApp(t)
	app.openFile = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if opts.Directory {
			return []string{"/proj/protos"}, nil
		}
		return []string{"/proj/hello.proto", "/proj/common.proto"}, nil
	}
	app.newRequest(modeGRPC)
	req := app.tabs[modeGRPC].active.Peek()
	app.pickGRPCPaths(req.grpcProtoFiles, mygo.OpenDialogOptions{Multiple: true})
	app.pickGRPCPaths(req.grpcProtoFiles, mygo.OpenDialogOptions{Multiple: true})
	app.pickGRPCPaths(req.grpcImportPaths, mygo.OpenDialogOptions{Directory: true})
	app.pickGRPCPaths(req.grpcCACert, mygo.OpenDialogOptions{})
	if got := req.grpcProtoFiles.Get(); got != "/proj/hello.proto, /proj/common.proto" {
		t.Errorf("proto files = %q", got)
	}
	if got := req.grpcImportPaths.Get(); got != "/proj/protos" {
		t.Errorf("import paths = %q", got)
	}
	if got := req.grpcCACert.Get(); got != "/proj/hello.proto" {
		t.Errorf("ca cert = %q", got)
	}
	model := req.toWorkspace().GRPC
	if len(model.ProtoFiles) != 2 || model.ProtoFiles[0] != "/proj/hello.proto" || len(model.ProtoImportPaths) != 1 {
		t.Errorf("model = %+v", model)
	}
}

type grpcHealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
}

func (s *grpcHealthServer) Check(_ context.Context, _ *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
}

const grpcEchoProto = `syntax = "proto3";
package demo;
message EchoRequest { string message = 1; }
message EchoResponse { string message = 1; }
service Echo {
  rpc Unary(EchoRequest) returns (EchoResponse);
  rpc ServerStream(EchoRequest) returns (stream EchoResponse);
  rpc ClientStream(stream EchoRequest) returns (EchoResponse);
  rpc BidiStream(stream EchoRequest) returns (stream EchoResponse);
}
`

type grpcEchoServer struct {
	in, out protoreflect.MessageDescriptor
}

func (s *grpcEchoServer) message(text string) proto.Message {
	msg := dynamicpb.NewMessage(s.out)
	if err := protojson.Unmarshal([]byte(fmt.Sprintf(`{"message":%q}`, text)), msg); err != nil {
		panic(err)
	}
	return msg
}

func (s *grpcEchoServer) text(m proto.Message) string {
	raw, err := protojson.Marshal(m)
	if err != nil {
		panic(err)
	}
	var req struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		panic(err)
	}
	return req.Message
}

func (s *grpcEchoServer) serverStream(_ any, stream grpc.ServerStream) error {
	req := dynamicpb.NewMessage(s.in)
	if err := stream.RecvMsg(req); err != nil {
		return err
	}
	_ = stream.SendHeader(metadata.Pairs("x-stream", "yes"))
	for _, part := range []string{"one", "two", "three"} {
		if err := stream.SendMsg(s.message(s.text(req) + ":" + part)); err != nil {
			return err
		}
	}
	stream.SetTrailer(metadata.Pairs("x-trailer", "done"))
	return nil
}

func (s *grpcEchoServer) clientStream(_ any, stream grpc.ServerStream) error {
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
		parts = append(parts, s.text(req))
	}
	_ = stream.SendHeader(metadata.Pairs("x-stream", "yes"))
	stream.SetTrailer(metadata.Pairs("x-trailer", "done"))
	return stream.SendMsg(s.message("collected:" + strings.Join(parts, ",")))
}

func (s *grpcEchoServer) bidiStream(_ any, stream grpc.ServerStream) error {
	_ = stream.SendHeader(metadata.Pairs("x-stream", "yes"))
	for {
		req := dynamicpb.NewMessage(s.in)
		err := stream.RecvMsg(req)
		if errors.Is(err, io.EOF) {
			stream.SetTrailer(metadata.Pairs("x-trailer", "done"))
			return nil
		}
		if err != nil {
			return err
		}
		if err := stream.SendMsg(s.message("echo:" + s.text(req))); err != nil {
			return err
		}
	}
}

func TestGRPCMethodBadgeHasColor(t *testing.T) {
	if methodColor("GRPC") == s.Palette.TextMuted {
		t.Fatal("gRPC badge falls back to muted text color")
	}
}

func TestFormatGRPCErrorConnectionHint(t *testing.T) {
	raw := `connection error: desc = "transport: Error while dialing: dial tcp [::1]:50051: connectex: No connection could be made"`
	got := formatGRPCError(status.Error(codes.Unavailable, raw))
	if got != locales.In("zh-Hans").Msg0561() && got != locales.In("en").Msg0561() {
		t.Errorf("expected pure localized message, got %q", got)
	}
	if strings.Contains(got, "rpc error") || strings.Contains(got, "connectex") {
		t.Errorf("raw English error leaked into localized message: %q", got)
	}
}

func TestGRPCStreamTypeHintAndClientInputHint(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "stream.proto")
	content := `syntax = "proto3";
package demo;
message Req { string message = 1; }
message Resp { string message = 1; }
service Stream {
  rpc Unary(Req) returns (Resp);
  rpc Collect(stream Req) returns (Resp);
  rpc Chat(stream Req) returns (stream Resp);
}
`
	if err := os.WriteFile(protoPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	req := app.tabs[modeGRPC].active.Peek()
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("导入文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	app.grpcProto.filesDraft.Set(protoPath)
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	waitForUI(t, tt, "load stream methods", func() bool {
		return !req.grpcLoading.Peek() && len(req.grpcMethods.Peek()) > 0
	})
	hasText := func(want string) bool {
		for _, info := range tt.AccessAll() {
			if info.Name == want {
				return true
			}
		}
		return false
	}
	cases := []struct {
		method, streamLabel, hint string
		wantHint                  bool
	}{
		{"demo.Stream/Collect", locales.Msg0564(), locales.Msg0539(), true},
		{"demo.Stream/Chat", locales.Msg0565(), locales.Msg0539(), true},
		{"demo.Stream/Unary", locales.Msg0562(), locales.Msg0539(), false},
	}
	for _, tc := range cases {
		req.grpcFullMethod.Set(tc.method)
		tt.Frame()
		if !hasText(tc.streamLabel) {
			t.Errorf("%s: stream type %q not shown", tc.method, tc.streamLabel)
		}
		if got := hasText(tc.hint); got != tc.wantHint {
			t.Errorf("%s: input hint shown = %v, want %v", tc.method, got, tc.wantHint)
		}
	}
}

func TestGRPCProtoInfoChipsFitContent(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "echo.proto")
	if err := os.WriteFile(protoPath, []byte(grpcEchoProto), 0o600); err != nil {
		t.Fatal(err)
	}
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("导入文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	app.grpcProto.filesDraft.Set(protoPath)
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	waitForUI(t, tt, "load proto methods", func() bool {
		req := app.tabs[modeGRPC].active.Peek()
		return !req.grpcLoading.Peek() && len(req.grpcMethods.Peek()) > 0
	})
	findBounds := func(name string) (ui.Rect, bool) {
		for _, info := range tt.AccessAll() {
			if info.Name == name {
				return info.Bounds, true
			}
		}
		return ui.Rect{}, false
	}
	if b, ok := findBounds("demo"); !ok || b.W > 120 {
		t.Errorf("package chip bounds = %+v, found = %v; want compact width", b, ok)
	}

	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("使用服务器反射"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	app.grpcProto.urlDraft.Set("localhost:50051")
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if b, ok := findBounds("localhost:50051"); !ok || b.W > 200 {
		t.Errorf("server URL chip bounds = %+v, found = %v; want compact width", b, ok)
	}
}

func TestGRPCServerStreamInvokeViaLocalServer(t *testing.T) {
	addr, protoPath := newGRPCEchoTestServer(t)
	_, tt, req := newGRPCLocalProtoRequest(t, protoPath)
	req.grpcAddress.Set(addr)
	tt.Frame()
	waitForUI(t, tt, "load streaming methods", func() bool {
		return !req.grpcLoading.Peek() && len(req.grpcMethods.Peek()) > 0
	})
	methods := req.grpcMethods.Peek()
	if len(methods) < 2 {
		t.Fatalf("methods = %+v", methods)
	}
	req.grpcFullMethod.Set("demo.Echo/ServerStream")
	tt.Frame()
	if got := selectedGRPCMethod(req); got == nil || got.Stream != grpcengine.StreamServer {
		t.Errorf("selected method = %+v, want ServerStream", got)
	}
	var uiText []string
	for _, info := range tt.AccessAll() {
		uiText = append(uiText, info.Name)
	}
	joined := strings.Join(uiText, "|")
	if !strings.Contains(joined, grpcStreamLabel(grpcengine.StreamServer)) {
		t.Errorf("stream type hint missing from UI: %s", joined)
	}
	if strings.Contains(joined, "(Server Stream)") || strings.Contains(joined, "仅支持一元") {
		t.Errorf("obsolete label or warning still shown: %s", joined)
	}
	req.grpcFullMethod.Set("demo.Echo/ServerStream")
	req.grpcMessage.Buffer.Edit(editor.Edit{Start: 0, End: req.grpcMessage.Buffer.Len(), Text: `{"message":"hi"}`})
	tt.Frame()
	if err := tt.Click("调用"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "grpc server stream", func() bool {
		return !req.grpcCalling.Peek() && (req.live.Peek() != nil || req.sendErr.Peek() != "")
	})
	if err := req.sendErr.Peek(); err != "" {
		t.Fatalf("invoke error = %q", err)
	}
	live := req.live.Peek()
	if live == nil || live.status != 0 {
		t.Fatalf("live response = %+v", live)
	}
	for _, want := range []string{"hi:one", "hi:two", "hi:three"} {
		if !strings.Contains(live.body, want) {
			t.Errorf("body %q missing %q", live.body, want)
		}
	}
	foundHeader, foundTrailer := false, false
	for _, kv := range live.headers {
		if kv.Key == "x-stream" && kv.Value == "yes" {
			foundHeader = true
		}
		if kv.Key == "Trailer: x-trailer" && kv.Value == "done" {
			foundTrailer = true
		}
	}
	if !foundHeader || !foundTrailer {
		t.Errorf("metadata missing: header=%v trailer=%v", foundHeader, foundTrailer)
	}
}

func newGRPCEchoTestServer(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "echo.proto")
	if err := os.WriteFile(protoPath, []byte(grpcEchoProto), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := grpcengine.New(grpcengine.Options{}).Resolver().Files(context.Background(), &workspace.GRPCRequest{
		ProtoSource: workspace.ProtoFiles,
		ProtoFiles:  []string{protoPath},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := files[0].UnwrapFile().Services().ByName("Echo")
	echo := &grpcEchoServer{
		in:  svc.Methods().ByName("Unary").Input(),
		out: svc.Methods().ByName("Unary").Output(),
	}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	srv.RegisterService(&grpc.ServiceDesc{
		ServiceName: "demo.Echo",
		HandlerType: (*interface{})(nil),
		Streams: []grpc.StreamDesc{
			{StreamName: "ServerStream", Handler: echo.serverStream, ServerStreams: true},
			{StreamName: "ClientStream", Handler: echo.clientStream, ClientStreams: true},
			{StreamName: "BidiStream", Handler: echo.bidiStream, ClientStreams: true, ServerStreams: true},
		},
	}, echo)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(func() { srv.Stop(); _ = lis.Close() })
	return lis.Addr().String(), protoPath
}

func newGRPCLocalProtoRequest(t *testing.T, protoPath string) (*App, *ui.Tester, *request) {
	t.Helper()
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	req := app.tabs[modeGRPC].active.Peek()
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("导入文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	app.grpcProto.filesDraft.Set(protoPath)
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	waitForUI(t, tt, "load local proto methods", func() bool {
		return !req.grpcLoading.Peek() && len(req.grpcMethods.Peek()) > 0
	})
	return app, tt, req
}

func setGRPCMessage(req *request, text string) {
	req.grpcMessage.Buffer.Edit(editor.Edit{Start: 0, End: req.grpcMessage.Buffer.Len(), Text: text})
}

func TestGRPCClientStreamSessionViaLocalServer(t *testing.T) {
	addr, protoPath := newGRPCEchoTestServer(t)
	_, tt, req := newGRPCLocalProtoRequest(t, protoPath)
	req.grpcAddress.Set(addr)
	req.grpcFullMethod.Set("demo.Echo/ClientStream")
	setGRPCMessage(req, `{"message":"a"}`)
	tt.Frame()
	if err := tt.Click("调用"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "start client stream", func() bool { return req.grpcStreaming.Peek() })
	req.grpcSection.Set(0)
	tt.Frame()
	if !req.grpcClearAfterSend.Peek() {
		t.Fatal("clear-after-send should be enabled by default")
	}
	for i, tc := range []struct{ send, expect string }{
		{`{"message":"a"}`, `"message":"a"`},
		{`{"message":"b"}`, `"message":"b"`},
	} {
		if i == 1 {
			if err := tt.Click(locales.Msg0568()); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if req.grpcClearAfterSend.Peek() {
				t.Fatal("clear-after-send checkbox did not toggle off")
			}
		}
		setGRPCMessage(req, tc.send)
		tt.Frame()
		if err := tt.Click("发送"); err != nil {
			t.Fatal(err)
		}
		want := tc.expect
		waitForUI(t, tt, "send client stream message", func() bool {
			live := req.live.Peek()
			return live != nil && live.ed != nil && strings.Contains(live.ed.Buffer.String(), "↑") &&
				strings.Contains(live.ed.Buffer.String(), want)
		})
		if got := req.grpcMessage.Buffer.String(); (got == "") != req.grpcClearAfterSend.Peek() {
			t.Errorf("clear-after-send=%v, editor = %q", req.grpcClearAfterSend.Peek(), got)
		}
	}
	if err := tt.Click("结束流"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "finish client stream", func() bool {
		return !req.grpcStreaming.Peek() && req.live.Peek() != nil
	})
	live := req.live.Peek()
	if live.status != 0 || !strings.Contains(live.body, "collected:a,b") {
		t.Fatalf("client stream response = %+v", live)
	}
	if strings.Count(live.body, "↑") != 2 || strings.Count(live.body, "↓") != 1 {
		t.Errorf("timeline = %q, want 2 sent and 1 received", live.body)
	}
}

func TestGRPCBidiStreamSessionViaLocalServer(t *testing.T) {
	addr, protoPath := newGRPCEchoTestServer(t)
	_, tt, req := newGRPCLocalProtoRequest(t, protoPath)
	req.grpcAddress.Set(addr)
	req.grpcFullMethod.Set("demo.Echo/BidiStream")
	tt.Frame()
	if err := tt.Click("调用"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "start bidi stream", func() bool { return req.grpcStreaming.Peek() })
	req.grpcSection.Set(0)
	tt.Frame()
	for _, tc := range []struct{ send, expect string }{
		{`{"message":"first"}`, "echo:first"},
		{`{"message":"second"}`, "echo:second"},
	} {
		setGRPCMessage(req, tc.send)
		tt.Frame()
		if err := tt.Click("发送"); err != nil {
			t.Fatal(err)
		}
		waitForUI(t, tt, "bidi round trip", func() bool {
			live := req.live.Peek()
			return live != nil && live.ed != nil && strings.Contains(live.ed.Buffer.String(), tc.expect)
		})
		if !req.grpcStreaming.Peek() {
			t.Fatal("bidi session ended before End Stream")
		}
	}
	if err := tt.Click("结束流"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "finish bidi stream", func() bool {
		return !req.grpcStreaming.Peek() && req.live.Peek() != nil
	})
	live := req.live.Peek()
	if live.status != 0 || strings.Count(live.body, "↑") != 2 || strings.Count(live.body, "↓") != 2 {
		t.Errorf("bidi timeline = %+v", live)
	}
}

func TestGRPCStreamSessionCancel(t *testing.T) {
	addr, protoPath := newGRPCEchoTestServer(t)
	_, tt, req := newGRPCLocalProtoRequest(t, protoPath)
	req.grpcAddress.Set(addr)
	req.grpcFullMethod.Set("demo.Echo/BidiStream")
	tt.Frame()
	if err := tt.Click("调用"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "start bidi stream", func() bool { return req.grpcStreaming.Peek() })
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if req.grpcStreaming.Peek() || req.grpcCalling.Peek() {
		t.Fatal("stream session still active after cancel")
	}
	if got := req.sendErr.Peek(); got != locales.Msg0241() {
		t.Errorf("cancel error = %q", got)
	}
}
