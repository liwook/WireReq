// Package graphql assembles GraphQL HTTP request bodies.
//
// Query and variables are expected to have environment templates already
// interpolated; this package only validates and encodes the JSON payload.
package graphql

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
)

var (
	// ErrEmptyQuery reports a GraphQL body without a query.
	ErrEmptyQuery = errors.New("graphql: query is empty")
	// ErrInvalidVariables reports GraphQL variables that are not a JSON object.
	ErrInvalidVariables = errors.New("graphql: invalid variables")
)

// Payload builds the application/json body for a GraphQL request.
func Payload(body workspace.Body) ([]byte, error) {
	gql := body.GraphQL
	if gql == nil || strings.TrimSpace(gql.Query) == "" {
		return nil, ErrEmptyQuery
	}
	payload := map[string]any{"query": gql.Query}
	if trimmed := strings.TrimSpace(gql.Variables); trimmed != "" {
		var vars map[string]json.RawMessage
		if err := json.Unmarshal([]byte(trimmed), &vars); err != nil || vars == nil {
			return nil, ErrInvalidVariables
		}
		payload["variables"] = vars
	}
	if operation := strings.TrimSpace(gql.Operation); operation != "" {
		payload["operationName"] = operation
	}
	return json.Marshal(payload)
}
