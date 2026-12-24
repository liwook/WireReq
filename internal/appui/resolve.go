package appui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/resolve"
	"github.com/liwook/WireReq/internal/workspace"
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
		PathParams:   i18n.S("路径参数"),
		QueryParams:  i18n.S("查询参数"),
		Headers:      i18n.S("请求头"),
		Subprotocol:  i18n.S("WebSocket 子协议"),
		AuthUsername: i18n.S("鉴权用户名"),
		BearerToken:  "Bearer Token",
		AuthPassword: i18n.S("鉴权密码"),
		APIKeyName:   i18n.S("API Key 名称"),
		APIKeyValue:  i18n.S("API Key 值"),
		Body:         i18n.S("请求体"),
		Form:         i18n.S("表单"),
		Multipart:    "Multipart",
		BinaryFile:   i18n.S("二进制文件路径"),
		RowKey: func(where string, i int) string {
			return fmt.Sprintf(i18n.S("%s第 %d 行"), where, i+1) + i18n.S("的键")
		},
		RowValue: func(where string, i int) string {
			return fmt.Sprintf(i18n.S("%s第 %d 行"), where, i+1) + i18n.S("的值")
		},
		PartName: func(i int) string {
			return fmt.Sprintf(i18n.S("Multipart 第 %d 个字段"), i+1) + i18n.S("的名称")
		},
		PartContentType: func(i int) string {
			return fmt.Sprintf(i18n.S("Multipart 第 %d 个字段"), i+1) + i18n.S("的内容类型")
		},
		PartFilePath: func(i int) string {
			return fmt.Sprintf(i18n.S("Multipart 第 %d 个字段"), i+1) + i18n.S("的文件路径")
		},
		PartValue: func(i int) string {
			return fmt.Sprintf(i18n.S("Multipart 第 %d 个字段"), i+1) + i18n.S("的值")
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
			return workspace.Request{}, fmt.Errorf(i18n.S("%s中使用了未定义的环境变量 {{%s}}"), missing.Where, missing.Name)
		}
		return workspace.Request{}, err
	}
	return resolved, nil
}
