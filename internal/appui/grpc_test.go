package appui

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func TestGRPCNewRequestAndPersistence(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("gRPC 请求"); err != nil {
		t.Fatal(err)
	}
	req := app.grpcActive.Peek()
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

	reloaded, err := New(Options{DataDir: app.store.Dir(), Secrets: newMemorySecrets()})
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.mode.Peek() != modeGRPC || len(reloaded.grpcTabs.Peek()) != 1 {
		t.Fatalf("restored mode = %d, tabs = %d", reloaded.mode.Peek(), len(reloaded.grpcTabs.Peek()))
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
	req := app.grpcActive.Peek()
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
	req := app.grpcActive.Peek()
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
	app.grpcProtoFilesDraft.Set(protoPath)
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
	req := app.grpcActive.Peek()
	tt.Frame()
	if err := tt.Click("Proto 来源"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("配置 Proto"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.grpcProtoOpen.Peek() {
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
	app.grpcProtoURLDraft.Set("127.0.0.1:50051")
	app.grpcProtoSecurityDraft.Set(grpcTLSMode)
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.grpcProtoOpen.Peek() {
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
	if !app.grpcProtoOpen.Peek() || app.grpcProtoErr.Get() == "" {
		t.Fatalf("empty file config should stay open with an error: open=%v err=%q", app.grpcProtoOpen.Peek(), app.grpcProtoErr.Get())
	}
	if err := tt.Click("使用服务器反射"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.grpcProtoErr.Get() != "" {
		t.Errorf("switching tabs should clear the error: %q", app.grpcProtoErr.Get())
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.grpcProtoOpen.Peek() || app.grpcProtoErr.Get() == "" {
		t.Fatalf("empty reflection config should stay open with an error: open=%v err=%q", app.grpcProtoOpen.Peek(), app.grpcProtoErr.Get())
	}
}

func TestGRPCSecurityDropdownCompact(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.newRequest(modeGRPC)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "使用 TLS")
	if !ok {
		t.Fatal("security select not found")
	}
	if info.Bounds.W > 100 {
		t.Errorf("security select width = %v, want <= 100", info.Bounds.W)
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
	req := app.grpcActive.Peek()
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

func TestGRPCMethodBadgeHasColor(t *testing.T) {
	if methodColor("GRPC") == s.Palette.TextMuted {
		t.Fatal("gRPC badge falls back to muted text color")
	}
}
