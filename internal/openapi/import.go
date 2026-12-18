// Package openapi imports OpenAPI 3.0 and 3.1 documents into WireReq
// collections.
package openapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
	"gopkg.in/yaml.v3"
)

var httpMethods = []string{"get", "post", "put", "patch", "delete", "head", "options", "trace"}

// Import parses one OpenAPI 3.0 or 3.1 document and returns a collection Node
// whose children are the imported requests.
func Import(data []byte) (workspace.Node, error) {
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return workspace.Node{}, fmt.Errorf("解析 OpenAPI 文件失败：%w", err)
	}
	root := asMap(raw)
	if root == nil {
		return workspace.Node{}, errors.New("OpenAPI 文件不是对象")
	}
	version := strings.TrimSpace(asString(root["openapi"]))
	if version == "" {
		if asString(root["swagger"]) != "" {
			return workspace.Node{}, errors.New("暂不支持 Swagger 2.0，请使用 OpenAPI 3.0 或 3.1")
		}
		return workspace.Node{}, errors.New("OpenAPI 文件缺少 openapi 版本")
	}
	if !supportedVersion(version) {
		return workspace.Node{}, fmt.Errorf("仅支持 OpenAPI 3.0 和 3.1，当前为 %s", version)
	}
	title := strings.TrimSpace(asString(asMap(root["info"])["title"]))
	if title == "" {
		title = "OpenAPI 导入"
	}
	baseURL := firstServer(root)
	paths := asMap(root["paths"])
	pathKeys := make([]string, 0, len(paths))
	for path := range paths {
		pathKeys = append(pathKeys, path)
	}
	sort.Strings(pathKeys)

	collection := workspace.Node{
		ID:   workspace.NewID("col"),
		Kind: workspace.NodeCollection,
		Name: title,
	}
	for _, path := range pathKeys {
		item := asMap(paths[path])
		if item == nil {
			continue
		}
		pathParams := asSlice(item["parameters"])
		for _, method := range httpMethods {
			operation := asMap(item[method])
			if operation == nil {
				continue
			}
			request, err := importOperation(root, baseURL, path, method, operation, pathParams)
			if err != nil {
				return workspace.Node{}, err
			}
			node := request
			collection.Children = append(collection.Children, workspace.Node{
				ID:      node.ID,
				Kind:    workspace.NodeRequest,
				Name:    node.Name,
				Request: &node,
			})
		}
	}
	if len(collection.Children) == 0 {
		return workspace.Node{}, errors.New("OpenAPI 文件中没有可导入的 HTTP 操作")
	}
	return collection, nil
}

func importOperation(root map[string]any, baseURL, path, method string, operation map[string]any, pathParams []any) (workspace.Request, error) {
	name := strings.TrimSpace(asString(operation["summary"]))
	if name == "" {
		name = strings.TrimSpace(asString(operation["operationId"]))
	}
	if name == "" {
		name = strings.ToUpper(method) + " " + path
	}
	request := workspace.Request{
		ID:     workspace.NewID("req"),
		Name:   name,
		Kind:   workspace.KindHTTP,
		Method: strings.ToUpper(method),
		URL:    joinURL(baseURL, path),
		Body:   workspace.Body{Mode: workspace.BodyNone},
	}
	params, err := mergeParameters(pathParams, asSlice(operation["parameters"]), root)
	if err != nil {
		return workspace.Request{}, err
	}
	for _, param := range params {
		name := strings.TrimSpace(asString(param["name"]))
		location := strings.ToLower(strings.TrimSpace(asString(param["in"])))
		value := parameterValue(param, root)
		row := workspace.KV{Enabled: true, Key: name, Value: value}
		switch location {
		case "path":
			request.PathParams = append(request.PathParams, row)
		case "query":
			request.QueryParams = append(request.QueryParams, row)
		case "header":
			request.Headers = append(request.Headers, row)
		}
	}
	body, ok, err := importRequestBody(operation["requestBody"], root)
	if err != nil {
		return workspace.Request{}, err
	}
	if ok {
		request.Body = body
	}
	return request, nil
}

func mergeParameters(pathParams, operationParams []any, root map[string]any) ([]map[string]any, error) {
	merged := make(map[string]map[string]any)
	var order []string
	add := func(values []any) error {
		for _, raw := range values {
			resolved, err := resolve(raw, root, 0)
			if err != nil {
				return err
			}
			param := asMap(resolved)
			if param == nil {
				continue
			}
			name := strings.TrimSpace(asString(param["name"]))
			location := strings.ToLower(strings.TrimSpace(asString(param["in"])))
			if name == "" || location == "" {
				continue
			}
			key := location + ":" + name
			if _, ok := merged[key]; !ok {
				order = append(order, key)
			}
			merged[key] = param
		}
		return nil
	}
	if err := add(pathParams); err != nil {
		return nil, err
	}
	if err := add(operationParams); err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(order))
	for _, key := range order {
		out = append(out, merged[key])
	}
	return out, nil
}

func importRequestBody(raw any, root map[string]any) (workspace.Body, bool, error) {
	if raw == nil {
		return workspace.Body{}, false, nil
	}
	resolved, err := resolve(raw, root, 0)
	if err != nil {
		return workspace.Body{}, false, err
	}
	requestBody := asMap(resolved)
	content := asMap(requestBody["content"])
	if len(content) == 0 {
		return workspace.Body{}, false, nil
	}
	mediaTypes := make([]string, 0, len(content))
	for mediaType := range content {
		mediaTypes = append(mediaTypes, mediaType)
	}
	sort.Strings(mediaTypes)
	selected := ""
	for _, mediaType := range mediaTypes {
		base := strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0]))
		if base == "application/json" || strings.HasSuffix(base, "+json") {
			selected = mediaType
			if base == "application/json" {
				break
			}
		}
	}
	if selected == "" {
		return workspace.Body{}, false, nil
	}
	media := asMap(content[selected])
	var example any
	if value, ok := media["example"]; ok {
		example = value
	} else if schema := media["schema"]; schema != nil {
		example, err = exampleFromSchema(schema, root, 0)
		if err != nil {
			return workspace.Body{}, false, err
		}
	}
	if example == nil {
		return workspace.Body{}, false, nil
	}
	data, err := json.MarshalIndent(example, "", "  ")
	if err != nil {
		return workspace.Body{}, false, fmt.Errorf("生成请求体示例失败：%w", err)
	}
	return workspace.Body{Mode: workspace.BodyJSON, Text: string(data)}, true, nil
}

func parameterValue(param map[string]any, root map[string]any) string {
	if example, ok := param["example"]; ok {
		return stringify(example)
	}
	if schema := param["schema"]; schema != nil {
		example, err := exampleFromSchema(schema, root, 0)
		if err == nil {
			return stringify(example)
		}
	}
	return ""
}

func exampleFromSchema(raw any, root map[string]any, depth int) (any, error) {
	if depth > 32 {
		return nil, errors.New("OpenAPI schema 嵌套过深")
	}
	resolved, err := resolve(raw, root, 0)
	if err != nil {
		return nil, err
	}
	schema := asMap(resolved)
	if schema == nil {
		return nil, nil
	}
	if example, ok := schema["example"]; ok {
		return example, nil
	}
	if value, ok := schema["default"]; ok {
		return value, nil
	}
	if values := asSlice(schema["enum"]); len(values) > 0 {
		return values[0], nil
	}
	for _, keyword := range []string{"oneOf", "anyOf"} {
		if values := asSlice(schema[keyword]); len(values) > 0 {
			return exampleFromSchema(values[0], root, depth+1)
		}
	}
	kind := schemaType(schema["type"])
	if kind == "" {
		if properties := asMap(schema["properties"]); properties != nil {
			kind = "object"
		} else if schema["items"] != nil {
			kind = "array"
		}
	}
	switch kind {
	case "object":
		properties := asMap(schema["properties"])
		out := make(map[string]any, len(properties))
		keys := make([]string, 0, len(properties))
		for key := range properties {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value, err := exampleFromSchema(properties[key], root, depth+1)
			if err != nil {
				return nil, err
			}
			out[key] = value
		}
		return out, nil
	case "array":
		items := schema["items"]
		if items == nil {
			return []any{}, nil
		}
		value, err := exampleFromSchema(items, root, depth+1)
		if err != nil {
			return nil, err
		}
		return []any{value}, nil
	case "integer", "number":
		return 0, nil
	case "boolean":
		return false, nil
	case "string":
		return "", nil
	case "null":
		return nil, nil
	default:
		return nil, nil
	}
}

func schemaType(raw any) string {
	switch value := raw.(type) {
	case string:
		return value
	case []any:
		for _, item := range value {
			if kind := asString(item); kind != "" && kind != "null" {
				return kind
			}
		}
	}
	return ""
}

func resolve(raw any, root map[string]any, depth int) (any, error) {
	if depth > 32 {
		return nil, errors.New("OpenAPI 引用层级过深")
	}
	node := asMap(raw)
	if node == nil {
		return raw, nil
	}
	ref := strings.TrimSpace(asString(node["$ref"]))
	if ref == "" {
		return raw, nil
	}
	target, ok := lookupPointer(root, ref)
	if !ok {
		return nil, fmt.Errorf("无法解析 OpenAPI 引用 %s", ref)
	}
	resolved, err := resolve(target, root, depth+1)
	if err != nil {
		return nil, err
	}
	if targetMap := asMap(resolved); targetMap != nil && len(node) > 1 {
		merged := cloneMap(targetMap)
		for key, value := range node {
			if key != "$ref" {
				merged[key] = value
			}
		}
		return merged, nil
	}
	return resolved, nil
}

func lookupPointer(root map[string]any, ref string) (any, bool) {
	if !strings.HasPrefix(ref, "#/") {
		return nil, false
	}
	var current any = root
	for _, token := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch value := current.(type) {
		case map[string]any:
			next, ok := value[token]
			if !ok {
				return nil, false
			}
			current = next
		default:
			return nil, false
		}
	}
	return current, true
}

func firstServer(root map[string]any) string {
	servers := asSlice(root["servers"])
	if len(servers) == 0 {
		return ""
	}
	return strings.TrimSpace(asString(asMap(servers[0])["url"]))
}

func joinURL(base, path string) string {
	base = strings.TrimSpace(base)
	if base == "" || base == "/" {
		return path
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}

func supportedVersion(version string) bool {
	return version == "3.0" || strings.HasPrefix(version, "3.0.") ||
		version == "3.1" || strings.HasPrefix(version, "3.1.")
}

func stringify(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		data, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(data)
	}
}

func asMap(value any) map[string]any {
	m, _ := value.(map[string]any)
	return m
}

func asSlice(value any) []any {
	s, _ := value.([]any)
	return s
}

func asString(value any) string {
	s, _ := value.(string)
	return s
}

func cloneMap(source map[string]any) map[string]any {
	out := make(map[string]any, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}
