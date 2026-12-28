package cli

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/liwook/WireReq/internal/store"
	"github.com/liwook/WireReq/internal/workspace"
)

const (
	AuthTokenEnv    = "WIREREQ_AUTH_TOKEN"
	AuthPasswordEnv = "WIREREQ_AUTH_PASSWORD"
	AuthAPIKeyEnv   = "WIREREQ_AUTH_APIKEY"
)

var (
	templatePattern = regexp.MustCompile(`\{\{([^{}]+)\}\}`)
	secretTemplate  = regexp.MustCompile(`^\s*(?:\{\{[^{}]+\}\}\s*)+$`)
)

type requestEntry struct {
	ID         string
	Request    workspace.Request
	Collection string
	Folder     string
}

func loadWorkspace(opts options) (workspace.Workspace, error) {
	dir := opts.dataDir
	if dir == "" {
		var err error
		dir, err = defaultDataDir()
		if err != nil {
			return workspace.Workspace{}, err
		}
	}
	st, err := store.Open(dir)
	if err != nil {
		return workspace.Workspace{}, err
	}
	loaded, err := st.Load()
	if err != nil {
		return workspace.Workspace{}, err
	}
	return loaded.Workspace, nil
}

func walkRequests(nodes []workspace.Node, collection, folder string, out *[]requestEntry) {
	for _, node := range nodes {
		switch node.Kind {
		case workspace.NodeCollection:
			name := node.Name
			if name == "" {
				name = node.ID
			}
			walkRequests(node.Children, name, "", out)
		case workspace.NodeFolder:
			name := node.Name
			if folder != "" {
				name = folder + " / " + name
			}
			walkRequests(node.Children, collection, name, out)
		case workspace.NodeRequest:
			if node.Request == nil {
				continue
			}
			spec := *node.Request
			if spec.ID == "" {
				spec.ID = node.ID
			}
			*out = append(*out, requestEntry{
				ID:         spec.ID,
				Request:    spec,
				Collection: collection,
				Folder:     folder,
			})
			walkRequests(node.Children, collection, folder, out)
		}
	}
}

func findRequest(ws workspace.Workspace, id string) (requestEntry, error) {
	var entries []requestEntry
	walkRequests(ws.Nodes, "", "", &entries)
	for _, entry := range entries {
		if entry.ID == id {
			return entry, nil
		}
	}
	return requestEntry{}, fmt.Errorf("cli: request %q not found", id)
}

func selectEnvironment(ws workspace.Workspace, name string) (workspace.Environment, error) {
	if len(ws.Environments) == 0 {
		return workspace.Environment{}, nil
	}
	if name != "" {
		for _, env := range ws.Environments {
			if env.ID == name || env.Name == name {
				return env, nil
			}
		}
		return workspace.Environment{}, fmt.Errorf("cli: environment %q not found", name)
	}
	active := ws.ActiveEnvironment
	for _, env := range ws.Environments {
		if env.ID == active {
			return env, nil
		}
	}
	return ws.Environments[0], nil
}

// collectValues builds the interpolation map. Secret variables are never read
// from disk here; they must be supplied through --env-var.
func collectValues(env workspace.Environment, overrides map[string]string) map[string]string {
	values := make(map[string]string, len(env.Variables)+len(overrides))
	for _, variable := range env.Variables {
		name := strings.TrimSpace(variable.Name)
		if name == "" || variable.Secret {
			continue
		}
		values[name] = variable.Value
	}
	for name, value := range overrides {
		values[name] = value
	}
	return values
}

// prepareSpec injects explicit --env-var values into auth fields that carry a
// SecretRef. It never consults a credential store.
func prepareSpec(spec workspace.Request, opts options) (workspace.Request, error) {
	inject := func(field *workspace.SensitiveValue, envName string) error {
		if field.SecretRef == "" {
			return nil
		}
		value, ok := opts.envVars[envName]
		if !ok {
			return fmt.Errorf("cli: unresolved auth secret (%s); provide --env-var %s=<value>", field.SecretRef, envName)
		}
		field.Value = value
		field.SecretRef = ""
		return nil
	}
	switch spec.Auth.Type {
	case workspace.AuthBearer:
		if err := inject(&spec.Auth.Token, AuthTokenEnv); err != nil {
			return workspace.Request{}, err
		}
	case workspace.AuthBasic:
		if err := inject(&spec.Auth.Password, AuthPasswordEnv); err != nil {
			return workspace.Request{}, err
		}
	case workspace.AuthAPIKey:
		if err := inject(&spec.Auth.APIKeyValue, AuthAPIKeyEnv); err != nil {
			return workspace.Request{}, err
		}
	}
	return spec, nil
}

func variablesIn(spec workspace.Request) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(text string) {
		for _, match := range templatePattern.FindAllStringSubmatch(text, -1) {
			name := strings.TrimSpace(match[1])
			if name != "" && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	add(spec.URL)
	for _, row := range spec.PathParams {
		if row.Enabled {
			add(row.Key)
			add(row.Value)
		}
	}
	for _, row := range spec.QueryParams {
		if row.Enabled {
			add(row.Key)
			add(row.Value)
		}
	}
	for _, row := range spec.Headers {
		if row.Enabled {
			add(row.Key)
			add(row.Value)
		}
	}
	add(spec.Auth.Username)
	add(spec.Auth.Token.Value)
	add(spec.Auth.Password.Value)
	add(spec.Auth.APIKeyName)
	add(spec.Auth.APIKeyValue.Value)
	add(spec.Subprotocol)
	switch spec.Body.Mode {
	case workspace.BodyJSON, workspace.BodyText:
		add(spec.Body.Text)
	case workspace.BodyForm:
		for _, row := range spec.Body.Form {
			if row.Enabled {
				add(row.Key)
				add(row.Value)
			}
		}
	case workspace.BodyMultipart:
		for _, part := range spec.Body.Multipart {
			if !part.Enabled {
				continue
			}
			add(part.Name)
			add(part.ContentType)
			if part.Kind == "file" {
				add(part.FilePath)
			} else {
				add(part.Value)
			}
		}
	case workspace.BodyBinary:
		add(spec.Body.FilePath)
	case workspace.BodyGraphQL:
		if gql := spec.Body.GraphQL; gql != nil {
			add(gql.Query)
			add(gql.Variables)
			add(gql.Operation)
		}
	}
	if g := spec.GRPC; g != nil {
		add(g.Address)
		add(g.CACertPath)
		for _, path := range g.ProtoFiles {
			add(path)
		}
		for _, path := range g.ProtoImportPaths {
			add(path)
		}
		add(g.Service)
		add(g.Method)
		add(g.MessageJSON)
		for _, row := range g.Metadata {
			if row.Enabled {
				add(row.Key)
				add(row.Value)
			}
		}
	}
	return out
}

func secretsNeeded(spec workspace.Request, env workspace.Environment, overrides map[string]string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	for _, variable := range env.Variables {
		name := strings.TrimSpace(variable.Name)
		if variable.Secret && name != "" {
			if _, ok := overrides[name]; !ok {
				add(name)
			}
		}
	}
	switch spec.Auth.Type {
	case workspace.AuthBearer:
		if spec.Auth.Token.SecretRef != "" {
			if _, ok := overrides[AuthTokenEnv]; !ok {
				add(AuthTokenEnv)
			}
		}
	case workspace.AuthBasic:
		if spec.Auth.Password.SecretRef != "" {
			if _, ok := overrides[AuthPasswordEnv]; !ok {
				add(AuthPasswordEnv)
			}
		}
	case workspace.AuthAPIKey:
		if spec.Auth.APIKeyValue.SecretRef != "" {
			if _, ok := overrides[AuthAPIKeyEnv]; !ok {
				add(AuthAPIKeyEnv)
			}
		}
	}
	return out
}

type safeSensitive struct {
	Value     string `json:"value,omitempty"`
	SecretRef string `json:"secretRef,omitempty"`
	Redacted  bool   `json:"redacted,omitempty"`
}

func safeSensitiveValue(v workspace.SensitiveValue) safeSensitive {
	if v.SecretRef != "" {
		return safeSensitive{SecretRef: v.SecretRef}
	}
	if v.Value == "" {
		return safeSensitive{}
	}
	if secretTemplate.MatchString(v.Value) {
		return safeSensitive{Value: v.Value}
	}
	return safeSensitive{Redacted: true}
}

type safeAuth struct {
	Type        workspace.AuthType       `json:"type"`
	Token       safeSensitive            `json:"token"`
	Username    string                   `json:"username,omitempty"`
	Password    safeSensitive            `json:"password"`
	APIKeyName  string                   `json:"apiKeyName,omitempty"`
	APIKeyValue safeSensitive            `json:"apiKeyValue"`
	APIKeyIn    workspace.APIKeyLocation `json:"apiKeyIn,omitempty"`
}

func safeGRPC(g *workspace.GRPCRequest) *workspace.GRPCRequest {
	if g == nil {
		return nil
	}
	out := *g
	out.ProtoFiles = append([]string(nil), g.ProtoFiles...)
	out.ProtoImportPaths = append([]string(nil), g.ProtoImportPaths...)
	out.Metadata = make([]workspace.KV, 0, len(g.Metadata))
	for _, row := range g.Metadata {
		if row.Enabled && !templatePattern.MatchString(strings.TrimSpace(row.Value)) {
			row.Value = "{{" + row.Key + "}}"
		}
		out.Metadata = append(out.Metadata, row)
	}
	return &out
}

func safeRequest(spec workspace.Request, env workspace.Environment) map[string]any {
	return map[string]any{
		"id":          spec.ID,
		"name":        spec.Name,
		"kind":        spec.Kind,
		"method":      spec.Method,
		"url":         spec.URL,
		"pathParams":  spec.PathParams,
		"queryParams": spec.QueryParams,
		"headers":     spec.Headers,
		"body":        spec.Body,
		"auth": safeAuth{
			Type:        spec.Auth.Type,
			Token:       safeSensitiveValue(spec.Auth.Token),
			Username:    spec.Auth.Username,
			Password:    safeSensitiveValue(spec.Auth.Password),
			APIKeyName:  spec.Auth.APIKeyName,
			APIKeyValue: safeSensitiveValue(spec.Auth.APIKeyValue),
			APIKeyIn:    spec.Auth.APIKeyIn,
		},
		"subprotocol":   spec.Subprotocol,
		"grpc":          safeGRPC(spec.GRPC),
		"environment":   env.Name,
		"variables":     variablesIn(spec),
		"secretsNeeded": secretsNeeded(spec, env, nil),
	}
}
