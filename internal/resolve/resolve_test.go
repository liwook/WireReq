package resolve

import (
	"errors"
	"strings"
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func TestRequestExpandsAllFields(t *testing.T) {
	values := map[string]string{
		"host": "api.example.com", "userId": "42",
		"qName": "source", "qVal": "web",
		"hName": "Trace", "hVal": "abc123",
		"user": "Ada", "pass": "s3cret",
		"bodyName": "Ada Lovelace", "proto": "json",
	}
	spec := workspace.Request{
		Kind:   workspace.KindHTTP,
		Method: "POST",
		URL:    "https://{{host}}/v1/{id}",
		PathParams: []workspace.KV{
			{Enabled: true, Key: "id", Value: "{{userId}}"},
			{Enabled: false, Key: "unused", Value: "{{notDefined}}"},
		},
		QueryParams: []workspace.KV{
			{Enabled: true, Key: "q-{{qName}}", Value: "{{qVal}}"},
			{Enabled: false, Key: "{{notDefined}}", Value: "{{notDefined}}"},
		},
		Headers: []workspace.KV{
			{Enabled: true, Key: "X-{{hName}}", Value: "{{hVal}}"},
			{Enabled: false, Key: "{{notDefined}}", Value: "{{notDefined}}"},
		},
		Subprotocol: "{{proto}}",
		Auth: workspace.Auth{
			Type:     workspace.AuthBasic,
			Username: "{{user}}",
			Password: workspace.SensitiveValue{Value: "{{pass}}"},
		},
		Body: workspace.Body{
			Mode: workspace.BodyJSON,
			Text: `{"name":"{{bodyName}}"}`,
			Form: []workspace.KV{
				{Enabled: true, Key: "{{notDefined}}", Value: "{{notDefined}}"},
			},
			Multipart: []workspace.MultipartPart{
				{Enabled: true, Name: "{{notDefined}}", Value: "{{notDefined}}"},
			},
			FilePath: "{{notDefined}}",
		},
	}

	resolved, err := Request(spec, values, nil)
	if err != nil {
		t.Fatal(err)
	}
	if spec.URL != "https://{{host}}/v1/{id}" {
		t.Errorf("resolution mutated the input request URL: %q", spec.URL)
	}
	if resolved.URL != "https://api.example.com/v1/{id}" {
		t.Errorf("resolved URL = %q", resolved.URL)
	}
	if resolved.PathParams[0].Value != "42" || resolved.PathParams[1].Value != "{{notDefined}}" {
		t.Errorf("path params = %+v", resolved.PathParams)
	}
	if resolved.QueryParams[0].Key != "q-source" || resolved.QueryParams[0].Value != "web" {
		t.Errorf("query params = %+v", resolved.QueryParams)
	}
	if resolved.Headers[0].Key != "X-Trace" || resolved.Headers[0].Value != "abc123" {
		t.Errorf("headers = %+v", resolved.Headers)
	}
	if resolved.Auth.Username != "Ada" || resolved.Auth.Password.Value != "s3cret" {
		t.Errorf("auth = %+v", resolved.Auth)
	}
	if resolved.Subprotocol != "json" {
		t.Errorf("subprotocol = %q", resolved.Subprotocol)
	}
	if resolved.Body.Text != `{"name":"Ada Lovelace"}` {
		t.Errorf("body text = %q", resolved.Body.Text)
	}
	if resolved.Body.Form[0].Key != "{{notDefined}}" || resolved.Body.Multipart[0].Name != "{{notDefined}}" || resolved.Body.FilePath != "{{notDefined}}" {
		t.Errorf("inactive body fields were resolved: %+v", resolved.Body)
	}
}

func TestRequestBodyModes(t *testing.T) {
	values := map[string]string{
		"whole": "world", "formKey": "field", "formVal": "value",
		"partName": "comment", "partVal": "hello", "partType": "text/plain",
		"partFile": "avatar.png",
	}
	text, err := Request(workspace.Request{
		URL:  "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyText, Text: "hello {{whole}}"},
	}, values, nil)
	if err != nil || text.Body.Text != "hello world" {
		t.Fatalf("text body = %+v, err = %v", text.Body, err)
	}

	form, err := Request(workspace.Request{
		URL: "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyForm, Form: []workspace.KV{
			{Enabled: true, Key: "{{formKey}}", Value: "{{formVal}}"},
			{Enabled: false, Key: "{{formKey}}", Value: "{{formVal}}"},
		}},
	}, values, nil)
	if err != nil || form.Body.Form[0].Key != "field" || form.Body.Form[0].Value != "value" {
		t.Fatalf("form row = %+v, err = %v", form.Body.Form, err)
	}
	if form.Body.Form[1].Key != "{{formKey}}" {
		t.Errorf("disabled form row was resolved: %+v", form.Body.Form[1])
	}

	multipart, err := Request(workspace.Request{
		URL: "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyMultipart, Multipart: []workspace.MultipartPart{
			{Enabled: true, Kind: "text", Name: "{{partName}}", Value: "{{partVal}}", FilePath: "{{notDefined}}", ContentType: "{{partType}}"},
			{Enabled: true, Kind: "file", Name: "upload", Value: "{{notDefined}}", FilePath: "{{partFile}}", ContentType: "{{partType}}"},
			{Enabled: false, Kind: "text", Name: "{{notDefined}}"},
		}},
	}, values, nil)
	if err != nil {
		t.Fatal(err)
	}
	textPart := multipart.Body.Multipart[0]
	if textPart.Name != "comment" || textPart.Value != "hello" || textPart.ContentType != "text/plain" || textPart.FilePath != "{{notDefined}}" {
		t.Errorf("text multipart part = %+v", textPart)
	}
	filePart := multipart.Body.Multipart[1]
	if filePart.FilePath != "avatar.png" || filePart.ContentType != "text/plain" || filePart.Value != "{{notDefined}}" {
		t.Errorf("file multipart part = %+v", filePart)
	}
	if multipart.Body.Multipart[2].Name != "{{notDefined}}" {
		t.Errorf("disabled multipart part was resolved: %+v", multipart.Body.Multipart[2])
	}

	binary, err := Request(workspace.Request{
		URL:  "https://example.com/",
		Body: workspace.Body{Mode: workspace.BodyBinary, FilePath: "{{partFile}}"},
	}, values, nil)
	if err != nil || binary.Body.FilePath != "avatar.png" {
		t.Fatalf("binary file path = %q, err = %v", binary.Body.FilePath, err)
	}
}

func TestRequestUndefinedVariable(t *testing.T) {
	cases := []struct {
		name  string
		spec  workspace.Request
		where string
	}{
		{"URL", workspace.Request{URL: "https://{{missing}}/"}, "URL"},
		{"query", workspace.Request{URL: "https://example.com/", QueryParams: []workspace.KV{{Enabled: true, Key: "q", Value: "{{missing}}"}}}, "query parameters row 1 value"},
		{"body", workspace.Request{URL: "https://example.com/", Body: workspace.Body{Mode: workspace.BodyJSON, Text: `{"value":"{{missing}}"}`}}, "request body"},
		{"subprotocol", workspace.Request{URL: "ws://example.com/", Subprotocol: "{{missing}}"}, "WebSocket subprotocol"},
		{"multipart file", workspace.Request{URL: "https://example.com/", Body: workspace.Body{Mode: workspace.BodyMultipart, Multipart: []workspace.MultipartPart{
			{Enabled: true, Kind: "file", Name: "file", FilePath: "{{missing}}"},
		}}}, "multipart field 1 file path"},
		{"graphql query", workspace.Request{URL: "https://example.com/", Body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
			Query: "{{missing}}",
		}}}, "GraphQL query"},
		{"graphql variables", workspace.Request{URL: "https://example.com/", Body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
			Variables: `{"id":"{{missing}}"}`,
		}}}, "GraphQL variables"},
		{"graphql operation", workspace.Request{URL: "https://example.com/", Body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: &workspace.GraphQLBody{
			Operation: "{{missing}}",
		}}}, "GraphQL operation name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Request(tc.spec, nil, nil)
			var missing *UndefinedVariableError
			if !errors.As(err, &missing) || !errors.Is(err, ErrUndefinedVariable) {
				t.Fatalf("err = %v, want UndefinedVariableError", err)
			}
			if missing.Name != "missing" || missing.Where != tc.where {
				t.Errorf("error = %q / %q, want %q / missing", missing.Where, missing.Name, tc.where)
			}
			if !strings.Contains(err.Error(), "{{missing}}") {
				t.Errorf("error = %q, want variable name", err)
			}
		})
	}
}

func TestRequestResolvesGraphQLBodyWithoutAliasing(t *testing.T) {
	original := &workspace.GraphQLBody{
		Query:     "query Q($id: ID!) { user(id: $id) { name } }",
		Variables: `{"id": "{{userId}}"}`,
		Operation: "{{op}}",
	}
	spec := workspace.Request{
		URL:  "https://{{host}}/graphql",
		Body: workspace.Body{Mode: workspace.BodyGraphQL, GraphQL: original},
	}
	resolved, err := Request(spec, map[string]string{"host": "api.example.com", "userId": "42", "op": "Q"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.URL != "https://api.example.com/graphql" {
		t.Errorf("URL = %q", resolved.URL)
	}
	if resolved.Body.GraphQL == original {
		t.Fatal("resolution aliased the input GraphQL body")
	}
	if resolved.Body.GraphQL.Variables != `{"id": "42"}` || resolved.Body.GraphQL.Operation != "Q" {
		t.Errorf("resolved GraphQL = %+v", resolved.Body.GraphQL)
	}
	if original.Variables != `{"id": "{{userId}}"}` || original.Operation != "{{op}}" {
		t.Errorf("resolution mutated the input GraphQL body: %+v", original)
	}
}

func TestRequestCustomLabelsAndAuth(t *testing.T) {
	labels := DefaultLabels()
	labels.BearerToken = "token-field"
	_, err := Request(workspace.Request{
		URL:  "https://example.com/",
		Auth: workspace.Auth{Type: workspace.AuthBearer, Token: workspace.SensitiveValue{Value: "{{missing}}"}},
	}, nil, &labels)
	var missing *UndefinedVariableError
	if !errors.As(err, &missing) || missing.Where != "token-field" {
		t.Fatalf("err = %v, want custom label token-field", err)
	}
}
