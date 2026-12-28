package export

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/liwook/WireReq/internal/graphql"
	"github.com/liwook/WireReq/internal/workspace"
)

// OpenAPI generates an OpenAPI 3.1 JSON document. WireReq folders become
// operation tags; WebSocket requests, authentication and saved responses are
// not representable and are reported in the result summary.
func OpenAPI(nodes []workspace.Node, name string) (Result, error) {
	roots := Sanitized(ScopeNodes(nodes))
	result := Result{Filename: SafeFilename(name) + ".openapi.json"}
	httpCount, wsCount := CountRequests(roots)
	result.Exported = httpCount
	result.SkippedWS = wsCount
	result.SkippedAuth = countAuth(roots)
	if result.SkippedAuth > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf("OpenAPI 不支持鉴权，已跳过 %d 项鉴权配置", result.SkippedAuth))
	}
	if countResponses(roots) > 0 {
		result.Notes = append(result.Notes, "响应变体未写入 OpenAPI 文件")
	}
	if bodies := countUnsupportedBodies(roots); bodies > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf("%d 个 multipart/二进制请求体已用示例字段表示，重新导入可能不完整", bodies))
	}

	paths := make(map[string]map[string]any)
	tags := make(map[string]bool)
	server := ""
	used := make(map[string]int)
	conflicts := 0
	bases := make(map[string]bool)
	walkWithPaths(roots, nil, paths, used, tags, &server, name, &conflicts, bases)
	if conflicts > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf("%d 个同名同方法请求已追加路径后缀", conflicts))
	}
	if len(bases) > 1 {
		result.Notes = append(result.Notes, fmt.Sprintf("检测到 %d 个服务器地址，servers 仅写入第一个", len(bases)))
	}

	doc := map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":   name,
			"version": "1.0.0",
		},
		"paths": paths,
	}
	if server != "" {
		doc["servers"] = []any{map[string]any{"url": server}}
	}
	if len(tags) > 0 {
		tagItems := make([]any, 0, len(tags))
		for tag := range tags {
			tagItems = append(tagItems, map[string]any{"name": tag})
		}
		doc["tags"] = tagItems
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return Result{}, err
	}
	result.Data = append(data, '\n')
	return result, nil
}

func walkWithPaths(nodes []workspace.Node, folders []string, paths map[string]map[string]any, used map[string]int, tags map[string]bool, server *string, name string, conflicts *int, bases map[string]bool) {
	for _, node := range nodes {
		switch node.Kind {
		case workspace.NodeCollection, workspace.NodeFolder:
			next := append(append([]string(nil), folders...), node.Name)
			walkWithPaths(node.Children, next, paths, used, tags, server, name, conflicts, bases)
		case workspace.NodeRequest:
			if node.Request == nil || node.Request.Kind == workspace.KindWebSocket {
				continue
			}
			request := node.Request
			base, path := splitRequestURL(request.URL)
			if base != "" {
				bases[base] = true
			}
			if *server == "" && base != "" {
				*server = base
			}
			method := strings.ToLower(strings.TrimSpace(request.Method))
			var conflict bool
			path, conflict = uniquePath(path, method, used)
			if conflict {
				*conflicts++
			}
			if paths[path] == nil {
				paths[path] = make(map[string]any)
			}
			tag := strings.Join(folders, " / ")
			if tag == "" {
				tag = name
			}
			tags[tag] = true
			paths[path][method] = openAPIOperation(request, tag)
		}
	}
}

func countResponses(nodes []workspace.Node) int {
	total := 0
	for _, node := range nodes {
		if node.Request != nil && node.Request.Kind != workspace.KindWebSocket {
			total += len(node.Request.ResponseVariants)
		}
		total += countResponses(node.Children)
	}
	return total
}

func countAuth(nodes []workspace.Node) int {
	total := 0
	for _, node := range nodes {
		if node.Request != nil && node.Request.Kind != workspace.KindWebSocket &&
			node.Request.Auth.Type != workspace.AuthNone && node.Request.Auth.Type != "" {
			total++
		}
		total += countAuth(node.Children)
	}
	return total
}

func countUnsupportedBodies(nodes []workspace.Node) int {
	total := 0
	for _, node := range nodes {
		if node.Request != nil && node.Request.Kind != workspace.KindWebSocket &&
			(node.Request.Body.Mode == workspace.BodyMultipart || node.Request.Body.Mode == workspace.BodyBinary) {
			total++
		}
		total += countUnsupportedBodies(node.Children)
	}
	return total
}

func splitRequestURL(raw string) (base, path string) {
	raw = strings.TrimSpace(raw)
	if i := strings.Index(raw, "?"); i >= 0 {
		raw = raw[:i]
	}
	if i := strings.Index(raw, "://"); i >= 0 {
		rest := raw[i+3:]
		if j := strings.Index(rest, "/"); j >= 0 {
			return raw[:i+3+j], rest[j:]
		}
		return raw, "/"
	}
	if strings.HasPrefix(raw, "/") {
		return "", raw
	}
	return "", "/" + raw
}

func uniquePath(path, method string, used map[string]int) (string, bool) {
	key := method + " " + path
	used[key]++
	if used[key] == 1 {
		return path, false
	}
	return fmt.Sprintf("%s-%d", path, used[key]), true
}

func openAPIOperation(request *workspace.Request, tag string) map[string]any {
	operation := map[string]any{
		"summary": request.Name,
		"tags":    []string{tag},
	}
	parameters := make([]any, 0, len(request.PathParams)+len(request.QueryParams)+len(request.Headers))
	for _, row := range request.PathParams {
		if row.Enabled && row.Key != "" {
			parameters = append(parameters, openAPIParameter(row, "path", true))
		}
	}
	for _, row := range request.QueryParams {
		if row.Enabled && row.Key != "" {
			parameters = append(parameters, openAPIParameter(row, "query", false))
		}
	}
	for _, row := range request.Headers {
		if row.Enabled && row.Key != "" {
			parameters = append(parameters, openAPIParameter(row, "header", false))
		}
	}
	if len(parameters) > 0 {
		operation["parameters"] = parameters
	}
	if mediaType, example, ok := openAPIRequestBody(request.Body); ok {
		operation["requestBody"] = map[string]any{
			"content": map[string]any{
				mediaType: map[string]any{"example": example},
			},
		}
	}
	return operation
}

func openAPIParameter(row workspace.KV, in string, required bool) map[string]any {
	return map[string]any{
		"name":     row.Key,
		"in":       in,
		"required": required,
		"schema":   map[string]any{"type": "string"},
		"example":  row.Value,
	}
}

func openAPIRequestBody(body workspace.Body) (string, any, bool) {
	switch body.Mode {
	case workspace.BodyJSON:
		var value any
		if json.Unmarshal([]byte(body.Text), &value) == nil {
			return "application/json", value, true
		}
		return "application/json", body.Text, true
	case workspace.BodyGraphQL:
		raw, err := graphql.Payload(body)
		if err != nil {
			return "", nil, false
		}
		var value any
		if json.Unmarshal(raw, &value) == nil {
			return "application/json", value, true
		}
		return "", nil, false
	case workspace.BodyText:
		return "text/plain", body.Text, true
	case workspace.BodyForm:
		values := make(map[string]any)
		for _, row := range body.Form {
			if row.Enabled && row.Key != "" {
				values[row.Key] = row.Value
			}
		}
		return "application/x-www-form-urlencoded", values, true
	case workspace.BodyMultipart:
		values := make(map[string]any)
		for _, part := range body.Multipart {
			if !part.Enabled || part.Name == "" {
				continue
			}
			if part.Kind == "file" {
				values[part.Name] = "@" + part.FilePath
			} else {
				values[part.Name] = part.Value
			}
		}
		return "multipart/form-data", values, true
	case workspace.BodyBinary:
		return "application/octet-stream", body.FilePath, true
	}
	return "", nil, false
}
