package export

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/postman"
	"github.com/liwook/WireReq/internal/workspace"
)

func graphqlTestTree() []workspace.Node {
	req := workspace.Request{
		ID: "gql-1", Name: "查询用户", Kind: workspace.KindHTTP,
		Method: "POST", URL: "https://api.example.com/graphql",
		Headers: []workspace.KV{{Enabled: true, Key: "Content-Type", Value: "application/json"}},
		Body: workspace.Body{
			Mode: workspace.BodyGraphQL,
			GraphQL: &workspace.GraphQLBody{
				Query:     "query Q($id: ID!) { user(id: $id) { name } }",
				Variables: `{"id": "42", "password": "s3cret"}`,
				Operation: "Q",
			},
		},
	}
	return []workspace.Node{{
		ID: "col", Kind: workspace.NodeCollection, Name: "GQL",
		Children: []workspace.Node{{ID: "gql-1", Kind: workspace.NodeRequest, Name: "查询用户", Request: &req}},
	}}
}

func TestGraphQLPostmanRoundTripAndSanitization(t *testing.T) {
	result, err := Postman(graphqlTestTree(), "GQL")
	if err != nil {
		t.Fatal(err)
	}
	if result.Exported != 1 || result.SkippedWS != 0 {
		t.Fatalf("summary = %+v", result)
	}
	if strings.Contains(string(result.Data), "s3cret") {
		t.Fatalf("Postman export leaked literal secret: %s", result.Data)
	}

	imported, err := postman.Import(result.Data)
	if err != nil {
		t.Fatal(err)
	}
	if len(imported.Root.Children) != 1 {
		t.Fatalf("imported children = %+v", imported.Root.Children)
	}
	body := imported.Root.Children[0].Request.Body
	if body.Mode != workspace.BodyGraphQL || body.GraphQL == nil {
		t.Fatalf("imported body = %+v", body)
	}
	if body.GraphQL.Query != "query Q($id: ID!) { user(id: $id) { name } }" ||
		body.GraphQL.Variables != `{"id": "42", "password": "{{token}}"}` {
		t.Errorf("imported GraphQL = %+v", body.GraphQL)
	}
}

func TestGraphQLCURLExport(t *testing.T) {
	result, err := CURL(graphqlTestTree(), "GQL")
	if err != nil {
		t.Fatal(err)
	}
	text := string(result.Data)
	for _, want := range []string{
		"Content-Type: application/json",
		`"operationName":"Q"`,
		`"query":"query Q($id: ID!) { user(id: $id) { name } }"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("cURL missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "s3cret") {
		t.Errorf("cURL leaked literal secret:\n%s", text)
	}
}

func TestGraphQLOpenAPIExport(t *testing.T) {
	result, err := OpenAPI(graphqlTestTree(), "GQL")
	if err != nil {
		t.Fatal(err)
	}
	if result.Exported != 1 {
		t.Fatalf("summary = %+v", result)
	}
	var doc map[string]any
	if err := json.Unmarshal(result.Data, &doc); err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(map[string]any)
	post := paths["/graphql"].(map[string]any)["post"].(map[string]any)
	content := post["requestBody"].(map[string]any)["content"].(map[string]any)
	example := content["application/json"].(map[string]any)["example"].(map[string]any)
	if example["operationName"] != "Q" {
		t.Errorf("example = %+v", example)
	}
	vars := example["variables"].(map[string]any)
	if vars["password"] != "{{token}}" || vars["id"] != "42" {
		t.Errorf("variables = %+v", vars)
	}
}
