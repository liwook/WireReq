package export

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/openapi"
)

func TestOpenAPIExportRoundTrip(t *testing.T) {
	result, err := OpenAPI(postmanTestTree(), "示例项目")
	if err != nil {
		t.Fatal(err)
	}
	if result.Exported != 1 || result.SkippedWS != 1 || result.SkippedAuth != 1 {
		t.Fatalf("summary = %+v", result)
	}
	if len(result.Notes) < 2 {
		t.Fatalf("notes = %v", result.Notes)
	}

	var doc map[string]any
	if err := json.Unmarshal(result.Data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["openapi"] != "3.1.0" {
		t.Errorf("openapi = %v", doc["openapi"])
	}
	paths, ok := doc["paths"].(map[string]any)
	if !ok || paths["/v1/login"] == nil {
		t.Fatalf("paths = %v", doc["paths"])
	}

	imported, err := openapi.Import(result.Data)
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if imported.Name != "示例项目" || len(imported.Children) != 1 {
		t.Fatalf("imported collection = %+v", imported)
	}
	request := imported.Children[0].Request
	if request == nil || request.Name != "登录" || request.Method != "POST" {
		t.Fatalf("imported request = %+v", request)
	}
	if request.URL != "https://api.example.com/v1/login" {
		t.Errorf("imported URL = %q", request.URL)
	}
	if len(request.QueryParams) != 1 || request.QueryParams[0].Key != "from" {
		t.Errorf("query params = %+v", request.QueryParams)
	}
	if !strings.Contains(request.Body.Text, "demo") {
		t.Errorf("body = %+v", request.Body)
	}
}
