// Package postman imports Postman Collection v2.1 documents into WireReq
// collections. The parser is intentionally tolerant of real-world exports,
// including Apifox variants with loosely typed fields.
package postman

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
)

// ErrNotPostman reports that the input is not a Postman collection.
var ErrNotPostman = errors.New("不是 Postman Collection")

// ImportResult is the workspace-ready result of importing a collection.
type ImportResult struct {
	Root        workspace.Node
	Environment *workspace.Environment
	Warnings    []string
}

// Detect reports whether data looks like a Postman collection without
// constructing the full workspace model.
func Detect(data []byte) bool {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return false
	}
	switch x := v.(type) {
	case map[string]any:
		if _, ok := x["openapi"]; ok {
			return false
		}
		if _, ok := x["swagger"]; ok {
			return false
		}
		if _, ok := x["info"]; !ok {
			return false
		}
		if _, ok := x["item"]; !ok {
			return false
		}
		return true
	case []any:
		return true
	default:
		return false
	}
}

// Import parses a Postman Collection v2.1 document and maps it to WireReq's
// workspace models. Collection variables become a new environment when present.
func Import(data []byte) (*ImportResult, error) {
	if !Detect(data) {
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, fmt.Errorf("解析 Postman 文件失败：%w", err)
		}
		return nil, ErrNotPostman
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("解析 Postman 文件失败：%w", err)
	}

	p := &parser{
		res: &ImportResult{
			Root: workspace.Node{
				ID:   workspace.NewID("col"),
				Kind: workspace.NodeCollection,
				Name: "Postman 导入",
			},
		},
		seenWarnings: make(map[string]bool),
		folderIndex:  make(map[string][]int),
	}
	switch x := v.(type) {
	case map[string]any:
		info := obj(x["info"])
		if name := strings.TrimSpace(str(info["name"])); name != "" {
			p.res.Root.Name = name
		}
		rootAuth := p.parseAuth(x["auth"], "集合")
		p.res.Environment = p.variables(x["variable"], p.res.Root.Name)
		p.walkItems(toSlice(x["item"]), nil, rootAuth)
		if len(toSlice(x["event"])) > 0 {
			p.warn("集合包含 pre-request / test 脚本，暂不支持，已跳过")
		}
	case []any:
		p.warn("文件顶层是数组而不是 {info, item}，已自动按集合处理")
		p.walkItems(x, nil, authContext{})
	}
	if p.requestCount() == 0 {
		return nil, errors.New("Postman 集合中没有可导入的 HTTP 请求")
	}
	return p.res, nil
}

type parser struct {
	res          *ImportResult
	seenWarnings map[string]bool
	// folderIndex maps a folder path (NUL-joined) to its index path in the tree.
	folderIndex map[string][]int
}

type authContext struct {
	auth workspace.Auth
	ok   bool
}

func (p *parser) warn(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	if p.seenWarnings == nil {
		p.seenWarnings = make(map[string]bool)
	}
	if p.seenWarnings[message] {
		return
	}
	p.seenWarnings[message] = true
	p.res.Warnings = append(p.res.Warnings, message)
}

func (p *parser) requestCount() int {
	var count func([]workspace.Node) int
	count = func(nodes []workspace.Node) int {
		total := 0
		for _, node := range nodes {
			if node.Kind == workspace.NodeRequest {
				total++
			}
			total += count(node.Children)
		}
		return total
	}
	return count(p.res.Root.Children)
}

func nodeAt(root *workspace.Node, index []int) *workspace.Node {
	node := root
	for _, i := range index {
		if i < 0 || i >= len(node.Children) {
			return nil
		}
		node = &node.Children[i]
	}
	return node
}

func (p *parser) addRequest(path []string, req workspace.Request) {
	requestNode := workspace.Node{
		ID:      req.ID,
		Kind:    workspace.NodeRequest,
		Name:    req.Name,
		Request: &req,
	}
	if len(path) == 0 {
		p.res.Root.Children = append(p.res.Root.Children, requestNode)
		return
	}
	parent := &p.res.Root
	var parentIndex []int
	for i, name := range path {
		key := strings.Join(path[:i+1], "\x00")
		index, ok := p.folderIndex[key]
		if !ok {
			folder := workspace.Node{
				ID:   workspace.NewID("folder"),
				Kind: workspace.NodeFolder,
				Name: name,
			}
			parent.Children = append(parent.Children, folder)
			index = append(append([]int(nil), parentIndex...), len(parent.Children)-1)
			p.folderIndex[key] = index
		}
		next := nodeAt(&p.res.Root, index)
		if next == nil {
			return
		}
		parent = next
		parentIndex = index
	}
	parent.Children = append(parent.Children, requestNode)
}

func (p *parser) walkItems(items []any, path []string, inherited authContext) {
	for i, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			p.warn("第 %d 个 item 不是对象，已跳过", i+1)
			continue
		}
		name := strings.TrimSpace(str(m["name"]))
		if name == "" {
			name = fmt.Sprintf("Untitled %d", i+1)
		}
		if children, has := m["item"]; has {
			folderAuth := inherited
			if authRaw, hasAuth := m["auth"]; hasAuth {
				ctx := p.parseAuth(authRaw, name)
				if ctx.ok {
					folderAuth = ctx
				} else {
					folderAuth = authContext{}
				}
			}
			if len(toSlice(m["event"])) > 0 {
				p.warn("文件夹 %q 含脚本，暂不支持，已跳过", name)
			}
			nextPath := append(append([]string(nil), path...), name)
			p.walkItems(toSlice(children), nextPath, folderAuth)
			continue
		}
		if reqRaw, has := m["request"]; has {
			p.addRequest(path, p.request(name, reqRaw, inherited))
			continue
		}
		p.warn("项目 %q 既没有 item 也没有 request，已跳过", name)
	}
}

func (p *parser) request(name string, raw any, inherited authContext) workspace.Request {
	req := workspace.Request{
		ID:     workspace.NewID("req"),
		Name:   name,
		Kind:   workspace.KindHTTP,
		Method: "GET",
		Body:   workspace.Body{Mode: workspace.BodyNone},
	}
	if authCtx := inherited; authCtx.ok {
		req.Auth = authCtx.auth
	}

	m, ok := raw.(map[string]any)
	if !ok {
		if s, ok := raw.(string); ok {
			req.URL = strings.TrimSpace(s)
			return req
		}
		p.warn("请求 %q 的 request 字段格式异常，已按空请求导入", name)
		return req
	}
	if method := strings.ToUpper(strings.TrimSpace(str(m["method"]))); method != "" {
		req.Method = method
	}
	req.URL, req.QueryParams, req.PathParams = p.requestURL(m["url"], name)
	req.Headers = p.headers(toSlice(m["header"]), name)
	req.Body = p.body(m["body"], req.Headers, name)
	if authRaw, has := m["auth"]; has {
		ctx := p.parseAuth(authRaw, name)
		if ctx.ok {
			req.Auth = ctx.auth
		} else {
			req.Auth = workspace.Auth{}
		}
	}
	if len(toSlice(m["event"])) > 0 {
		p.warn("请求 %q 含 pre-request / test 脚本，暂不支持，已跳过", name)
	}
	req.ResponseVariants = p.responses(m["response"], name)
	return req
}

func (p *parser) parseAuth(raw any, target string) authContext {
	m, ok := raw.(map[string]any)
	if !ok {
		return authContext{}
	}
	typ := strings.ToLower(strings.TrimSpace(str(m["type"])))
	if typ == "" {
		return authContext{}
	}
	if typ == "noauth" {
		return authContext{auth: workspace.Auth{Type: workspace.AuthNone}, ok: true}
	}
	vals := kvObj(m[typ])
	switch typ {
	case "bearer":
		return authContext{
			auth: workspace.Auth{
				Type:  workspace.AuthBearer,
				Token: workspace.SensitiveValue{Value: scalar(vals["token"])},
			},
			ok: true,
		}
	case "basic":
		return authContext{
			auth: workspace.Auth{
				Type:     workspace.AuthBasic,
				Username: scalar(vals["username"]),
				Password: workspace.SensitiveValue{Value: scalar(vals["password"])},
			},
			ok: true,
		}
	case "apikey":
		location := workspace.APIKeyHeader
		switch in := strings.ToLower(strings.TrimSpace(str(vals["in"]))); in {
		case "query":
			location = workspace.APIKeyQuery
		case "header", "":
		default:
			p.warn("%q 的 API Key 位置 %q 不支持，已按 Header 导入", target, in)
		}
		return authContext{
			auth: workspace.Auth{
				Type:        workspace.AuthAPIKey,
				APIKeyName:  scalar(vals["key"]),
				APIKeyValue: workspace.SensitiveValue{Value: scalar(vals["value"])},
				APIKeyIn:    location,
			},
			ok: true,
		}
	default:
		p.warn("%s 的认证类型 %q 暂不支持，已忽略", target, typ)
		return authContext{}
	}
}

func (p *parser) requestURL(raw any, reqName string) (string, []workspace.KV, []workspace.KV) {
	switch x := raw.(type) {
	case string:
		base, query := splitRawURL(x)
		return base, p.queryFromString(query), nil
	case map[string]any:
		var (
			base     string
			rawQuery string
		)
		if rawURL := strings.TrimSpace(str(x["raw"])); rawURL != "" {
			base, rawQuery = splitRawURL(rawURL)
		} else {
			base = buildURLFromParts(x)
		}
		var query []workspace.KV
		if items, ok := x["query"].([]any); ok && len(items) > 0 {
			query = p.kvRows(items, reqName, "查询")
		} else if rawQuery != "" {
			query = p.queryFromString(rawQuery)
		}
		pathParams := p.pathParams(toSlice(x["variable"]))
		for _, param := range pathParams {
			if param.Enabled && param.Key != "" {
				base = strings.ReplaceAll(base, ":"+param.Key, "{"+param.Key+"}")
			}
		}
		return base, query, pathParams
	default:
		return "", nil, nil
	}
}

func splitRawURL(raw string) (base, query string) {
	raw = strings.TrimSpace(raw)
	if i := strings.Index(raw, "#"); i >= 0 {
		raw = raw[:i]
	}
	if i := strings.Index(raw, "?"); i >= 0 {
		return raw[:i], raw[i+1:]
	}
	return raw, ""
}

func buildURLFromParts(x map[string]any) string {
	scheme := strings.TrimSpace(str(x["protocol"]))
	host := joinHost(x["host"])
	if port := scalar(x["port"]); port != "" && host != "" {
		host += ":" + port
	}
	path := joinPathSegments(x["path"])
	if path != "" && !strings.HasPrefix(path, "/") && host != "" {
		path = "/" + path
	}
	if host == "" {
		return path
	}
	if strings.Contains(host, "://") {
		return host + path
	}
	if scheme != "" {
		return scheme + "://" + host + path
	}
	return host + path
}

func joinHost(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	var parts []string
	for _, item := range toSlice(v) {
		if s := scalar(item); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ".")
}

func joinPathSegments(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	var parts []string
	for _, item := range toSlice(v) {
		if s := scalar(item); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "/")
}

func (p *parser) pathParams(items []any) []workspace.KV {
	out := make([]workspace.KV, 0, len(items))
	for _, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		key := strings.TrimSpace(str(m["key"]))
		if key == "" {
			continue
		}
		out = append(out, workspace.KV{Enabled: true, Key: key, Value: scalar(m["value"])})
	}
	return out
}

func (p *parser) queryFromString(raw string) []workspace.KV {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []workspace.KV
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		key, value, _ := strings.Cut(part, "=")
		key, err := url.QueryUnescape(key)
		if err != nil {
			key = strings.TrimSpace(key)
		}
		value, err = url.QueryUnescape(value)
		if err != nil {
			value = part
		}
		if key == "" {
			continue
		}
		out = append(out, workspace.KV{Enabled: true, Key: key, Value: value})
	}
	return out
}

func (p *parser) kvRows(items []any, reqName, kind string) []workspace.KV {
	out := make([]workspace.KV, 0, len(items))
	for i, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			p.warn("请求 %q 的第 %d 个%s字段格式异常，已跳过", reqName, i+1, kind)
			continue
		}
		key := strings.TrimSpace(str(m["key"]))
		if key == "" {
			continue
		}
		if _, isSlice := m["value"].([]any); isSlice {
			p.warn("请求 %q 的第 %d 个%s字段 %q 的值是数组，已自动取第一项", reqName, i+1, kind, key)
		}
		out = append(out, workspace.KV{
			Enabled: !isDisabled(m["disabled"]),
			Key:     key,
			Value:   scalar(m["value"]),
		})
	}
	return out
}

func (p *parser) headers(items []any, reqName string) []workspace.KV {
	out := make([]workspace.KV, 0, len(items))
	for i, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		key := strings.TrimSpace(str(m["key"]))
		if key == "" {
			continue
		}
		if _, isSlice := m["value"].([]any); isSlice {
			p.warn("请求 %q 的第 %d 个 header %q 的值是数组，已自动取第一项", reqName, i+1, key)
		}
		out = append(out, workspace.KV{
			Enabled: !isDisabled(m["disabled"]),
			Key:     key,
			Value:   scalar(m["value"]),
		})
	}
	return out
}

func (p *parser) body(raw any, headers []workspace.KV, reqName string) workspace.Body {
	m, ok := raw.(map[string]any)
	if !ok {
		return workspace.Body{Mode: workspace.BodyNone}
	}
	mode := strings.ToLower(strings.TrimSpace(str(m["mode"])))
	switch mode {
	case "", "none":
		return workspace.Body{Mode: workspace.BodyNone}
	case "raw":
		text := scalar(m["raw"])
		if text == "" {
			return workspace.Body{Mode: workspace.BodyNone}
		}
		bodyMode := workspace.BodyText
		language := strings.ToLower(strings.TrimSpace(scalar(obj(obj(m["options"])["raw"])["language"])))
		contentType := strings.ToLower(headerValue(headers, "Content-Type"))
		if language == "json" || strings.Contains(contentType, "json") || json.Valid([]byte(text)) {
			bodyMode = workspace.BodyJSON
		}
		return workspace.Body{Mode: bodyMode, Text: text}
	case "urlencoded":
		return workspace.Body{
			Mode: workspace.BodyForm,
			Form: p.kvRows(toSlice(m["urlencoded"]), reqName, "表单"),
		}
	case "formdata":
		return workspace.Body{
			Mode:      workspace.BodyMultipart,
			Multipart: p.multipart(toSlice(m["formdata"]), reqName),
		}
	case "file":
		path := strings.TrimSpace(scalar(m["src"]))
		if path == "" {
			p.warn("请求 %q 的二进制请求体没有文件路径", reqName)
		}
		return workspace.Body{Mode: workspace.BodyBinary, FilePath: path}
	case "graphql":
		gql := obj(m["graphql"])
		query := scalar(gql["query"])
		variables := str(gql["variables"])
		if variables == "" {
			switch raw := gql["variables"].(type) {
			case map[string]any:
				if encoded, err := json.Marshal(raw); err == nil {
					variables = string(encoded)
				}
			case nil:
			default:
				variables = scalar(raw)
			}
		}
		if strings.TrimSpace(query) == "" {
			p.warn("请求 %q 的 GraphQL 请求体缺少查询语句", reqName)
		}
		return workspace.Body{
			Mode: workspace.BodyGraphQL,
			GraphQL: &workspace.GraphQLBody{
				Query:     query,
				Variables: variables,
			},
		}
	default:
		p.warn("请求 %q 的请求体模式 %q 暂不支持，已按无请求体导入", reqName, mode)
		return workspace.Body{Mode: workspace.BodyNone}
	}
}

func (p *parser) multipart(items []any, reqName string) []workspace.MultipartPart {
	out := make([]workspace.MultipartPart, 0, len(items))
	for i, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			p.warn("请求 %q 的第 %d 个 multipart 字段格式异常，已跳过", reqName, i+1)
			continue
		}
		name := strings.TrimSpace(str(m["key"]))
		if name == "" {
			continue
		}
		contentType := scalar(m["contentType"])
		if strings.ToLower(strings.TrimSpace(str(m["type"]))) == "file" {
			if list, isSlice := m["src"].([]any); isSlice && len(list) > 1 {
				p.warn("请求 %q 的 multipart 文件字段 %q 包含多个文件，仅导入第一个", reqName, name)
			}
			path := strings.TrimSpace(scalar(m["src"]))
			if path == "" {
				p.warn("请求 %q 的 multipart 文件字段 %q 没有本地文件路径", reqName, name)
			}
			out = append(out, workspace.MultipartPart{
				Enabled:     !isDisabled(m["disabled"]),
				Name:        name,
				Kind:        "file",
				FilePath:    path,
				ContentType: contentType,
			})
			continue
		}
		out = append(out, workspace.MultipartPart{
			Enabled:     !isDisabled(m["disabled"]),
			Name:        name,
			Kind:        "text",
			Value:       scalar(m["value"]),
			ContentType: contentType,
		})
	}
	return out
}

func (p *parser) responses(raw any, reqName string) []workspace.ResponseVariant {
	items := toSlice(raw)
	if len(items) == 0 {
		return nil
	}
	out := make([]workspace.ResponseVariant, 0, len(items))
	for i, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			p.warn("请求 %q 的第 %d 个响应示例格式异常，已跳过", reqName, i+1)
			continue
		}
		name := strings.TrimSpace(str(m["name"]))
		if name == "" {
			name = fmt.Sprintf("响应 %d", i+1)
		}
		status := intValue(m["code"])
		if status == 0 {
			status = 200
		}
		headers := p.headers(toSlice(m["header"]), reqName)
		body := scalar(m["body"])
		out = append(out, workspace.ResponseVariant{
			ID:          workspace.NewID("variant"),
			Name:        name,
			Status:      status,
			Size:        len(body),
			ContentType: headerValue(headers, "Content-Type"),
			Headers:     headers,
			Body:        body,
		})
	}
	return out
}

func (p *parser) variables(raw any, collectionName string) *workspace.Environment {
	var (
		variables []workspace.Variable
		seen      = make(map[string]bool)
	)
	add := func(key string, value any) {
		key = strings.TrimSpace(key)
		if key == "" {
			return
		}
		if seen[key] {
			p.warn("变量 %q 重复，已保留第一个值", key)
			return
		}
		seen[key] = true
		variables = append(variables, workspace.Variable{
			ID:    workspace.NewID("var"),
			Name:  key,
			Value: scalar(value),
		})
	}
	switch x := raw.(type) {
	case []any:
		for _, item := range x {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			add(str(m["key"]), m["value"])
		}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for key := range x {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			add(key, x[key])
		}
	}
	if len(variables) == 0 {
		return nil
	}
	return &workspace.Environment{
		ID:        workspace.NewID("env"),
		Name:      collectionName,
		Variables: variables,
	}
}

func headerValue(headers []workspace.KV, key string) string {
	for _, header := range headers {
		if header.Enabled && strings.EqualFold(header.Key, key) {
			return header.Value
		}
	}
	return ""
}

func isDisabled(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		b, _ := strconv.ParseBool(x)
		return b
	default:
		return false
	}
}

func intValue(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	default:
		return 0
	}
}

func obj(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func kvObj(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	out := make(map[string]any)
	for _, item := range toSlice(v) {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if key := str(m["key"]); key != "" {
			out[key] = m["value"]
		}
	}
	return out
}

func toSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func scalar(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []any:
		if len(x) > 0 {
			return scalar(x[0])
		}
	case float64:
		return fmt.Sprintf("%g", x)
	case bool:
		return fmt.Sprintf("%t", x)
	case nil:
		return ""
	case map[string]any:
		data, err := json.Marshal(x)
		if err == nil {
			return string(data)
		}
		return ""
	default:
		return fmt.Sprintf("%v", x)
	}
	return ""
}
