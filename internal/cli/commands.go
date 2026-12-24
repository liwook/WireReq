package cli

import (
	"context"
	"fmt"
	"time"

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
		out = append(out, map[string]any{
			"id":         entry.ID,
			"name":       entry.Request.Name,
			"kind":       entry.Request.Kind,
			"method":     entry.Request.Method,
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
	if kind := entry.Request.Kind; kind != "" && kind != workspace.KindHTTP {
		return nil, fmt.Errorf("cli: send does not support kind %q", kind)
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
