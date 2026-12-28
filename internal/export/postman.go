package export

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
)

const postmanSchema = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

// Postman generates a Postman Collection v2.1 document.
func Postman(nodes []workspace.Node, name string) (Result, error) {
	safeNodes := Sanitized(ScopeNodes(nodes))
	items, wsSkipped, grpcSkipped := postmanItems(safeNodes)
	httpCount, _, _ := CountRequests(safeNodes)
	result := Result{
		Filename:    SafeFilename(name) + ".postman_collection.json",
		Exported:    httpCount,
		SkippedWS:   wsSkipped,
		SkippedGRPC: grpcSkipped,
	}
	if grpcSkipped > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf("已跳过 %d 个 gRPC 请求", grpcSkipped))
	}
	doc := map[string]any{
		"info": map[string]any{
			"name":   name,
			"schema": postmanSchema,
		},
		"item": items,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return Result{}, err
	}
	result.Data = append(data, '\n')
	return result, nil
}

func postmanItems(nodes []workspace.Node) ([]any, int, int) {
	out := make([]any, 0, len(nodes))
	wsSkipped, grpcSkipped := 0, 0
	for _, node := range nodes {
		switch node.Kind {
		case workspace.NodeCollection, workspace.NodeFolder:
			children, skippedWS, skippedGRPC := postmanItems(node.Children)
			wsSkipped += skippedWS
			grpcSkipped += skippedGRPC
			if len(children) == 0 {
				continue
			}
			out = append(out, map[string]any{"name": node.Name, "item": children})
		case workspace.NodeRequest:
			if node.Request == nil {
				continue
			}
			switch node.Request.Kind {
			case workspace.KindWebSocket:
				wsSkipped++
				continue
			case workspace.KindGRPC:
				grpcSkipped++
				continue
			}
			out = append(out, postmanRequestItem(node.Request))
		}
	}
	return out, wsSkipped, grpcSkipped
}

func postmanRequestItem(request *workspace.Request) map[string]any {
	payload := postmanRequest(request)
	if len(request.ResponseVariants) > 0 {
		responses := make([]any, 0, len(request.ResponseVariants))
		for _, variant := range request.ResponseVariants {
			responses = append(responses, map[string]any{
				"name":   variant.Name,
				"code":   variant.Status,
				"header": postmanKVs(variant.Headers),
				"body":   variant.Body,
			})
		}
		payload["response"] = responses
	}
	return map[string]any{"name": request.Name, "request": payload}
}

func postmanRequest(request *workspace.Request) map[string]any {
	out := map[string]any{
		"method": strings.ToUpper(request.Method),
		"url":    postmanURL(request),
		"header": postmanKVs(request.Headers),
	}
	if auth := postmanAuth(request.Auth); auth != nil {
		out["auth"] = auth
	}
	if body := postmanBody(request.Body); body != nil {
		out["body"] = body
	}
	return out
}

func postmanURL(request *workspace.Request) map[string]any {
	raw := request.URL
	query := make([]any, 0, len(request.QueryParams))
	var parts []string
	for _, param := range request.QueryParams {
		if param.Key == "" {
			continue
		}
		query = append(query, map[string]any{
			"key":      param.Key,
			"value":    param.Value,
			"disabled": !param.Enabled,
		})
		if param.Enabled {
			parts = append(parts, url.QueryEscape(param.Key)+"="+url.QueryEscape(param.Value))
		}
	}
	if len(parts) > 0 {
		if strings.Contains(raw, "?") {
			raw += "&" + strings.Join(parts, "&")
		} else {
			raw += "?" + strings.Join(parts, "&")
		}
	}
	out := map[string]any{"raw": raw, "query": query}
	variables := make([]any, 0, len(request.PathParams))
	for _, param := range request.PathParams {
		if param.Key == "" {
			continue
		}
		variables = append(variables, map[string]any{"key": param.Key, "value": param.Value})
	}
	if len(variables) > 0 {
		out["variable"] = variables
	}
	return out
}

func postmanKVs(rows []workspace.KV) []any {
	out := make([]any, 0, len(rows))
	for _, row := range rows {
		if row.Key == "" {
			continue
		}
		out = append(out, map[string]any{
			"key":      row.Key,
			"value":    row.Value,
			"disabled": !row.Enabled,
		})
	}
	return out
}

func postmanAuth(auth workspace.Auth) map[string]any {
	switch auth.Type {
	case workspace.AuthBearer:
		return map[string]any{
			"type":   "bearer",
			"bearer": []any{map[string]any{"key": "token", "value": auth.Token.Value}},
		}
	case workspace.AuthBasic:
		return map[string]any{
			"type": "basic",
			"basic": []any{
				map[string]any{"key": "username", "value": auth.Username},
				map[string]any{"key": "password", "value": auth.Password.Value},
			},
		}
	case workspace.AuthAPIKey:
		location := "header"
		if auth.APIKeyIn == workspace.APIKeyQuery {
			location = "query"
		}
		return map[string]any{
			"type": "apikey",
			"apikey": []any{
				map[string]any{"key": "key", "value": auth.APIKeyName},
				map[string]any{"key": "value", "value": auth.APIKeyValue.Value},
				map[string]any{"key": "in", "value": location},
			},
		}
	case workspace.AuthNone:
		return map[string]any{"type": "noauth"}
	}
	return nil
}

func postmanBody(body workspace.Body) map[string]any {
	switch body.Mode {
	case workspace.BodyJSON, workspace.BodyText:
		language := "text"
		if body.Mode == workspace.BodyJSON {
			language = "json"
		}
		return map[string]any{
			"mode":    "raw",
			"raw":     body.Text,
			"options": map[string]any{"raw": map[string]any{"language": language}},
		}
	case workspace.BodyGraphQL:
		gql := workspace.GraphQLBody{}
		if body.GraphQL != nil {
			gql = *body.GraphQL
		}
		return map[string]any{
			"mode": "graphql",
			"graphql": map[string]any{
				"query":     gql.Query,
				"variables": gql.Variables,
			},
		}
	case workspace.BodyForm:
		return map[string]any{"mode": "urlencoded", "urlencoded": postmanKVs(body.Form)}
	case workspace.BodyMultipart:
		parts := make([]any, 0, len(body.Multipart))
		for _, part := range body.Multipart {
			item := map[string]any{
				"key":      part.Name,
				"disabled": !part.Enabled,
			}
			if part.Kind == "file" {
				item["type"] = "file"
				item["src"] = part.FilePath
			} else {
				item["type"] = "text"
				item["value"] = part.Value
			}
			if part.ContentType != "" {
				item["contentType"] = part.ContentType
			}
			parts = append(parts, item)
		}
		return map[string]any{"mode": "formdata", "formdata": parts}
	case workspace.BodyBinary:
		return map[string]any{"mode": "file", "src": body.FilePath}
	}
	return nil
}
