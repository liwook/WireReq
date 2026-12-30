package appui

import (
	"errors"
	"regexp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

const envSecretDebounce = 400 * time.Millisecond

func (a *App) loadEnvSecrets() {
	failed := 0
	for _, env := range a.envs.Peek() {
		for _, variable := range env.variables.Peek() {
			if !variable.secret.Peek() || variable.value.Peek() != "" {
				continue
			}
			value, err := a.secretStore.Get(secrets.EnvironmentKey(env.id, variable.id))
			switch {
			case errors.Is(err, secrets.ErrNotFound):
			case err != nil:
				env.secretError.Set(locales.Msg0007() + err.Error())
				failed++
			default:
				variable.value.Set(value)
			}
		}
	}
	if failed > 0 {
		a.logger.Warn("load environment secrets failed", "count", failed)
		a.notice.Set(locales.Msg0011(failed))
	}
}

func (a *App) envVariableValueChanged(env *environment, variable *envVariable) {
	if variable.secret.Peek() {
		a.envSecretChanged(env)
	}
}

func (a *App) envVariableValueLeft(env *environment, variable *envVariable) {
	if variable.secret.Peek() {
		a.flushEnvSecrets(env)
	}
}

func (a *App) envVariableSecretChanged(env *environment) {
	a.flushEnvSecrets(env)
}

func (a *App) envSecretChanged(env *environment) {
	if env.secretTimer != nil {
		env.secretTimer()
		env.secretTimer = nil
	}
	c := ui.Current()
	env.secretTimer = c.After(envSecretDebounce, func() {
		env.secretTimer = nil
		a.saveEnvSecrets(env)
	})
}

func (a *App) flushEnvSecrets(env *environment) {
	if env.secretTimer != nil {
		env.secretTimer()
		env.secretTimer = nil
	}
	a.saveEnvSecrets(env)
}

func (a *App) saveEnvSecrets(env *environment) {
	if err := a.writeEnvSecrets(env); err != nil {
		a.logger.Error("save environment secrets failed", "environmentID", env.id, "err", err)
		msg := locales.Msg0012() + err.Error()
		env.secretError.Set(msg)
		a.notice.Set(msg)
		return
	}
	env.secretError.Set("")
}

func (a *App) writeEnvSecrets(env *environment) error {
	var firstErr error
	for _, variable := range env.variables.Peek() {
		key := secrets.EnvironmentKey(env.id, variable.id)
		var err error
		if variable.secret.Peek() && strings.TrimSpace(variable.value.Peek()) != "" {
			err = a.secretStore.Set(key, variable.value.Peek())
		} else {
			err = a.secretStore.Delete(key)
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (a *App) flushPendingEnvSecrets() {
	for _, env := range a.envs.Peek() {
		if env.secretTimer == nil {
			continue
		}
		env.secretTimer()
		env.secretTimer = nil
		if err := a.writeEnvSecrets(env); err != nil {
			a.logger.Error("flush environment secrets failed", "environmentID", env.id, "err", err)
		}
	}
}

func (a *App) addEnvironment() {
	env := environmentFromModel(workspace.Environment{
		ID:   workspace.NewID("env"),
		Name: "新环境",
	})
	environments := append([]*environment(nil), a.envs.Peek()...)
	environments = append(environments, env)
	a.envs.Set(environments)
	a.env.Set(env.id)
}

func (a *App) beginDeleteEnvironment(env *environment) {
	if env == nil || a.environmentByID(env.id) != env || len(a.envs.Peek()) <= 1 {
		return
	}
	a.envDeleteTarget.Set(env)
	a.envDeleteOpen.Set(true)
}

func (a *App) deleteEnvironment(env *environment) {
	if env == nil || a.environmentByID(env.id) != env || len(a.envs.Peek()) <= 1 {
		return
	}
	if env.secretTimer != nil {
		env.secretTimer()
		env.secretTimer = nil
	}
	var firstErr error
	for _, variable := range env.variables.Peek() {
		if err := a.secretStore.Delete(secrets.EnvironmentKey(env.id, variable.id)); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	environments := make([]*environment, 0, len(a.envs.Peek())-1)
	for _, existing := range a.envs.Peek() {
		if existing != env {
			environments = append(environments, existing)
		}
	}
	a.envs.Set(environments)
	if a.env.Peek() == env.id && len(environments) > 0 {
		a.env.Set(environments[0].id)
	}
	if firstErr != nil {
		a.logger.Warn("delete environment secrets failed", "environmentID", env.id, "err", firstErr)
		a.notice.Set(locales.Msg0014() + firstErr.Error())
	}
}

func (a *App) deleteEnvVariable(env *environment, variable *envVariable) {
	if variable == nil {
		return
	}
	if err := a.secretStore.Delete(secrets.EnvironmentKey(env.id, variable.id)); err != nil {
		a.logger.Warn("delete environment variable secret failed", "environmentID", env.id, "err", err)
		msg := locales.Msg0014() + err.Error()
		env.secretError.Set(msg)
		a.notice.Set(msg)
	}
	env.removeVariable(variable.id)
}

func (a *App) environmentDeleteDialog() {
	ui.AlertDialog(a.envDeleteOpen,
		func() string {
			env := a.envDeleteTarget.Get()
			if env == nil {
				return ""
			}
			return locales.Msg0015(env.name.Get())
		},
		func() string {
			env := a.envDeleteTarget.Get()
			if env == nil {
				return ""
			}
			count := len(env.variables.Get())
			if count > 0 {
				return locales.Msg0016(count)
			}
			return locales.Msg0017()
		},
		ui.AlertButton{Label: locales.Msg0018(), OnClick: func() { a.envDeleteTarget.Set(nil) }},
		ui.AlertButton{Label: locales.Msg0019(), Destructive: true, OnClick: func() {
			env := a.envDeleteTarget.Peek()
			a.envDeleteTarget.Set(nil)
			a.deleteEnvironment(env)
		}},
	)
}

func (a *App) environmentDialog() {
	ui.Dialog(a.envManagerOpen, func(_ ui.Element) {
		ui.Column().Style(envManagerStyle).Children(func() {
			ui.Row().Style(envManagerHeaderStyle).Children(func() {
				ui.Text(locales.Msg0020).Style(envManagerTitleStyle)
				ui.Spacer()
				ui.Button(locales.Msg0021).Label(locales.Msg0021()).OnClick(func() { a.envManagerOpen.Set(false) })
			})
			ui.Row().Style(authRowStyle).Children(func() {
				ui.Text(locales.Msg0022).Style(bodyModeLabelStyle)
				ui.SelectNamed(a.env, a.environmentIDs, a.environmentName).
					Label(locales.Msg0022()).Style(envManagerSelectStyle)
				ui.Button(locales.Msg0023).Label(locales.Msg0024()).OnClick(func() { a.addEnvironment() }).
					Style(importButtonStyle)
				ui.Button(locales.Msg0019).Label(locales.Msg0025()).
					Disabled(func() bool { return len(a.envs.Get()) <= 1 }).
					OnClick(func() {
						if env := a.activeEnvironment(); env != nil {
							a.beginDeleteEnvironment(env)
						}
					}).Style(importButtonStyle)
			})
			ui.DynamicOn(func() *environment { return a.activeEnvironment() }, func(env *environment) {
				if env == nil {
					return
				}
				ui.Column().Style(envManagerBodyStyle).Children(func() {
					ui.Text(locales.Msg0026).Style(fieldLabelStyle)
					ui.TextInput(env.name).Label(locales.Msg0026()).Style(s.Width(s.Fill))
					ui.Row().Style(envVariableToolbarStyle).Children(func() {
						ui.Text(locales.Msg0027).Style(sectionTitleStyle)
						ui.Spacer()
						ui.Button(locales.Msg0028).Label(locales.Msg0029()).OnClick(func() { env.addVariable() }).
							Style(kvAddButtonStyle)
					})
					ui.Text(env.secretError).Style(fieldErrorStyle).
						Hidden(func() bool { return env.secretError.Get() == "" })
					ui.Show(func() bool { return len(env.variables.Get()) == 0 },
						func() {
							ui.Column().Style(envEmptyStackStyle).Children(func() {
								ui.Text(locales.Msg0030).Style(envEmptyTitleStyle)
								ui.Text(locales.Msg0031).Style(emptyTextStyle)
							})
						},
						func() {
							ui.ScrollView().Style(envVariableListStyle).Children(func() {
								ui.For(env.variables, func(variable *envVariable) string { return variable.id }, func(variable *envVariable) {
									a.envVariableView(env, variable)
								})
							})
						})
				})
			})
		})
	})
}

func (a *App) envVariableView(env *environment, variable *envVariable) {
	ui.Column().Style(envVariableCardStyle).Children(func() {
		ui.Row().Style(envVariableRowStyle).Children(func() {
			ui.TextInput(variable.name).Placeholder(locales.Msg0032()).Label(locales.Msg0032()).
				Style(s.Grow(1), s.MinWidth(0))
			secret := ui.Checkbox(variable.secret, locales.Msg0033())
			secret.Label(locales.Msg0033())
			secret.Tooltip(locales.Msg0034())
			secret.OnChange(func() { a.envVariableSecretChanged(env) })
			secret.Style(envSecretStyle)
			ui.Button("×").Label(locales.Msg0035()).Tooltip(locales.Msg0035()).
				OnClick(func() { a.deleteEnvVariable(env, variable) }).
				Style(kvDeleteButtonStyle)
		})
		value := ui.TextInput(variable.value)
		value.OnChange(func() { a.envVariableValueChanged(env, variable) })
		value.OnFocusLeave(func() { a.envVariableValueLeft(env, variable) })
		value.Placeholder(locales.Msg0036()).Password(variable.secret).Label(locales.Msg0036()).
			Style(s.Width(s.Fill))
	})
}

const authSecretDebounce = 400 * time.Millisecond

// secretTemplatePattern matches values made only of {{variable}} expressions.
// Such values are configuration, not credentials, and stay in the workspace
// file. A secret with any literal text around the expression stays a secret.
var secretTemplatePattern = regexp.MustCompile(`^\s*(?:\{\{[^{}]+\}\}\s*)+$`)

func isSecretTemplate(value string) bool {
	return secretTemplatePattern.MatchString(value)
}

func (a *App) installSecretNotice() {
	ui.Effect(func() {
		if msg := a.notice.Get(); msg != "" {
			ui.Current().Toast(msg)
		}
	})
}

func (a *App) loadAuthSecrets() {
	failed := 0
	for _, req := range a.requests {
		var field string
		var target *ui.Signal[string]
		switch req.authType.Peek() {
		case authBearer:
			field, target = secrets.AuthTokenField, req.authToken
		case authBasic:
			field, target = secrets.AuthPasswordField, req.authPassword
		case authAPIKey:
			field, target = secrets.AuthAPIKeyField, req.authAPIKeyValue
		default:
			continue
		}
		if target.Peek() != "" {
			continue
		}
		value, err := a.secretStore.Get(secrets.AuthKey(req.id, field))
		switch {
		case errors.Is(err, secrets.ErrNotFound):
			req.authError.Set("")
		case err != nil:
			req.authError.Set(locales.Msg0007() + err.Error())
			failed++
		default:
			target.Set(value)
			req.authError.Set("")
		}
	}
	if failed > 0 {
		a.logger.Warn("load auth secrets failed", "count", failed)
		a.notice.Set(locales.Msg0008(failed))
	}
}

func (a *App) authTypeChanged(req *request) {
	a.flushAuthSecrets(req)
}

func (a *App) authSecretChanged(req *request) {
	if req.authTimer != nil {
		req.authTimer()
		req.authTimer = nil
	}
	c := ui.Current()
	req.authTimer = c.After(authSecretDebounce, func() {
		req.authTimer = nil
		a.saveAuthSecrets(req)
	})
}

func (a *App) flushAuthSecrets(req *request) {
	if req.authTimer != nil {
		req.authTimer()
		req.authTimer = nil
	}
	a.saveAuthSecrets(req)
}

func (a *App) saveAuthSecrets(req *request) {
	if err := a.writeAuthSecrets(req); err != nil {
		a.logger.Error("save auth secret failed", "requestID", req.id, "err", err)
		msg := locales.Msg0009() + err.Error()
		req.authError.Set(msg)
		a.notice.Set(msg)
		return
	}
	req.authError.Set("")
}

func (a *App) writeAuthSecrets(req *request) error {
	var firstErr error
	update := func(field, value string, active bool) {
		key := secrets.AuthKey(req.id, field)
		var err error
		if active && strings.TrimSpace(value) != "" && !isSecretTemplate(value) {
			err = a.secretStore.Set(key, value)
		} else {
			err = a.secretStore.Delete(key)
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	kind := req.authType.Peek()
	update(secrets.AuthTokenField, req.authToken.Peek(), kind == authBearer)
	update(secrets.AuthPasswordField, req.authPassword.Peek(), kind == authBasic)
	update(secrets.AuthAPIKeyField, req.authAPIKeyValue.Peek(), kind == authAPIKey)
	return firstErr
}

func (a *App) flushPendingAuthSecrets() {
	for _, req := range a.requests {
		if req.authTimer == nil {
			continue
		}
		req.authTimer()
		req.authTimer = nil
		if err := a.writeAuthSecrets(req); err != nil {
			a.logger.Error("flush auth secrets failed", "requestID", req.id, "err", err)
		}
	}
}

func (a *App) forgetRequestSecrets(requestIDs map[string]bool) {
	var firstErr error
	for id := range requestIDs {
		req := a.requests[id]
		if req == nil {
			continue
		}
		if req.authTimer != nil {
			req.authTimer()
			req.authTimer = nil
		}
		for _, field := range []string{secrets.AuthTokenField, secrets.AuthPasswordField, secrets.AuthAPIKeyField} {
			if err := a.secretStore.Delete(secrets.AuthKey(id, field)); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	if firstErr != nil {
		a.logger.Warn("delete auth secrets failed", "err", firstErr)
		a.notice.Set(locales.Msg0010() + firstErr.Error())
	}
}

type environment struct {
	id          string
	name        *ui.Signal[string]
	variables   *ui.Signal[[]*envVariable]
	secretTimer func()
	secretError *ui.Signal[string]
}

type envVariable struct {
	id     string
	name   *ui.Signal[string]
	value  *ui.Signal[string]
	secret *ui.Signal[bool]
}

func environmentFromModel(m workspace.Environment) *environment {
	env := &environment{
		id:          m.ID,
		name:        ui.NewSignal(m.Name),
		secretError: ui.NewSignal(""),
	}
	variables := make([]*envVariable, 0, len(m.Variables))
	for _, variable := range m.Variables {
		variables = append(variables, envVariableFromModel(variable))
	}
	env.variables = ui.NewSignalFunc(variables, nil)
	return env
}

func envVariableFromModel(m workspace.Variable) *envVariable {
	id := m.ID
	if id == "" {
		id = workspace.NewID("var")
	}
	return &envVariable{
		id:     id,
		name:   ui.NewSignal(m.Name),
		value:  ui.NewSignal(m.Value),
		secret: ui.NewSignal(m.Secret),
	}
}

func (e *environment) addVariable() *envVariable {
	variable := &envVariable{
		id:     workspace.NewID("var"),
		name:   ui.NewSignal(""),
		value:  ui.NewSignal(""),
		secret: ui.NewSignal(false),
	}
	e.variables.Update(func(variables []*envVariable) []*envVariable {
		return append(variables, variable)
	})
	return variable
}

func (e *environment) removeVariable(id string) {
	e.variables.Update(func(variables []*envVariable) []*envVariable {
		out := make([]*envVariable, 0, len(variables))
		for _, variable := range variables {
			if variable.id != id {
				out = append(out, variable)
			}
		}
		return out
	})
}

func (e *environment) findVariable(id string) *envVariable {
	for _, variable := range e.variables.Get() {
		if variable.id == id {
			return variable
		}
	}
	return nil
}

func (e *environment) toWorkspace() workspace.Environment {
	out := workspace.Environment{ID: e.id, Name: e.name.Get()}
	for _, variable := range e.variables.Get() {
		out.Variables = append(out.Variables, variable.toWorkspace(e.id))
	}
	return out
}

func (v *envVariable) toWorkspace(environmentID string) workspace.Variable {
	out := workspace.Variable{
		ID:   v.id,
		Name: v.name.Get(),
	}
	if v.secret.Get() {
		out.Secret = true
		out.SecretRef = secrets.EnvironmentKey(environmentID, v.id)
	} else {
		out.Value = v.value.Get()
	}
	return out
}

func buildRuntimeEnvironments(values []workspace.Environment) []*environment {
	out := make([]*environment, 0, len(values))
	for _, value := range values {
		out = append(out, environmentFromModel(value))
	}
	return out
}
