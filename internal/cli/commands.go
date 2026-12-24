package cli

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
