package appui

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/secrets"
)

const authSecretDebounce = 400 * time.Millisecond

// secretTemplatePattern matches values made only of {{variable}} expressions.
// Such values are configuration, not credentials, and stay in the workspace
// file. A token with any literal text around the expression is a secret.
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
		if req.authType.Peek() != authBearer || req.authValue.Peek() != "" {
			continue
		}
		value, err := a.secretStore.Get(secrets.AuthKey(req.id, secrets.AuthTokenField))
		switch {
		case errors.Is(err, secrets.ErrNotFound):
			req.authError.Set("")
		case err != nil:
			req.authError.Set("读取凭据失败：" + err.Error())
			failed++
		default:
			req.authValue.Set(value)
			req.authError.Set("")
		}
	}
	if failed > 0 {
		a.notice.Set(fmt.Sprintf("%d 个已保存的凭据无法读取，请检查系统凭据存储。", failed))
	}
}

func (a *App) authTypeChanged(req *request) {
	a.flushAuthSecret(req)
}

func (a *App) authValueChanged(req *request) {
	if req.authTimer != nil {
		req.authTimer()
		req.authTimer = nil
	}
	c := ui.Current()
	req.authTimer = c.After(authSecretDebounce, func() {
		req.authTimer = nil
		a.saveAuthSecret(req)
	})
}

func (a *App) flushAuthSecret(req *request) {
	if req.authTimer != nil {
		req.authTimer()
		req.authTimer = nil
	}
	a.saveAuthSecret(req)
}

func (a *App) saveAuthSecret(req *request) {
	if err := a.writeAuthSecret(req); err != nil {
		msg := "凭据保存失败：" + err.Error()
		req.authError.Set(msg)
		a.notice.Set(msg)
		return
	}
	req.authError.Set("")
}

func (a *App) writeAuthSecret(req *request) error {
	key := secrets.AuthKey(req.id, secrets.AuthTokenField)
	value := req.authValue.Peek()
	if req.authType.Peek() == authBearer && strings.TrimSpace(value) != "" && !isSecretTemplate(value) {
		return a.secretStore.Set(key, value)
	}
	return a.secretStore.Delete(key)
}

func (a *App) flushPendingAuthSecrets() {
	for _, req := range a.requests {
		if req.authTimer == nil {
			continue
		}
		req.authTimer()
		req.authTimer = nil
		_ = a.writeAuthSecret(req)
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
		if req.authType.Peek() != authBearer {
			continue
		}
		if err := a.secretStore.Delete(secrets.AuthKey(id, secrets.AuthTokenField)); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		a.notice.Set("凭据清理失败：" + firstErr.Error())
	}
}
