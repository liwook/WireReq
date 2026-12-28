package graphql

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func TestPayload(t *testing.T) {
	cases := []struct {
		name    string
		body    workspace.Body
		want    string
		wantErr error
	}{
		{
			name: "query only",
			body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
				Query: "{ hello }",
			}},
			want: `{"query":"{ hello }"}`,
		},
		{
			name: "query variables and operation",
			body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
				Query:     "query Get($id: ID!) { user(id: $id) { name } }",
				Variables: `{"id": "42", "nested": {"a": [1, 2]}}`,
				Operation: "Get",
			}},
			want: `{"operationName":"Get","query":"query Get($id: ID!) { user(id: $id) { name } }","variables":{"id":"42","nested":{"a":[1,2]}}}`,
		},
		{
			name: "variable values with quotes are escaped",
			body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
				Query:     "query Q($name: String) { hello(name: $name) }",
				Variables: `{"name": "Ada \"Lovelace\"\nline2"}`,
			}},
			want: `{"query":"query Q($name: String) { hello(name: $name) }","variables":{"name":"Ada \"Lovelace\"\nline2"}}`,
		},
		{
			name:    "empty query",
			body:    workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{Query: "  \n "}},
			wantErr: ErrEmptyQuery,
		},
		{
			name:    "missing graphql body",
			body:    workspace.Body{Mode: workspace.BodyGraphQL},
			wantErr: ErrEmptyQuery,
		},
		{
			name: "variables not an object",
			body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
				Query: "{ hello }", Variables: `["a"]`,
			}},
			wantErr: ErrInvalidVariables,
		},
		{
			name: "variables invalid json",
			body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
				Query: "{ hello }", Variables: `{"id": `,
			}},
			wantErr: ErrInvalidVariables,
		},
		{
			name: "variables null",
			body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
				Query: "{ hello }", Variables: `null`,
			}},
			wantErr: ErrInvalidVariables,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Payload(tc.body)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("payload = %s, want %s", got, tc.want)
			}
			if !json.Valid(got) {
				t.Errorf("payload is not valid JSON: %s", got)
			}
		})
	}
}

func TestPayloadEscapesQuotesFromInterpolatedValues(t *testing.T) {
	// Interpolation happens before payload assembly: raw text containing
	// quotes and newlines must not break the resulting JSON object.
	name := "Ada \"Lovelace\"\n& <tag>"
	vars, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		t.Fatal(err)
	}
	body := workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
		Query:     "query Q($name: String) { hello(name: $name) }",
		Variables: string(vars),
	}}
	raw, err := Payload(body)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	decodedVars := decoded["variables"].(map[string]any)
	if decodedVars["name"] != name {
		t.Errorf("variable name = %q, want %q", decodedVars["name"], name)
	}
}
