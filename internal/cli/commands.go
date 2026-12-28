package cli

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/liwook/WireReq/internal/grpcengine"
	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/resolve"
	"github.com/liwook/WireReq/internal/workspace"
)

func cmdList(opts options) (any, error) {
	ws, err := loadWorkspace(opts)
	if err != nil {
		return nil, err
	}
	var entries []requestEntry
	walkRequests(ws.Nodes, "", "", &entries)
	out := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		method := entry.Request.Method
		if method == "" && entry.Request.Kind == workspace.KindGRPC {
			method = "GRPC"
		}
		out = append(out, map[string]any{
			"id":         entry.ID,
			"name":       entry.Request.Name,
			"kind":       entry.Request.Kind,
			"method":     method,
			"url":        entry.Request.URL,
			"collection": entry.Collection,
			"folder":     entry.Folder,
		})
	}
	return out, nil
}

func cmdGet(opts options) (any, error) {
	ws, err := loadWorkspace(opts)
	if err != nil {
		return nil, err
	}
	entry, err := findRequest(ws, opts.targetID)
	if err != nil {
		return nil, err
	}
	env, err := selectEnvironment(ws, opts.env)
	if err != nil {
		return nil, err
	}
	return safeRequest(entry.Request, env), nil
}

func cmdSchema(opts options) (any, error) {
	ws, err := loadWorkspace(opts)
	if err != nil {
		return nil, err
	}
	entry, err := findRequest(ws, opts.targetID)
	if err != nil {
		return nil, err
	}
	env, err := selectEnvironment(ws, opts.env)
	if err != nil {
		return nil, err
	}
	spec := entry.Request
	return map[string]any{
		"id":            spec.ID,
		"name":          spec.Name,
		"kind":          spec.Kind,
		"method":        spec.Method,
		"url":           spec.URL,
		"bodyMode":      spec.Body.Mode,
		"environment":   env.Name,
		"variables":     variablesIn(spec),
		"secretsNeeded": secretsNeeded(spec, env, opts.envVars),
		"auth": map[string]any{
			"type":     spec.Auth.Type,
			"apiKeyIn": spec.Auth.APIKeyIn,
		},
	}, nil
}

func cmdSend(opts options) (any, error) {
	ws, err := loadWorkspace(opts)
	if err != nil {
		return nil, err
	}
	entry, err := findRequest(ws, opts.targetID)
	if err != nil {
		return nil, err
	}
	env, err := selectEnvironment(ws, opts.env)
	if err != nil {
		return nil, err
	}
	spec, err := prepareSpec(entry.Request, opts)
	if err != nil {
		return nil, err
	}
	values := collectValues(env, opts.envVars)
	resolved, err := resolve.Request(spec, values, nil)
	if err != nil {
		return nil, err
	}
	if resolved.Kind == workspace.KindGRPC {
		return sendGRPC(resolved, opts)
	}
	if kind := resolved.Kind; kind != "" && kind != workspace.KindHTTP {
		return nil, fmt.Errorf("cli: send does not support kind %q", kind)
	}

	client := httpengine.New(httpOptionsFromWorkspace(ws, opts.timeout))
	defer client.CloseIdleConnections()
	resp, err := client.DoStream(context.Background(), resolved, nil, nil)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"requestId":  entry.ID,
		"status":     resp.StatusCode,
		"statusText": resp.Status,
		"headers":    resp.Headers,
		"body":       string(resp.Body),
		"size":       resp.Size,
		"durationMs": resp.Duration.Milliseconds(),
		"finalUrl":   resp.FinalURL,
		"redirects":  resp.Redirects,
		"truncated":  resp.Truncated,
	}, nil
}

func sendGRPC(spec workspace.Request, opts options) (any, error) {
	g := spec.GRPC
	if g == nil {
		return nil, fmt.Errorf("cli: gRPC request %q has no grpc configuration", spec.ID)
	}
	if len(opts.grpcProtos) > 0 {
		g.ProtoSource = workspace.ProtoFiles
		g.ProtoFiles = append([]string(nil), opts.grpcProtos...)
	}
	if len(opts.grpcProtoDirs) > 0 {
		g.ProtoImportPaths = append([]string(nil), opts.grpcProtoDirs...)
	}
	if opts.grpcReflection && len(opts.grpcProtos) == 0 {
		g.ProtoSource = workspace.ProtoReflection
	}
	if opts.grpcPlaintext {
		g.TLS = false
	}

	md := append([]workspace.KV(nil), g.Metadata...)
	switch spec.Auth.Type {
	case workspace.AuthBearer:
		md = append(md, workspace.KV{Enabled: true, Key: "authorization", Value: "Bearer " + spec.Auth.Token.Value})
	case workspace.AuthBasic:
		raw := base64.StdEncoding.EncodeToString([]byte(spec.Auth.Username + ":" + spec.Auth.Password.Value))
		md = append(md, workspace.KV{Enabled: true, Key: "authorization", Value: "Basic " + raw})
	case workspace.AuthAPIKey:
		md = append(md, workspace.KV{Enabled: true, Key: spec.Auth.APIKeyName, Value: spec.Auth.APIKeyValue.Value})
	}
	g.Metadata = md

	client := grpcengine.New(grpcengine.Options{Timeout: opts.timeout})
	resp, err := client.Invoke(context.Background(), g)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"requestId":  spec.ID,
		"status":     resp.StatusCode,
		"statusText": resp.StatusText,
		"headers":    resp.Header,
		"trailers":   resp.Trailer,
		"body":       string(resp.Body),
		"size":       resp.Size,
		"durationMs": resp.Duration.Milliseconds(),
		"truncated":  resp.Truncated,
	}, nil
}

func httpOptionsFromWorkspace(ws workspace.Workspace, timeoutOverride time.Duration) httpengine.Options {
	timeout := time.Duration(0)
	if p := ws.Preferences.RequestTimeoutMs; p != nil {
		timeout = time.Duration(*p) * time.Millisecond
		if timeout == 0 {
			timeout = -1
		}
	}
	if timeoutOverride > 0 {
		timeout = timeoutOverride
	}
	return httpengine.Options{
		UserAgent:       "WireReq",
		Timeout:         timeout,
		FollowRedirects: ws.Preferences.FollowRedirects,
		NoCacheHeaders:  ws.Preferences.NoCacheHeaders,
	}
}
