package appui

import (
	"errors"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
	"github.com/liwook/WireReq/internal/workspace"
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
				env.secretError.Set(i18n.S("读取凭据失败：") + err.Error())
				failed++
			default:
				variable.value.Set(value)
			}
		}
	}
	if failed > 0 {
		a.logger.Warn("load environment secrets failed", "count", failed)
		a.notice.Set(fmt.Sprintf(i18n.S("%d 个环境变量凭据无法读取，请检查系统凭据存储。"), failed))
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
		msg := i18n.S("环境凭据保存失败：") + err.Error()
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
		a.notice.Set(i18n.S("环境凭据清理失败：") + firstErr.Error())
	}
}

func (a *App) deleteEnvVariable(env *environment, variable *envVariable) {
	if variable == nil {
		return
	}
	if err := a.secretStore.Delete(secrets.EnvironmentKey(env.id, variable.id)); err != nil {
		a.logger.Warn("delete environment variable secret failed", "environmentID", env.id, "err", err)
		msg := i18n.S("环境凭据清理失败：") + err.Error()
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
			return fmt.Sprintf(i18n.S("删除环境“%s”？"), env.name.Get())
		},
		func() string {
			env := a.envDeleteTarget.Get()
			if env == nil {
				return ""
			}
			count := len(env.variables.Get())
			if count > 0 {
				return fmt.Sprintf(i18n.S("其中的 %d 个变量也会被删除，环境密钥会从系统凭据存储中移除。"), count)
			}
			return i18n.S("此操作无法撤销。")
		},
		ui.AlertButton{Label: i18n.S("取消"), OnClick: func() { a.envDeleteTarget.Set(nil) }},
		ui.AlertButton{Label: i18n.S("删除"), Destructive: true, OnClick: func() {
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
				ui.Text(i18n.L("环境管理")).Style(envManagerTitleStyle)
				ui.Spacer()
				ui.Button(i18n.L("关闭")).Label(i18n.S("关闭")).OnClick(func() { a.envManagerOpen.Set(false) })
			})
			ui.Row().Style(authRowStyle).Children(func() {
				ui.Text(i18n.L("当前环境")).Style(bodyModeLabelStyle)
				ui.SelectNamed(a.env, a.environmentIDs, a.environmentName).
					Label(i18n.S("当前环境")).Style(envManagerSelectStyle)
				ui.Button(i18n.L("新建")).Label(i18n.S("新建环境")).OnClick(func() { a.addEnvironment() }).
					Style(importButtonStyle)
				ui.Button(i18n.L("删除")).Label(i18n.S("删除环境")).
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
					ui.Text(i18n.L("环境名称")).Style(fieldLabelStyle)
					ui.TextInput(env.name).Label(i18n.S("环境名称")).Style(s.Width(s.Fill))
					ui.Row().Style(envVariableToolbarStyle).Children(func() {
						ui.Text(i18n.L("变量")).Style(sectionTitleStyle)
						ui.Spacer()
						ui.Button(i18n.L("+ 添加变量")).Label(i18n.S("添加变量")).OnClick(func() { env.addVariable() }).
							Style(kvAddButtonStyle)
					})
					ui.Text(env.secretError).Style(fieldErrorStyle).
						Hidden(func() bool { return env.secretError.Get() == "" })
					ui.Show(func() bool { return len(env.variables.Get()) == 0 },
						func() {
							ui.Column().Style(envEmptyStackStyle).Children(func() {
								ui.Text(i18n.L("还没有环境变量")).Style(envEmptyTitleStyle)
								ui.Text(i18n.L("添加变量后，可在请求中用 {{变量名}} 引用。")).Style(emptyTextStyle)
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
			ui.TextInput(variable.name).Placeholder(i18n.S("变量名")).Label(i18n.S("变量名")).
				Style(s.Grow(1), s.MinWidth(0))
			secret := ui.Checkbox(variable.secret, i18n.S("密钥"))
			secret.Label(i18n.S("密钥"))
			secret.Tooltip(i18n.S("将值保存到系统凭据存储，不写入工作区文件"))
			secret.OnChange(func() { a.envVariableSecretChanged(env) })
			secret.Style(envSecretStyle)
			ui.Button("×").Label(i18n.S("删除变量")).Tooltip(i18n.S("删除变量")).
				OnClick(func() { a.deleteEnvVariable(env, variable) }).
				Style(kvDeleteButtonStyle)
		})
		value := ui.TextInput(variable.value)
		value.OnChange(func() { a.envVariableValueChanged(env, variable) })
		value.OnFocusLeave(func() { a.envVariableValueLeft(env, variable) })
		value.Placeholder(i18n.S("变量值")).Password(variable.secret).Label(i18n.S("变量值")).
			Style(s.Width(s.Fill))
	})
}
