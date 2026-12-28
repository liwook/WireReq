package cli

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type cliHealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
}

func (s *cliHealthServer) Check(_ context.Context, _ *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
}

const cliHealthProto = `syntax = "proto3";
package grpc.health.v1;
message HealthCheckRequest { string service = 1; }
message HealthCheckResponse {
  enum ServingStatus { UNKNOWN = 0; SERVING = 1; NOT_SERVING = 2; SERVICE_UNKNOWN = 3; }
  ServingStatus status = 1;
}
service Health { rpc Check(HealthCheckRequest) returns (HealthCheckResponse); }
`

func newGRPCTestWorkspace(t *testing.T, address string) string {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ws := workspace.Workspace{
		SchemaVersion: workspace.SchemaVersion,
		Nodes: []workspace.Node{{
			ID: "col-1", Kind: workspace.NodeCollection, Name: "默认集合",
			Children: []workspace.Node{{
				ID: "grpc-1", Kind: workspace.NodeRequest, Name: "健康检查",
				Request: &workspace.Request{
					ID: "grpc-1", Name: "健康检查", Kind: workspace.KindGRPC,
					GRPC: &workspace.GRPCRequest{
						Address:     address,
						ProtoSource: workspace.ProtoReflection,
						Service:     "grpc.health.v1.Health",
						Method:      "Check",
						MessageJSON: `{"service":"{{svc}}"}`,
						Metadata:    []workspace.KV{{Enabled: true, Key: "x-token", Value: "literal-secret"}},
					},
				},
			}},
		}},
		Environments: []workspace.Environment{{
			ID: "env-1", Name: "dev",
			Variables: []workspace.Variable{{Name: "svc", Value: "demo"}},
		}},
		ActiveEnvironment: "env-1",
	}
	if err := st.Save(ws); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCLIGRPC(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, &cliHealthServer{})
	reflection.Register(srv)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(func() { srv.Stop(); _ = lis.Close() })

	dir := newGRPCTestWorkspace(t, lis.Addr().String())

	code, res, _ := runCLI("list", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("list code=%d res=%v", code, res)
	}
	items := res["data"].([]any)
	first := items[0].(map[string]any)
	if first["kind"] != "grpc" || first["method"] != "GRPC" {
		t.Errorf("list item = %v", first)
	}

	code, res, _ = runCLI("get", "grpc-1", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("get code=%d res=%v", code, res)
	}
	data := res["data"].(map[string]any)
	if strings.Contains(data["grpc"].(map[string]any)["metadata"].([]any)[0].(map[string]any)["value"].(string), "literal-secret") {
		t.Errorf("get leaked literal metadata secret: %v", data["grpc"])
	}
	vars := data["variables"].([]any)
	if !strings.Contains(vars[0].(string), "svc") {
		t.Errorf("variables = %v", vars)
	}

	code, res, _ = runCLI("send", "grpc-1", "--data-dir", dir)
	if code != 0 || res["ok"] != true {
		t.Fatalf("send code=%d res=%v", code, res)
	}
	send := res["data"].(map[string]any)
	if send["status"] != float64(0) || !strings.Contains(send["body"].(string), "SERVING") {
		t.Fatalf("send data = %v", send)
	}

	protoDir := t.TempDir()
	protoPath := filepath.Join(protoDir, "health.proto")
	if err := os.WriteFile(protoPath, []byte(cliHealthProto), 0o600); err != nil {
		t.Fatal(err)
	}
	code, res, _ = runCLI("send", "grpc-1", "--data-dir", dir, "--proto", protoPath, "--plaintext")
	if code != 0 || res["ok"] != true || !strings.Contains(res["data"].(map[string]any)["body"].(string), "SERVING") {
		t.Fatalf("local proto send code=%d res=%v", code, res)
	}
}
