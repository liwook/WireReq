package appui

import (
	"errors"
	"strings"

	"github.com/liwook/WireReq/internal/resolve"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

func (a *App) interpolationVars() map[string]string {
	values := map[string]string{}
	env := a.activeEnvironment()
	if env == nil {
		return values
	}
	for _, variable := range env.variables.Get() {
		name := strings.TrimSpace(variable.name.Get())
		if name == "" {
			continue
		}
		values[name] = variable.value.Get()
	}
	return values
}

func appResolveLabels() resolve.Labels {
	return resolve.Labels{
		URL:          "URL",
		PathParams:   locales.Msg0078(),
		QueryParams:  locales.Msg0077(),
		Headers:      locales.Msg0216(),
		Subprotocol:  locales.Msg0217(),
		AuthUsername: locales.Msg0222(),
		BearerToken:  "Bearer Token",
		AuthPassword: locales.Msg0223(),
		APIKeyName:   locales.Msg0106(),
		APIKeyValue:  locales.Msg0108(),
		Body:         locales.Msg0224(),
		Form:         locales.Msg0206(),
		Multipart:    "Multipart",
		BinaryFile:   locales.Msg0229(),
		RowKey: func(where string, i int) string {
			return locales.Msg0219(where, i+1) + locales.Msg0220()
		},
		RowValue: func(where string, i int) string {
			return locales.Msg0219(where, i+1) + locales.Msg0221()
		},
		PartName: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0226()
		},
		PartContentType: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0227()
		},
		PartFilePath: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0228()
		},
		PartValue: func(i int) string {
			return locales.Msg0225(i+1) + locales.Msg0221()
		},
	}
}

// resolveRequest is a thin adapter over the pure resolver: it collects
// interpolation values from the active environment, then localizes errors.
func (a *App) resolveRequest(spec workspace.Request) (workspace.Request, error) {
	labels := appResolveLabels()
	resolved, err := resolve.Request(spec, a.interpolationVars(), &labels)
	if err != nil {
		var missing *resolve.UndefinedVariableError
		if errors.As(err, &missing) {
			return workspace.Request{}, errors.New(locales.Msg0218(missing.Where, missing.Name))
		}
		return workspace.Request{}, err
	}
	return resolved, nil
}

// resolvedURLPreview expands {{variables}} in raw for the active environment.
// The second return value reports an undefined variable, so the UI can
// highlight the message. Raw URLs without variables return an empty string.
func (a *App) resolvedURLPreview(raw string) (string, bool) {
	if !strings.Contains(raw, "{{") {
		return "", false
	}
	resolved, err := resolve.Request(workspace.Request{URL: raw}, a.interpolationVars(), nil)
	if err == nil {
		return resolved.URL, false
	}
	var missing *resolve.UndefinedVariableError
	if errors.As(err, &missing) {
		return locales.Msg0218("URL", missing.Name), true
	}
	return err.Error(), true
}
