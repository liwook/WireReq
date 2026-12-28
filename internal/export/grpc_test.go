package export

import (
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func grpcTestTree() []workspace.Node {
	httpReq := workspace.Request{
		ID: "http_1", Name: "登录", Kind: workspace.KindHTTP, Method: "POST",
		URL: "https://api.example.com/login", Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"a":1}`},
	}
	grpcReq := workspace.Request{
		ID: "grpc_1", Name: "健康检查", Kind: workspace.KindGRPC,
		GRPC: &workspace.GRPCRequest{
			Address:     "localhost:50051",
			ProtoSource: workspace.ProtoReflection,
			Service:     "grpc.health.v1.Health",
			Method:      "Check",
			MessageJSON: `{"service":"demo"}`,
			Metadata:    []workspace.KV{{Enabled: true, Key: "x-token", Value: "literal-secret"}},
		},
	}
	return []workspace.Node{{
		ID: "col", Kind: workspace.NodeCollection, Name: "混合",
		Children: []workspace.Node{
			{ID: "http_1", Kind: workspace.NodeRequest, Name: "登录", Request: &httpReq},
			{ID: "grpc_1", Kind: workspace.NodeRequest, Name: "健康检查", Request: &grpcReq},
		},
	}}
}

func TestGRPCRequestsAreSkippedInHTTPExports(t *testing.T) {
	curl, err := CURL(grpcTestTree(), "混合")
	if err != nil {
		t.Fatal(err)
	}
	if curl.Exported != 1 || curl.SkippedGRPC != 1 {
		t.Fatalf("curl summary = %+v", curl)
	}
	if strings.Contains(string(curl.Data), "健康检查") || strings.Contains(string(curl.Data), "literal-secret") {
		t.Errorf("curl leaked gRPC request: %s", curl.Data)
	}

	postman, err := Postman(grpcTestTree(), "混合")
	if err != nil {
		t.Fatal(err)
	}
	if postman.Exported != 1 || postman.SkippedGRPC != 1 || strings.Contains(string(postman.Data), "literal-secret") {
		t.Fatalf("postman summary = %+v data=%s", postman, postman.Data)
	}

	openapi, err := OpenAPI(grpcTestTree(), "混合")
	if err != nil {
		t.Fatal(err)
	}
	if openapi.Exported != 1 || openapi.SkippedGRPC != 1 || strings.Contains(string(openapi.Data), "literal-secret") {
		t.Fatalf("openapi summary = %+v data=%s", openapi, openapi.Data)
	}
}
