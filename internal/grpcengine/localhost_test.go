package grpcengine

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type fastHealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
}

func (s *fastHealthServer) Check(context.Context, *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
}

// TestLocalhostDialDoesNotBackoff guards against Windows' localhost resolving
// to ::1 first while the server listens on 127.0.0.1 only: gRPC's DNS resolver
// can back off for ~11 seconds before trying IPv4.
func TestLocalhostDialDoesNotBackoff(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, &fastHealthServer{})
	reflection.Register(srv)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(func() { srv.Stop(); _ = lis.Close() })

	_, port, _ := net.SplitHostPort(lis.Addr().String())
	client := New(Options{})
	spec := &workspace.GRPCRequest{
		Address:     "localhost:" + port,
		ProtoSource: workspace.ProtoReflection,
		Service:     "grpc.health.v1.Health",
		Method:      "Check",
		MessageJSON: `{"service":"demo"}`,
	}
	start := time.Now()
	if _, err := client.Methods(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	resp, err := client.Invoke(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 0 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("localhost discovery+invoke took %v, want < 2s", elapsed)
	}
}
