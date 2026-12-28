package export

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/liwook/WireReq/internal/graphql"
	"github.com/liwook/WireReq/internal/workspace"
)

// CURL generates one shell-quoted curl command per HTTP request.
func CURL(nodes []workspace.Node, name string) (Result, error) {
	roots := Sanitized(ScopeNodes(nodes))
	result := Result{Filename: SafeFilename(name) + ".curl.txt"}
	httpCount, wsCount, grpcCount := CountRequests(roots)
	result.Exported = httpCount
	result.SkippedWS = wsCount
	result.SkippedGRPC = grpcCount
	if wsCount > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf("已跳过 %d 个 WebSocket 请求", wsCount))
	}
	if grpcCount > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf("已跳过 %d 个 gRPC 请求", grpcCount))
	}

	var builder strings.Builder
	builder.WriteString("# WireReq cURL export\n")
	var walk func([]workspace.Node)
	walk = func(list []workspace.Node) {
		for _, node := range list {
			switch node.Kind {
			case workspace.NodeCollection, workspace.NodeFolder:
				walk(node.Children)
			case workspace.NodeRequest:
				if !IsHTTPRequest(node.Request) {
					continue
				}
				if builder.Len() > len("# WireReq cURL export\n") {
					builder.WriteString("\n")
				}
				builder.WriteString("# ")
				builder.WriteString(node.Request.Name)
				builder.WriteString("\n")
				builder.WriteString(curlCommand(node.Request))
				builder.WriteString("\n")
			}
		}
	}
	walk(roots)
	result.Data = []byte(builder.String())
	return result, nil
}

func curlCommand(request *workspace.Request) string {
	parts := []string{"curl", "-g", "-X", shellQuote(strings.ToUpper(request.Method))}
	target := request.URL
	query := make([]string, 0, len(request.QueryParams))
	for _, row := range request.QueryParams {
		if row.Key == "" || !row.Enabled {
			continue
		}
		query = append(query, encodeQuery(row.Key)+"="+encodeQuery(row.Value))
	}
	if auth := request.Auth; auth.Type == workspace.AuthAPIKey && auth.APIKeyIn == workspace.APIKeyQuery {
		query = append(query, encodeQuery(auth.APIKeyName)+"={{apiKey}}")
	}
	if len(query) > 0 {
		if strings.Contains(target, "?") {
			target += "&" + strings.Join(query, "&")
		} else {
			target += "?" + strings.Join(query, "&")
		}
	}
	parts = append(parts, shellQuote(target))

	for _, row := range request.Headers {
		if row.Key == "" || !row.Enabled {
			continue
		}
		parts = append(parts, "-H", shellQuote(row.Key+": "+row.Value))
	}
	if auth := request.Auth; auth.Type != workspace.AuthNone && auth.Type != "" {
		switch auth.Type {
		case workspace.AuthBearer:
			parts = append(parts, "-H", shellQuote("Authorization: Bearer {{token}}"))
		case workspace.AuthBasic:
			parts = append(parts, "-u", shellQuote("{{username}}:{{password}}"))
		case workspace.AuthAPIKey:
			if auth.APIKeyIn != workspace.APIKeyQuery {
				parts = append(parts, "-H", shellQuote(auth.APIKeyName+": {{apiKey}}"))
			}
		}
	}

	switch request.Body.Mode {
	case workspace.BodyJSON, workspace.BodyText:
		if request.Body.Text != "" {
			if request.Body.Mode == workspace.BodyJSON && !hasHeader(request.Headers, "Content-Type") {
				parts = append(parts, "-H", shellQuote("Content-Type: application/json"))
			}
			parts = append(parts, "--data-raw", shellQuote(request.Body.Text))
		}
	case workspace.BodyGraphQL:
		if payload, err := graphql.Payload(request.Body); err == nil {
			if !hasHeader(request.Headers, "Content-Type") {
				parts = append(parts, "-H", shellQuote("Content-Type: application/json"))
			}
			parts = append(parts, "--data-raw", shellQuote(string(payload)))
		}
	case workspace.BodyForm:
		for _, row := range request.Body.Form {
			if row.Key == "" || !row.Enabled {
				continue
			}
			parts = append(parts, "--data-urlencode", shellQuote(row.Key+"="+encodeQuery(row.Value)))
		}
	case workspace.BodyMultipart:
		for _, part := range request.Body.Multipart {
			if part.Name == "" || !part.Enabled {
				continue
			}
			value := part.Value
			if part.Kind == "file" {
				value = "@" + part.FilePath
			}
			parts = append(parts, "-F", shellQuote(part.Name+"="+value))
		}
	case workspace.BodyBinary:
		if request.Body.FilePath != "" {
			parts = append(parts, "--data-binary", shellQuote("@"+request.Body.FilePath))
		}
	}
	return strings.Join(parts, " ")
}

func hasHeader(rows []workspace.KV, name string) bool {
	for _, row := range rows {
		if row.Enabled && strings.EqualFold(row.Key, name) {
			return true
		}
	}
	return false
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func encodeQuery(value string) string {
	if placeholderPattern.MatchString(value) {
		return value
	}
	return url.QueryEscape(value)
}
