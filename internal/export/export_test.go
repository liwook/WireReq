package export

import (
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func testTree() []workspace.Node {
	secret := workspace.Request{
		ID: "req_1", Name: "登录", Kind: workspace.KindHTTP,
		Auth: workspace.Auth{
			Type:        workspace.AuthBearer,
			Token:       workspace.SensitiveValue{SecretRef: "auth/req_1/token"},
			APIKeyValue: workspace.SensitiveValue{Value: "plain-key"},
		},
	}
	placeholder := workspace.Request{
		ID: "req_2", Name: "Ping", Kind: workspace.KindHTTP,
		Auth: workspace.Auth{
			Type:  workspace.AuthBearer,
			Token: workspace.SensitiveValue{Value: "{{token}}"},
		},
	}
	return []workspace.Node{{
		ID: "col_1", Kind: workspace.NodeCollection, Name: "示例",
		Children: []workspace.Node{
			{
				ID: "folder_1", Kind: workspace.NodeFolder, Name: "用户",
				Children: []workspace.Node{
					{ID: "req_1", Kind: workspace.NodeRequest, Name: "登录", Request: &secret},
					{ID: "req_2", Kind: workspace.NodeRequest, Name: "Ping", Request: &placeholder},
				},
			},
		},
	}}
}

func TestSelectScope(t *testing.T) {
	all, err := SelectScope(testTree(), Scope{Kind: ScopeAll})
	if err != nil || len(all) != 1 {
		t.Fatalf("all scope = %v, %v", all, err)
	}
	for _, tc := range []struct {
		kind   string
		id     string
		wantID string
	}{
		{ScopeCollection, "col_1", "col_1"},
		{ScopeFolder, "folder_1", "folder_1"},
		{ScopeRequest, "req_2", "req_2"},
	} {
		selected, err := SelectScope(testTree(), Scope{Kind: tc.kind, NodeID: tc.id})
		if err != nil || len(selected) != 1 || selected[0].ID != tc.wantID {
			t.Errorf("SelectScope(%s, %s) = %+v, %v", tc.kind, tc.id, selected, err)
		}
	}
	if _, err := SelectScope(testTree(), Scope{Kind: ScopeFolder, NodeID: "missing"}); err == nil {
		t.Error("missing scope should fail")
	}
}

func TestSelectScopeSelectedRequests(t *testing.T) {
	selected, err := SelectScope(testTree(), Scope{Kind: ScopeSelected, NodeIDs: []string{"req_2"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 1 || selected[0].ID != "col_1" || len(selected[0].Children) != 1 {
		t.Fatalf("selected tree = %+v", selected)
	}
	folder := selected[0].Children[0]
	if folder.ID != "folder_1" || len(folder.Children) != 1 || folder.Children[0].ID != "req_2" {
		t.Fatalf("selected folder = %+v", folder)
	}
	if _, err := SelectScope(testTree(), Scope{Kind: ScopeSelected}); err == nil {
		t.Error("empty selection should fail")
	}
}

func TestSanitizedReplacesSecretsWithoutMutatingSource(t *testing.T) {
	nodes := Sanitized(testTree())
	request := nodes[0].Children[0].Children[0].Request
	if request.Auth.Token.Value != "{{token}}" || request.Auth.Token.SecretRef != "" {
		t.Fatalf("token = %+v", request.Auth.Token)
	}
	if request.Auth.APIKeyValue.Value != "{{apiKey}}" {
		t.Fatalf("api key = %+v", request.Auth.APIKeyValue)
	}
	placeholder := nodes[0].Children[0].Children[1].Request
	if placeholder.Auth.Token.Value != "{{token}}" {
		t.Fatalf("existing placeholder changed: %+v", placeholder.Auth.Token)
	}

	original := testTree()[0].Children[0].Children[0].Request
	if original.Auth.Token.SecretRef != "auth/req_1/token" || original.Auth.APIKeyValue.Value != "plain-key" {
		t.Error("source request was mutated")
	}
}

func TestSafeFilename(t *testing.T) {
	if got := SafeFilename("beyond项目 / applet"); got != "beyond项目 _ applet" {
		t.Errorf("SafeFilename = %q", got)
	}
	if got := SafeFilename("  "); got != "export" {
		t.Errorf("empty name = %q", got)
	}
}
