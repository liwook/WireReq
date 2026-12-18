package openapi

import (
	"encoding/json"
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func TestImportJSON31(t *testing.T) {
	data := []byte(`{
	  "openapi": "3.1.0",
	  "info": {"title": "Demo API"},
	  "servers": [{"url": "https://api.example.com/v1/"}],
	  "paths": {
	    "/users/{id}": {
	      "parameters": [
	        {"name": "id", "in": "path", "required": true, "schema": {"type": "string", "example": "path-level"}}
	      ],
	      "get": {
	        "summary": "Get user",
	        "parameters": [
	          {"name": "id", "in": "path", "required": true, "schema": {"type": "string", "example": "42"}},
	          {"name": "q", "in": "query", "schema": {"type": "string", "enum": ["a", "b"]}},
	          {"name": "X-Trace", "in": "header", "schema": {"type": "string"}}
	        ]
	      },
	      "put": {
	        "summary": "Update user",
	        "requestBody": {
	          "content": {
	            "application/json": {
	              "schema": {"$ref": "#/components/schemas/UserUpdate"}
	            }
	          }
	        }
	      }
	    },
	    "/ping": {"get": {"operationId": "ping"}}
	  },
	  "components": {
	    "schemas": {
	      "UserUpdate": {
	        "type": "object",
	        "properties": {
	          "name": {"type": "string"},
	          "age": {"type": "integer"},
	          "active": {"type": "boolean"},
	          "tags": {"type": "array", "items": {"type": "string"}}
	        }
	      }
	    }
	  }
	}`)
	collection, err := Import(data)
	if err != nil {
		t.Fatal(err)
	}
	if collection.Name != "Demo API" || collection.ID == "" {
		t.Fatalf("collection = %+v", collection)
	}
	if len(collection.Children) != 3 {
		t.Fatalf("requests = %d, want 3", len(collection.Children))
	}
	ping := findRequest(t, collection, "ping")
	if ping.Method != "GET" || ping.URL != "https://api.example.com/v1/ping" {
		t.Fatalf("ping = %+v", ping)
	}

	getUser := findRequest(t, collection, "Get user")
	if getUser.Method != "GET" || getUser.URL != "https://api.example.com/v1/users/{id}" {
		t.Fatalf("get user = %+v", getUser)
	}
	if len(getUser.PathParams) != 1 || getUser.PathParams[0].Value != "42" {
		t.Fatalf("path params = %+v", getUser.PathParams)
	}
	if len(getUser.QueryParams) != 1 || getUser.QueryParams[0].Key != "q" || getUser.QueryParams[0].Value != "a" {
		t.Fatalf("query params = %+v", getUser.QueryParams)
	}
	if len(getUser.Headers) != 1 || getUser.Headers[0].Key != "X-Trace" {
		t.Fatalf("headers = %+v", getUser.Headers)
	}

	update := findRequest(t, collection, "Update user")
	if update.Method != "PUT" || update.Body.Mode != workspace.BodyJSON {
		t.Fatalf("update = %+v", update)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(update.Body.Text), &body); err != nil {
		t.Fatalf("body = %q: %v", update.Body.Text, err)
	}
	if body["name"] != "" || body["age"] != float64(0) || body["active"] != false {
		t.Fatalf("body = %#v", body)
	}
	tags, ok := body["tags"].([]any)
	if !ok || len(tags) != 1 || tags[0] != "" {
		t.Fatalf("body tags = %#v", body["tags"])
	}
}

func TestImportYAML30(t *testing.T) {
	data := []byte(`openapi: 3.0.3
info:
  title: YAML API
paths:
  /health:
    get:
      summary: Health
      parameters:
        - name: verbose
          in: query
          schema:
            type: boolean
`)
	collection, err := Import(data)
	if err != nil {
		t.Fatal(err)
	}
	if collection.Name != "YAML API" || len(collection.Children) != 1 {
		t.Fatalf("collection = %+v", collection)
	}
	request := collection.Children[0].Request
	if request == nil {
		t.Fatal("request node has no request")
	}
	if request.Name != "Health" || request.URL != "/health" {
		t.Fatalf("request = %+v", request)
	}
	if len(request.QueryParams) != 1 || request.QueryParams[0].Value != "false" {
		t.Fatalf("query params = %+v", request.QueryParams)
	}
}

func TestImportRejectsUnsupportedVersions(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"swagger", `{"swagger":"2.0","info":{"title":"Old"},"paths":{}}`},
		{"future", `{"openapi":"3.2.0","info":{"title":"Future"},"paths":{}}`},
		{"missing", `{"info":{"title":"None"},"paths":{}}`},
		{"no operations", `{"openapi":"3.1.0","info":{"title":"Empty"},"paths":{}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Import([]byte(tc.data)); err == nil {
				t.Fatal("import succeeded")
			}
		})
	}
}

func findRequest(t *testing.T, collection workspace.Node, name string) workspace.Request {
	t.Helper()
	for _, node := range collection.Children {
		if node.Request != nil && node.Request.Name == name {
			return *node.Request
		}
	}
	t.Fatalf("request %q not found", name)
	return workspace.Request{}
}
