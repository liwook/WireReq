// Package resolve expands {{variable}} references in a workspace request.
// It is a pure function of the request and a values map: no UI, secrets
// store, or other process state is consulted.
package resolve

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
)

var environmentVariablePattern = regexp.MustCompile(`\{\{([^{}]+)\}\}`)

// ErrUndefinedVariable reports a {{name}} reference with no entry in values.
var ErrUndefinedVariable = errors.New("resolve: undefined variable")

// UndefinedVariableError identifies the first missing variable and the
// location where it appeared. Where is supplied by the caller's Labels.
type UndefinedVariableError struct {
	Where string
	Name  string
}

func (e *UndefinedVariableError) Error() string {
	return fmt.Sprintf("%s: {{%s}}", e.Where, e.Name)
}

func (e *UndefinedVariableError) Unwrap() error { return ErrUndefinedVariable }

// Labels supplies the human-readable location names used in errors. The
// caller owns localization; this package carries no user-facing strings.
type Labels struct {
	URL          string
	PathParams   string
	QueryParams  string
	Headers      string
	Subprotocol  string
	AuthUsername string
	BearerToken  string
	AuthPassword string
	APIKeyName   string
	APIKeyValue  string
	Body         string
	Form         string
	Multipart    string
	BinaryFile   string
	GraphQLQuery string
	GraphQLVars  string
	GraphQLOp    string

	RowKey   func(section string, i int) string
	RowValue func(section string, i int) string

	PartName        func(i int) string
	PartContentType func(i int) string
	PartFilePath    func(i int) string
	PartValue       func(i int) string
}

// DefaultLabels returns neutral English location labels for headless callers.
func DefaultLabels() Labels {
	return Labels{
		URL:          "URL",
		PathParams:   "path parameters",
		QueryParams:  "query parameters",
		Headers:      "headers",
		Subprotocol:  "WebSocket subprotocol",
		AuthUsername: "auth username",
		BearerToken:  "Bearer Token",
		AuthPassword: "auth password",
		APIKeyName:   "API Key name",
		APIKeyValue:  "API Key value",
		Body:         "request body",
		Form:         "form",
		Multipart:    "multipart",
		BinaryFile:   "binary body file path",
		GraphQLQuery: "GraphQL query",
		GraphQLVars:  "GraphQL variables",
		GraphQLOp:    "GraphQL operation name",
		RowKey: func(section string, i int) string {
			return fmt.Sprintf("%s row %d key", section, i+1)
		},
		RowValue: func(section string, i int) string {
			return fmt.Sprintf("%s row %d value", section, i+1)
		},
		PartName: func(i int) string {
			return fmt.Sprintf("multipart field %d name", i+1)
		},
		PartContentType: func(i int) string {
			return fmt.Sprintf("multipart field %d content type", i+1)
		},
		PartFilePath: func(i int) string {
			return fmt.Sprintf("multipart field %d file path", i+1)
		},
		PartValue: func(i int) string {
			return fmt.Sprintf("multipart field %d value", i+1)
		},
	}
}

// Request returns a copy of spec with every {{variable}} replaced using
// values, leaving disabled rows and inactive body fields untouched.
func Request(spec workspace.Request, values map[string]string, labels *Labels) (workspace.Request, error) {
	l := DefaultLabels()
	if labels != nil {
		l = *labels
	}
	var err error

	if spec.URL, err = resolveText(spec.URL, l.URL, values); err != nil {
		return workspace.Request{}, err
	}
	if spec.PathParams, err = resolveKV(spec.PathParams, l.PathParams, values, false, l); err != nil {
		return workspace.Request{}, err
	}
	if spec.QueryParams, err = resolveKV(spec.QueryParams, l.QueryParams, values, true, l); err != nil {
		return workspace.Request{}, err
	}
	if spec.Headers, err = resolveKV(spec.Headers, l.Headers, values, true, l); err != nil {
		return workspace.Request{}, err
	}
	if spec.Auth, err = resolveAuth(spec.Auth, values, l); err != nil {
		return workspace.Request{}, err
	}
	if spec.Subprotocol, err = resolveText(spec.Subprotocol, l.Subprotocol, values); err != nil {
		return workspace.Request{}, err
	}
	if spec.Body, err = resolveBody(spec.Body, values, l); err != nil {
		return workspace.Request{}, err
	}
	return spec, nil
}

func resolveText(value, where string, values map[string]string) (string, error) {
	if !strings.Contains(value, "{{") {
		return value, nil
	}
	missing := ""
	foundMissing := false
	resolved := environmentVariablePattern.ReplaceAllStringFunc(value, func(match string) string {
		name := strings.TrimSpace(match[2 : len(match)-2])
		replacement, ok := values[name]
		if !ok {
			if !foundMissing {
				missing = name
				foundMissing = true
			}
			return match
		}
		return replacement
	})
	if foundMissing {
		return "", &UndefinedVariableError{Where: where, Name: missing}
	}
	return resolved, nil
}

func resolveKV(rows []workspace.KV, where string, values map[string]string, resolveKeys bool, labels Labels) ([]workspace.KV, error) {
	if len(rows) == 0 {
		return rows, nil
	}
	out := append([]workspace.KV(nil), rows...)
	for i := range out {
		if !out[i].Enabled {
			continue
		}
		var err error
		if resolveKeys {
			if out[i].Key, err = resolveText(out[i].Key, labels.RowKey(where, i), values); err != nil {
				return nil, err
			}
		}
		if out[i].Value, err = resolveText(out[i].Value, labels.RowValue(where, i), values); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func resolveAuth(auth workspace.Auth, values map[string]string, labels Labels) (workspace.Auth, error) {
	var err error
	if auth.Username, err = resolveText(auth.Username, labels.AuthUsername, values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.Token.Value, err = resolveText(auth.Token.Value, labels.BearerToken, values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.Password.Value, err = resolveText(auth.Password.Value, labels.AuthPassword, values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.APIKeyName, err = resolveText(auth.APIKeyName, labels.APIKeyName, values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.APIKeyValue.Value, err = resolveText(auth.APIKeyValue.Value, labels.APIKeyValue, values); err != nil {
		return workspace.Auth{}, err
	}
	return auth, nil
}

func resolveBody(body workspace.Body, values map[string]string, labels Labels) (workspace.Body, error) {
	var err error
	switch body.Mode {
	case workspace.BodyJSON, workspace.BodyText:
		if body.Text, err = resolveText(body.Text, labels.Body, values); err != nil {
			return workspace.Body{}, err
		}
	case workspace.BodyForm:
		if body.Form, err = resolveKV(body.Form, labels.Form, values, true, labels); err != nil {
			return workspace.Body{}, err
		}
	case workspace.BodyMultipart:
		parts := append([]workspace.MultipartPart(nil), body.Multipart...)
		for i := range parts {
			if !parts[i].Enabled {
				continue
			}
			if parts[i].Name, err = resolveText(parts[i].Name, labels.PartName(i), values); err != nil {
				return workspace.Body{}, err
			}
			if parts[i].ContentType, err = resolveText(parts[i].ContentType, labels.PartContentType(i), values); err != nil {
				return workspace.Body{}, err
			}
			if parts[i].Kind == "file" {
				if parts[i].FilePath, err = resolveText(parts[i].FilePath, labels.PartFilePath(i), values); err != nil {
					return workspace.Body{}, err
				}
			} else if parts[i].Value, err = resolveText(parts[i].Value, labels.PartValue(i), values); err != nil {
				return workspace.Body{}, err
			}
		}
		body.Multipart = parts
	case workspace.BodyBinary:
		if body.FilePath, err = resolveText(body.FilePath, labels.BinaryFile, values); err != nil {
			return workspace.Body{}, err
		}
	case workspace.BodyGraphQL:
		if body.GraphQL == nil {
			break
		}
		gql := *body.GraphQL
		if gql.Query, err = resolveText(gql.Query, labels.GraphQLQuery, values); err != nil {
			return workspace.Body{}, err
		}
		if gql.Variables, err = resolveText(gql.Variables, labels.GraphQLVars, values); err != nil {
			return workspace.Body{}, err
		}
		if gql.Operation, err = resolveText(gql.Operation, labels.GraphQLOp, values); err != nil {
			return workspace.Body{}, err
		}
		body.GraphQL = &gql
	}
	return body, nil
}
