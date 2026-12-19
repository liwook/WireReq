package appui

import (
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"regexp"
	"strings"

	"github.com/liwook/WireReq/internal/workspace"
)

var environmentVariablePattern = regexp.MustCompile(`\{\{([^{}]+)\}\}`)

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

func (a *App) resolveRequest(spec workspace.Request) (workspace.Request, error) {
	values := a.interpolationVars()
	var err error

	if spec.URL, err = resolveText(spec.URL, "URL", values); err != nil {
		return workspace.Request{}, err
	}
	if spec.PathParams, err = resolveKV(spec.PathParams, i18n.S("路径参数"), values, false); err != nil {
		return workspace.Request{}, err
	}
	if spec.QueryParams, err = resolveKV(spec.QueryParams, i18n.S("查询参数"), values, true); err != nil {
		return workspace.Request{}, err
	}
	if spec.Headers, err = resolveKV(spec.Headers, i18n.S("请求头"), values, true); err != nil {
		return workspace.Request{}, err
	}
	if spec.Auth, err = resolveAuth(spec.Auth, values); err != nil {
		return workspace.Request{}, err
	}
	if spec.Subprotocol, err = resolveText(spec.Subprotocol, i18n.S("WebSocket 子协议"), values); err != nil {
		return workspace.Request{}, err
	}
	if spec.Body, err = resolveBody(spec.Body, values); err != nil {
		return workspace.Request{}, err
	}
	return spec, nil
}

func resolveText(value, where string, values map[string]string) (string, error) {
	if !strings.Contains(value, "{{") {
		return value, nil
	}
	missing := ""
	foundMissing := false
	resolved := environmentVariablePattern.ReplaceAllStringFunc(value, func(match string) string {
		name := strings.TrimSpace(match[2 : len(match)-2])
		replacement, ok := values[name]
		if !ok {
			if !foundMissing {
				missing = name
				foundMissing = true
			}
			return match
		}
		return replacement
	})
	if foundMissing {
		return "", fmt.Errorf(i18n.S("%s中使用了未定义的环境变量 {{%s}}"), where, missing)
	}
	return resolved, nil
}

func resolveKV(rows []workspace.KV, where string, values map[string]string, resolveKeys bool) ([]workspace.KV, error) {
	if len(rows) == 0 {
		return rows, nil
	}
	out := append([]workspace.KV(nil), rows...)
	for i := range out {
		if !out[i].Enabled {
			continue
		}
		rowLabel := fmt.Sprintf(i18n.S("%s第 %d 行"), where, i+1)
		var err error
		if resolveKeys {
			if out[i].Key, err = resolveText(out[i].Key, rowLabel+i18n.S("的键"), values); err != nil {
				return nil, err
			}
		}
		if out[i].Value, err = resolveText(out[i].Value, rowLabel+i18n.S("的值"), values); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func resolveAuth(auth workspace.Auth, values map[string]string) (workspace.Auth, error) {
	var err error
	if auth.Username, err = resolveText(auth.Username, i18n.S("鉴权用户名"), values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.Token.Value, err = resolveText(auth.Token.Value, "Bearer Token", values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.Password.Value, err = resolveText(auth.Password.Value, i18n.S("鉴权密码"), values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.APIKeyName, err = resolveText(auth.APIKeyName, i18n.S("API Key 名称"), values); err != nil {
		return workspace.Auth{}, err
	}
	if auth.APIKeyValue.Value, err = resolveText(auth.APIKeyValue.Value, i18n.S("API Key 值"), values); err != nil {
		return workspace.Auth{}, err
	}
	return auth, nil
}

func resolveBody(body workspace.Body, values map[string]string) (workspace.Body, error) {
	var err error
	switch body.Mode {
	case workspace.BodyJSON, workspace.BodyText:
		if body.Text, err = resolveText(body.Text, i18n.S("请求体"), values); err != nil {
			return workspace.Body{}, err
		}
	case workspace.BodyForm:
		if body.Form, err = resolveKV(body.Form, i18n.S("表单"), values, true); err != nil {
			return workspace.Body{}, err
		}
	case workspace.BodyMultipart:
		parts := append([]workspace.MultipartPart(nil), body.Multipart...)
		for i := range parts {
			if !parts[i].Enabled {
				continue
			}
			partLabel := fmt.Sprintf(i18n.S("Multipart 第 %d 个字段"), i+1)
			if parts[i].Name, err = resolveText(parts[i].Name, partLabel+i18n.S("的名称"), values); err != nil {
				return workspace.Body{}, err
			}
			if parts[i].ContentType, err = resolveText(parts[i].ContentType, partLabel+i18n.S("的内容类型"), values); err != nil {
				return workspace.Body{}, err
			}
			if parts[i].Kind == "file" {
				if parts[i].FilePath, err = resolveText(parts[i].FilePath, partLabel+i18n.S("的文件路径"), values); err != nil {
					return workspace.Body{}, err
				}
			} else if parts[i].Value, err = resolveText(parts[i].Value, partLabel+i18n.S("的值"), values); err != nil {
				return workspace.Body{}, err
			}
		}
		body.Multipart = parts
	case workspace.BodyBinary:
		if body.FilePath, err = resolveText(body.FilePath, i18n.S("二进制文件路径"), values); err != nil {
			return workspace.Body{}, err
		}
	}
	return body, nil
}
