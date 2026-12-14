package workspace

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestWorkspaceJSONRoundTrip(t *testing.T) {
	savedAt := time.Date(2026, 12, 14, 23, 30, 0, 0, time.UTC)
	in := Workspace{
		SchemaVersion: SchemaVersion,
		Collections: []Collection{{
			ID:   "col_1",
			Name: "示例项目",
			Folders: []Folder{{
				ID:   "folder_1",
				Name: "用户模块",
				Requests: []Request{{
					ID:          "req_1",
					Name:        "登录",
					Kind:        KindHTTP,
					Method:      "POST",
					URL:         "https://api.example.com/v1/login",
					PathParams:  []KV{{Enabled: true, Key: "id", Value: "42"}},
					QueryParams: []KV{{Enabled: true, Key: "source", Value: "web"}},
					Headers:     []KV{{Enabled: true, Key: "Accept", Value: "application/json"}},
					Body:        Body{Mode: BodyJSON, Text: `{"username":"demo"}`},
					Auth: Auth{
						Type:        AuthBearer,
						Token:       SensitiveValue{SecretRef: "auth/req_1/token"},
						Username:    "demo",
						Password:    SensitiveValue{Value: "{{password}}"},
						APIKeyName:  "X-API-Key",
						APIKeyValue: SensitiveValue{Value: "demo-key"},
						APIKeyIn:    APIKeyHeader,
					},
					ResponseVariants: []ResponseVariant{{
						ID: "variant_1", Name: "成功", Status: 200, DurationMS: 42,
						Size: 12, Truncated: true, ContentType: "application/json", Body: `{"ok":true}`, SavedAt: savedAt,
					}},
				}},
			}},
		}},
		Environments: []Environment{{
			ID: "env_dev", Name: "dev",
			Variables: []Variable{{ID: "var_token", Name: "token", Secret: true, SecretRef: "env/env_dev/var_token"}},
		}},
		ActiveEnvironment: "env_dev",
		History: []HistoryEntry{{
			ID: "history_1", RequestID: "req_1", Name: "登录", Method: "POST",
			URL: "https://api.example.com/v1/login", Status: 200, DurationMS: 42, At: savedAt,
		}},
	}

	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Workspace
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := len(out.Collections), 1; got != want {
		t.Fatalf("collections = %d, want %d", got, want)
	}
	req := out.Collections[0].Folders[0].Requests[0]
	if req.ID != "req_1" || req.Auth.Type != AuthBearer || req.Auth.Token.SecretRef != "auth/req_1/token" {
		t.Errorf("request did not round-trip: %+v", req)
	}
	if req.ResponseVariants[0].SavedAt != savedAt || !req.ResponseVariants[0].Truncated {
		t.Errorf("response variant did not round-trip: %+v", req.ResponseVariants[0])
	}
	if !strings.Contains(string(raw), `"secretRef":"auth/req_1/token"`) {
		t.Errorf("secret reference missing from JSON: %s", raw)
	}
	if got := len(out.History); got != 1 {
		t.Fatalf("history = %d, want 1", got)
	}
	if out.History[0].RequestID != "req_1" || out.History[0].Status != 200 || !out.History[0].At.Equal(savedAt) {
		t.Errorf("history did not round-trip: %+v", out.History[0])
	}
}

func TestNewID(t *testing.T) {
	a, b := NewID("req"), NewID("req")
	if a == b {
		t.Fatalf("duplicate IDs: %q", a)
	}
	if !strings.HasPrefix(a, "req_") || len(a) != len("req_")+18 {
		t.Fatalf("ID = %q, want prefix req_ and 18 hex characters", a)
	}
}
