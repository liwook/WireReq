package export

import (
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/postman"
	"github.com/liwook/WireReq/internal/workspace"
)

func postmanTestTree() []workspace.Node {
	request := workspace.Request{
		ID: "req_1", Name: "登录", Kind: workspace.KindHTTP,
		Method: "POST", URL: "https://api.example.com/v1/login",
		QueryParams: []workspace.KV{{Enabled: true, Key: "from", Value: "app"}},
		Headers:     []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
		Body:        workspace.Body{Mode: workspace.BodyJSON, Text: `{"user":"demo"}`},
		Auth: workspace.Auth{
			Type:  workspace.AuthBearer,
			Token: workspace.SensitiveValue{SecretRef: "auth/req_1/token"},
		},
		ResponseVariants: []workspace.ResponseVariant{{
			ID: "variant_1", Name: "成功", Status: 200,
			Body: `{"ok":true}`, SavedAt: time.Time{},
		}},
	}
	wsRequest := workspace.Request{
		ID: "ws_1", Name: "通知", Kind: workspace.KindWebSocket, URL: "wss://api.example.com/ws",
	}
	return []workspace.Node{{
		ID: "col_1", Kind: workspace.NodeCollection, Name: "示例项目",
		Children: []workspace.Node{{
			ID: "folder_1", Kind: workspace.NodeFolder, Name: "用户",
			Children: []workspace.Node{
				{ID: "req_1", Kind: workspace.NodeRequest, Name: "登录", Request: &request},
				{ID: "ws_1", Kind: workspace.NodeRequest, Name: "通知", Request: &wsRequest},
			},
		}},
	}}
}

func TestPostmanExportRoundTrip(t *testing.T) {
	result, err := Postman(postmanTestTree(), "示例项目")
	if err != nil {
		t.Fatal(err)
	}
	if result.Exported != 1 || result.SkippedWS != 1 {
		t.Fatalf("summary = %+v", result)
	}
	if result.Filename != "示例项目.postman_collection.json" {
		t.Errorf("filename = %q", result.Filename)
	}

	imported, err := postman.Import(result.Data)
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if imported.Root.Name != "示例项目" {
		t.Fatalf("collection name = %q", imported.Root.Name)
	}
	var folder workspace.Node
	for _, node := range imported.Root.Children {
		if node.Name == "用户" {
			folder = node
		}
	}
	if folder.Kind != workspace.NodeFolder || len(folder.Children) != 1 {
		t.Fatalf("imported folder = %+v", imported.Root.Children)
	}
	request := folder.Children[0].Request
	if request == nil || request.Name != "登录" || request.Method != "POST" {
		t.Fatalf("imported request = %+v", request)
	}
	if request.URL != "https://api.example.com/v1/login" || len(request.QueryParams) != 1 || request.QueryParams[0].Value != "app" {
		t.Fatalf("url/query = %q %+v", request.URL, request.QueryParams)
	}
	if request.Auth.Token.Value != "{{token}}" || request.Auth.Token.SecretRef != "" {
		t.Errorf("auth = %+v", request.Auth)
	}
	if request.Body.Mode != workspace.BodyJSON || request.Body.Text != `{"user":"demo"}` {
		t.Errorf("body = %+v", request.Body)
	}
	if len(request.ResponseVariants) != 1 || request.ResponseVariants[0].Body != `{"ok":true}` {
		t.Errorf("responses = %+v", request.ResponseVariants)
	}
}
