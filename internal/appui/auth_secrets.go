package appui

import (
	"errors"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
)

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
			req.authError.Set(i18n.S("读取凭据失败：") + err.Error())
			failed++
		default:
			target.Set(value)
			req.authError.Set("")
		}
	}
	if failed > 0 {
		a.logger.Warn("load auth secrets failed", "count", failed)
		a.notice.Set(fmt.Sprintf(i18n.S("%d 个已保存的凭据无法读取，请检查系统凭据存储。"), failed))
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
		msg := i18n.S("凭据保存失败：") + err.Error()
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
		a.notice.Set(i18n.S("凭据清理失败：") + firstErr.Error())
	}
}
