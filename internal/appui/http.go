package appui

import (
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var httpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

var bodyModeOptions = []string{bodyJSON, bodyText, bodyForm, bodyMultipart, bodyBinary, bodyNone}

func enabledKVRows(list *kvList) int {
	n := 0
	for _, row := range list.rows.Get() {
		if row.enabled.Get() {
			n++
		}
	}
	return n
}

func requestSectionCount(req *request, section int) int {
	switch section {
	case 0:
		return enabledKVRows(req.params) + enabledKVRows(req.pathParams)
	case 1:
		return enabledKVRows(req.headers)
	case 2:
		if req.bodyMode.Get() != bodyNone {
			return 1
		}
	case 3:
		if req.authType.Get() != authNone {
			return 1
		}
	}
	return 0
}

func (a *App) httpWorkspace(req *request) {
	a.httpMain(req)
}

func (a *App) httpMain(req *request) {
	ui.SplitVertical(a.requestHeight,
		func() { a.httpRequest(req) },
		func() { a.httpResponse(req) },
	).Limits(ui.SplitLimits{FirstMin: 220, FirstMax: 520, SecondMin: 220}).
		Reset(requestHeightDefault).
		Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) httpRequest(req *request) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(requestBarStyle).Children(func() {
			methodSelect := ui.Select(req.method, httpMethods).Label(i18n.S("请求方法")).Style(requestMethodStyle)
			methodSelect.Style(s.Dynamic(func() s.Attr {
				c := methodColor(req.method.Get())
				return s.Of(s.Background(c.Alpha(0.10)), s.BorderColor(c), s.TextColor(c))
			}))
			ui.TextInput(req.url).Placeholder(i18n.S("输入请求 URL")).Label(i18n.S("请求 URL")).Style(requestURLStyle)
			ui.Show(func() bool { return !req.sending.Get() },
				func() {
					ui.PrimaryButton(i18n.L("发送")).Label(i18n.S("发送")).Tooltip(shortcutTooltip(i18n.S("发送请求"), ui.Cmd, ui.KeyEnter)).
						OnClick(func() { a.sendRequest(req) }).Style(requestSendStyle)
				},
				func() {
					ui.Button(i18n.L("取消")).Label(i18n.S("取消")).
						Tooltip(shortcutTooltip(i18n.S("取消本次请求"), ui.Cmd, ui.KeyPeriod) + i18n.S(" 或 ") + ui.ShortcutText(0, ui.KeyEscape)).
						OnClick(func() { a.cancelRequest(req) }).Style(requestSendStyle)
				})
		})

		ui.Row().Style(optionTabsRowStyle).Children(func() {
			tabs := ui.Tabs(req.section, "Params", "Headers", "Body", "Auth")
			tabs.Label(i18n.S("请求配置"))
			for section := range 4 {
				index := section
				tabs.Choice(index).Children(func() {
					ui.Show(func() bool { return requestSectionCount(req, index) > 0 }, func() {
						ui.Text(func() string { return fmt.Sprintf("%d", requestSectionCount(req, index)) }).
							Style(countBadgeStyle)
					})
				})
			}
		})

		ui.Box().Style(requestContentStyle).Children(func() {
			a.paramsPanel(req).Hidden(func() bool { return req.section.Get() != 0 })
			kvPanel(req.headers).Hidden(func() bool { return req.section.Get() != 1 })
			a.httpBodyPanel(req).Hidden(func() bool { return req.section.Get() != 2 })
			a.httpAuthPanel(req).Hidden(func() bool { return req.section.Get() != 3 })
		})
	})
}

func (a *App) paramsPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			control := ui.Segmented(req.paramsTab, i18n.S("查询参数"), i18n.S("路径参数"))
			control.Label(i18n.S("参数类型"))
			control.Choice(0).Label(i18n.S("查询参数"))
			control.Choice(1).Label(i18n.S("路径参数"))
			control.Style(paramsTypeStyle)
			ui.Spacer()
			ui.Text(i18n.L("URL 路径中使用 {name} 占位")).Style(paramsHintStyle).
				Hidden(func() bool { return req.paramsTab.Get() != 1 })
		})
		ui.Show(func() bool { return req.paramsTab.Get() == 0 },
			func() { kvPanel(req.params) },
			func() { kvPanel(req.pathParams) })
	})
	return panel
}

func (a *App) httpBodyPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(bodyToolbarStyle).Children(func() {
			ui.Text(i18n.L("Body 类型")).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.bodyMode, bodyModeOptions, localizedBodyMode).
				OnChange(func() { a.bodyModeChanged(req) }).
				Label(i18n.S("Body 类型")).Style(bodyTypeSelectStyle)
		})
		ui.DynamicOn(func() string { return req.bodyMode.Get() }, func(mode string) {
			switch mode {
			case bodyJSON, bodyText:
				ui.Box().Style(editorFrameStyle).Children(func() {
					editor.View(req.body).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			case bodyForm:
				a.formBodyPanel(req)
			case bodyMultipart:
				a.multipartBodyPanel(req)
			case bodyBinary:
				a.binaryBodyPanel(req)
			default:
				emptyState("∅", i18n.L("没有请求体"), i18n.L("Body 类型选择“无”时不会发送请求体。"))
			}
		})
	})
	return panel
}

func (a *App) bodyModeChanged(req *request) {
	if req.bodyMode.Peek() == bodyJSON {
		req.body.Buffer.SetLanguage(editor.LanguageNamed("JSON"))
		return
	}
	req.body.Buffer.SetLanguage(nil)
}

func (a *App) formBodyPanel(req *request) {
	ui.Column().Style(panelFillStyle).Children(func() {
		ui.Text("application/x-www-form-urlencoded").Style(paramsHintStyle)
		kvPanel(req.form)
	})
}

func (a *App) multipartBodyPanel(req *request) {
	ui.Column().Style(panelFillStyle).Children(func() {
		ui.Row().Style(multipartToolbarStyle).Children(func() {
			ui.Text("multipart/form-data").Style(paramsHintStyle)
			ui.Spacer()
			ui.Button(i18n.L("+ 文本字段")).Label(i18n.S("添加文本字段")).Tooltip(i18n.S("添加文本字段")).
				OnClick(func() { req.multipart.add(multipartText) }).Style(kvAddButtonStyle)
			ui.Button(i18n.L("+ 文件")).Label(i18n.S("添加文件")).Tooltip(i18n.S("添加文件")).
				OnClick(func() { req.multipart.add(multipartFile) }).Style(kvAddButtonStyle)
		})
		ui.Show(func() bool { return len(req.multipart.parts.Get()) == 0 },
			func() {
				emptyState("◫", i18n.L("还没有 Multipart 字段"), i18n.L("添加文本字段或文件后即可发送。"))
			},
			func() {
				ui.ScrollView().Style(multipartListStyle).Children(func() {
					ui.For(req.multipart.parts, func(part *multipartPart) string { return part.id }, func(part *multipartPart) {
						multipartPartView(req.multipart, part)
					})
				})
			})
	})
}

func multipartPartView(list *multipartList, part *multipartPart) {
	ui.Column().Style(multipartCardStyle).Children(func() {
		ui.Row().Style(multipartRowStyle).Children(func() {
			ui.Checkbox(part.enabled, "").Label(i18n.S("启用此部分")).
				Style(s.Gap(0), s.Width(18), s.Height(18), s.NoShrink(true))
			ui.TextInput(part.name).Placeholder(i18n.S("字段名")).Label(i18n.S("字段名")).
				Style(s.Grow(1), s.MinWidth(0))
			kind := ui.SelectNamed(part.kind, []string{multipartText, multipartFile}, multipartKindName)
			kind.Label(i18n.S("部分类型")).Style(multipartKindStyle)
			ui.Button("×").Label(i18n.S("删除此部分")).Tooltip(i18n.S("删除此部分")).
				OnClick(func() { list.remove(part.id) }).Style(kvDeleteButtonStyle)
		})
		ui.Row().Style(multipartRowStyle).Children(func() {
			ui.Show(func() bool { return part.kind.Get() == multipartFile },
				func() {
					ui.TextInput(part.filePath).Placeholder(i18n.S("文件路径")).Label(i18n.S("文件路径")).
						Style(s.Grow(1), s.MinWidth(0))
				},
				func() {
					ui.TextInput(part.value).Placeholder(i18n.S("字段值")).Label(i18n.S("字段值")).
						Style(s.Grow(1), s.MinWidth(0))
				})
			ui.TextInput(part.contentType).Placeholder("Content-Type").Label(i18n.S("内容类型")).
				Style(multipartContentTypeStyle)
		})
	})
}

func (a *App) binaryBodyPanel(req *request) {
	ui.Column().Style(panelFillStyle).Children(func() {
		ui.Text(i18n.L("以原始字节发送文件内容")).Style(paramsHintStyle)
		ui.TextInput(req.binaryPath).Placeholder(i18n.S("输入文件路径")).Label(i18n.S("文件路径")).
			Style(s.Width(s.Fill))
	})
}

func (a *App) httpAuthPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(authRowStyle).Children(func() {
			ui.Text(i18n.L("鉴权类型")).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.authType, []string{authNone, authBearer, authBasic, authAPIKey}, localizedAuthType).
				OnChange(func() { a.authTypeChanged(req) }).
				Label(i18n.S("鉴权类型")).Style(authTypeStyle)
		})
		ui.DynamicOn(func() string { return req.authType.Get() }, func(kind string) {
			switch kind {
			case authBearer:
				a.bearerAuthFields(req)
			case authBasic:
				a.basicAuthFields(req)
			case authAPIKey:
				a.apiKeyAuthFields(req)
			default:
				ui.Text(i18n.L("当前请求不使用鉴权。")).Style(bodyModeLabelStyle)
			}
		})
		ui.Text(req.authError).Style(fieldErrorStyle).
			Hidden(func() bool { return req.authError.Get() == "" })
	})
	return panel
}

func (a *App) bearerAuthFields(req *request) {
	ui.Column().Style(fieldStackStyle).Children(func() {
		ui.Text("Token").Style(fieldLabelStyle)
		input := ui.TextInput(req.authToken)
		input.OnChange(func() { a.authSecretChanged(req) })
		input.OnFocusLeave(func() { a.flushAuthSecrets(req) })
		input.Placeholder(i18n.S("输入 Token 或 {{token}}")).
			Password(true).
			Label("Token").
			Style(tokenInputStyle)
	})
}

func (a *App) basicAuthFields(req *request) {
	ui.Column().Style(fieldStackStyle).Children(func() {
		ui.Text(i18n.L("用户名")).Style(fieldLabelStyle)
		ui.TextInput(req.authUsername).Placeholder(i18n.S("输入用户名")).
			Label(i18n.S("用户名")).Style(s.Width(400), s.MaxWidth(s.Fill))
		ui.Text(i18n.L("密码")).Style(fieldLabelStyle)
		password := ui.TextInput(req.authPassword)
		password.OnChange(func() { a.authSecretChanged(req) })
		password.OnFocusLeave(func() { a.flushAuthSecrets(req) })
		password.Placeholder(i18n.S("输入密码")).
			Password(true).
			Label(i18n.S("密码")).
			Style(s.Width(400), s.MaxWidth(s.Fill))
	})
}

func (a *App) apiKeyAuthFields(req *request) {
	ui.Column().Style(fieldStackStyle).Children(func() {
		ui.Text(i18n.L("API Key 名称")).Style(fieldLabelStyle)
		ui.TextInput(req.authAPIKeyName).Placeholder(i18n.S("例如 X-API-Key")).
			Label(i18n.S("API Key 名称")).Style(s.Width(400), s.MaxWidth(s.Fill))
		ui.Text(i18n.L("API Key 值")).Style(fieldLabelStyle)
		value := ui.TextInput(req.authAPIKeyValue)
		value.OnChange(func() { a.authSecretChanged(req) })
		value.OnFocusLeave(func() { a.flushAuthSecrets(req) })
		value.Placeholder(i18n.S("输入 API Key")).
			Password(true).
			Label(i18n.S("API Key 值")).
			Style(s.Width(400), s.MaxWidth(s.Fill))
		ui.Text(i18n.L("发送位置")).Style(fieldLabelStyle)
		ui.SelectNamed(req.authAPIKeyIn, []string{apiKeyHeader, apiKeyQuery}, apiKeyLocationName).
			Label(i18n.S("发送位置")).Style(s.Width(180), s.MinWidth(0))
	})
}

type responseViewKind uint8

const (
	responseEmptyView responseViewKind = iota
	responseLoadingView
	responseErrorView
	responseLiveView
	responseSavedView
)

type responseViewState struct {
	view        responseViewKind
	live        *responseVariant
	saved       *responseVariant
	err         string
	canShowLive bool
}

func hasLiveState(req *request) bool {
	return req.sending.Get() || req.sendErr.Get() != "" || req.live.Get() != nil
}

func responseState(req *request) responseViewState {
	showLive := req.showLive.Get()
	selected := req.selected.Get()
	if !showLive && selected != nil {
		return responseViewState{view: responseSavedView, saved: selected, canShowLive: hasLiveState(req)}
	}
	if req.sending.Get() {
		return responseViewState{view: responseLoadingView}
	}
	if err := req.sendErr.Get(); err != "" {
		return responseViewState{view: responseErrorView, err: err}
	}
	if live := req.live.Get(); live != nil {
		return responseViewState{view: responseLiveView, live: live}
	}
	if selected != nil {
		return responseViewState{view: responseSavedView, saved: selected, canShowLive: hasLiveState(req)}
	}
	return responseViewState{view: responseEmptyView}
}

func savedVariantShown(req *request, v *responseVariant) bool {
	state := responseState(req)
	return state.view == responseSavedView && state.saved == v
}

func (a *App) httpResponse(req *request) {
	ui.DynamicOn(func() responseViewState { return responseState(req) }, func(state responseViewState) {
		ui.Column().Style(responseStyle).Children(func() {
			a.responseToolbar(req, state)
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				switch state.view {
				case responseLoadingView:
					responseLoadingState()
				case responseErrorView:
					responseErrorState(state.err)
				case responseLiveView:
					a.responseView(req, state.live, false)
				case responseSavedView:
					if state.saved == nil {
						responseEmptyState()
						return
					}
					a.responseView(req, state.saved, state.canShowLive)
				default:
					responseEmptyState()
				}
			})
		})
	})
}

func (a *App) responseToolbar(req *request, state responseViewState) {
	var variant *responseVariant
	switch state.view {
	case responseLiveView:
		variant = state.live
	case responseSavedView:
		variant = state.saved
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		if variant != nil {
			responseStatusBar(req, variant, state.canShowLive)
		}
		ui.Row().Style(responseTabsRowStyle).Children(func() {
			tabs := ui.Tabs(req.responseTab, "Body", "Headers")
			tabs.Label(i18n.S("响应内容"))
			if variant != nil && len(variant.headers) > 0 {
				tabs.Choice(1).Children(func() {
					ui.Text(fmt.Sprintf("%d", len(variant.headers))).Style(countBadgeStyle)
				})
			}
			ui.Spacer()
			ui.Button(i18n.L("保存当前响应")).Label(i18n.S("保存当前响应")).
				Disabled(func() bool { return !canSaveCurrentResponse(req) }).
				Tooltip(func() string { return variantSaveHint(req) }).
				OnClick(func() { a.saveCurrentResponse(req) }).
				Style(responseLiveButtonStyle)
			a.variantMenuButton(req)
			if variant != nil {
				if variant.ed != nil {
					a.formatButton(variant)
				}
				ui.Show(func() bool { return variant.canPreviewImage && variant.showHex != nil }, func() {
					ui.Button(func() string {
						if variant.showHex.Get() {
							return i18n.S("图片")
						}
						return "Hex"
					}).Label(i18n.S("切换图片预览")).Tooltip(i18n.S("切换图片预览与十六进制视图")).
						OnClick(func() { variant.showHex.Set(!variant.showHex.Get()) }).
						Style(responseLiveButtonStyle)
				})
				ui.Button(i18n.L("复制")).Label(i18n.S("复制响应正文")).Tooltip(i18n.S("复制响应正文")).
					OnClick(func() { a.copyResponseBody(variant) }).
					Style(responseLiveButtonStyle)
				ui.Button(i18n.L("保存文件")).Label(i18n.S("保存响应正文")).Tooltip(i18n.S("保存响应正文")).
					Disabled(func() bool { return a.saveFile == nil }).
					OnClick(func() { a.saveResponseBody(variant) }).
					Style(responseLiveButtonStyle)
			}
		})
	})
}

func (a *App) formatButton(v *responseVariant) {
	label := func() string {
		if v.jsonFormatted.Get() {
			return i18n.S("格式化")
		}
		return i18n.S("原始")
	}
	button := ui.Button(label).Label(i18n.S("响应格式")).Tooltip(i18n.S("选择响应正文的显示格式")).
		Style(responseLiveButtonStyle)
	button.Menu(func(menu *ui.Menu) {
		kinds := []struct{ label, value string }{
			{i18n.S("自动（按 Content-Type）"), "auto"},
			{"JSON", "json"},
			{"HTML", "html"},
			{i18n.S("纯文本"), "text"},
		}
		for _, k := range kinds {
			item := k
			menu.Item(item.label).Radio(v.formatKind.Peek() == item.value).
				OnClick(func() {
					v.formatKind.Set(item.value)
					v.jsonFormatted.Set(true)
				})
		}
		menu.Separator()
		menu.Item(i18n.S("显示原文")).Radio(!v.jsonFormatted.Peek()).
			OnClick(func() { v.jsonFormatted.Set(false) })
		menu.Item(i18n.S("显示格式化结果")).Radio(v.jsonFormatted.Peek()).
			OnClick(func() { v.jsonFormatted.Set(true) })
	})
}

func startAsyncFormat(v *responseVariant, kind string) {
	if v == nil || v.formatBusy == nil {
		return
	}
	if v.asyncLaunched[kind] {
		return
	}
	if v.asyncLaunched == nil {
		v.asyncLaunched = map[string]bool{}
	}
	v.asyncLaunched[kind] = true
	v.formatBusy.Set(true)
	body := v.body
	ctx := ui.Current()
	go func() {
		formatted, ok := formatBodyByKind(body, kind)
		ctx.Post(func() { v.setFormattedEditor(formatted, kind, ok) })
	}()
}

func (a *App) responseView(req *request, variant *responseVariant, canShowLive bool) {
	if variant == nil {
		responseEmptyState()
		return
	}
	ui.Box().Style(responseContentStyle).Children(func() {
		a.responseBodyPanel(variant).Hidden(func() bool { return req.responseTab.Get() != 0 })
		a.responseHeadersPanel(variant).Hidden(func() bool { return req.responseTab.Get() != 1 })
	})
}

func responseStatusBar(req *request, v *responseVariant, canShowLive bool) {
	ui.Row().Style(responseStatusBarStyle).Children(func() {
		ui.Text(statusLabel(v.status)).Style(statusTextStyle).Style(s.TextColor(statusColor(v.status)))
		inlineDivider()
		ui.Text(formatDuration(v.duration)).Style(responseMetaStyle)
		inlineDivider()
		ui.Text(formatBytes(v.size)).Style(responseMetaStyle)
		ui.Show(func() bool { return strings.TrimSpace(v.contentType) != "" }, func() {
			inlineDivider()
			ui.Text(contentTypeLabel(v.contentType)).Style(responseMetaStyle)
		})
		if v.truncated {
			inlineDivider()
			tag(i18n.S("已截断"), s.Palette.Warning)
		}
		ui.Spacer()
		if v.live {
			tag(i18n.S("实时"), s.Palette.Accent)
			return
		}
		if canShowLive {
			ui.Button(i18n.L("实时响应")).Label(i18n.S("查看实时响应")).
				Tooltip(i18n.S("查看最新发送状态和响应")).
				OnClick(func() { req.showLive.Set(true) }).
				Style(responseLiveButtonStyle)
		}
		tag(i18n.S("示例"), s.Palette.TextMuted)
		if name := variantNameNote(v); name != "" {
			ui.Text(name).Style(responseMetaStyle)
		}
	})
}

func responseLoadingState() {
	ui.Column().Style(emptyBoxStyle).Children(func() {
		ui.Spinner().Label(i18n.S("正在发送请求"))
		ui.Text(i18n.L("正在发送请求")).Style(emptyTitleStyle)
		ui.Text(i18n.L("可在请求栏取消本次请求。")).Style(emptyTextStyle)
	})
}

func responseErrorState(message string) {
	ui.Column().Style(emptyBoxStyle).Children(func() {
		ui.Box().Style(emptyGlyphBoxStyle).Children(func() {
			ui.Text("!").Style(emptyGlyphStyle, s.TextColor(s.Palette.Danger))
		})
		ui.Text(i18n.L("请求未完成")).Style(emptyTitleStyle)
		ui.Text(message).Style(emptyTextStyle)
	})
}

func responseEmptyState() {
	emptyState("≡", i18n.L("还没有响应"), i18n.L("发送请求后可在此查看响应。"))
}

func (a *App) responseBodyPanel(v *responseVariant) ui.Element {
	if v.canPreviewImage {
		return a.responseImagePanel(v)
	}
	if v.binary {
		return responseBinaryPanel(v)
	}
	panel := ui.Column().Style(responseBodyFrameStyle)
	panel.Children(func() {
		if v.truncated {
			ui.Box().Style(responseBodyBannerStyle).Children(func() {
				ui.Text(i18n.L("响应内容超过上限，已截断显示。")).Style(responseBodyBannerTextStyle)
			})
		}
		ui.Watch(func() string {
			kind := ""
			if v.formatKind != nil {
				kind = v.formatKind.Get()
			}
			formatted := false
			if v.jsonFormatted != nil {
				formatted = v.jsonFormatted.Get()
			}
			return kind + "|" + fmt.Sprintf("%t", formatted)
		}, func(_, _ string) {
			kind := v.effectiveFormat()
			if kind == "text" {
				return
			}
			formatted := v.jsonFormatted != nil && v.jsonFormatted.Peek()
			if formatted && len(v.body) > asyncFormatThresholdBytes {
				startAsyncFormat(v, kind)
			}
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(func() string {
				kind := ""
				if v.formatKind != nil {
					kind = v.formatKind.Get()
				}
				busy := false
				if v.formatBusy != nil {
					busy = v.formatBusy.Get()
				}
				formatted := false
				if v.jsonFormatted != nil {
					formatted = v.jsonFormatted.Get()
				}
				return fmt.Sprintf("%s|%t|%t", kind, formatted, busy)
			}, func(_ string) {
				busy := v.formatBusy != nil && v.formatBusy.Peek()
				if busy {
					ui.Box().Style(responseBodyBannerStyle).Children(func() {
						ui.Text(i18n.L("响应较大，正在后台格式化，当前显示原文。")).Style(responseBodyBannerTextStyle)
					})
				}
				formatted := v.jsonFormatted != nil && v.jsonFormatted.Peek()
				editor.View(v.formattedEditor(formatted)).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
	return panel
}

func (a *App) responseImagePanel(v *responseVariant) ui.Element {
	panel := ui.Column().Style(responseBodyFrameStyle)
	panel.Children(func() {
		if v.truncated {
			ui.Box().Style(responseBodyBannerStyle).Children(func() {
				ui.Text(i18n.L("响应内容超过上限，已截断显示。")).Style(responseBodyBannerTextStyle)
			})
		}
		ui.DynamicOn(func() bool { return v.showHex != nil && v.showHex.Get() }, func(showHex bool) {
			if showHex {
				responseHexSection(v)
				return
			}
			src, err := v.imagePreview()
			if err != nil {
				if !v.imageWarned {
					v.imageWarned = true
					a.logger.Warn("image preview failed", "contentType", v.contentType, "err", err)
				}
				ui.Column().Style(responseBinaryStyle).Children(func() {
					ui.Text(i18n.L("图片预览不可用")).Style(responseBinaryTitleStyle)
					ui.Text(err.Error() + i18n.S("，已回退到 Hex 预览。")).Style(responseBodyBannerTextStyle)
					responseHexPreview(v)
				})
				return
			}
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Image(func() ui.ImageSource { return src }).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
	return panel
}

func responseHexSection(v *responseVariant) {
	ui.Column().Style(responseBinaryStyle).Children(func() {
		ui.Text(i18n.L("十六进制预览")).Style(responseBinaryTitleStyle)
		ui.Text(responseMetaText(v.contentType, formatBytes(v.size))).Style(responseBinaryMetaStyle)
		if v.body == "" {
			ui.Text(i18n.L("空响应")).Style(responseBinaryHintStyle)
			return
		}
		ui.Text(fmt.Sprintf(i18n.S("以下为前 %d 字节的十六进制预览。"), min(len(v.body), binaryPreviewBytes))).
			Style(responseBinaryHintStyle)
		responseHexPreview(v)
	})
}

func responseHexPreview(v *responseVariant) ui.Element {
	return ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Text(hexPreview(v.body)).Style(responseHexStyle)
	})
}

func responseBinaryPanel(v *responseVariant) ui.Element {
	panel := ui.Column().Style(responseBodyFrameStyle)
	panel.Children(func() {
		ui.Column().Style(responseBinaryStyle).Children(func() {
			ui.Text(i18n.L("二进制响应")).Style(responseBinaryTitleStyle)
			ui.Text(fmt.Sprintf("%s · %s", contentTypeLabel(v.contentType), formatBytes(v.size))).
				Style(responseBinaryMetaStyle)
			if v.truncated {
				ui.Text(i18n.L("响应内容超过上限，已截断显示。")).Style(responseBodyBannerTextStyle)
			}
			if v.body == "" {
				ui.Text(i18n.L("空响应")).Style(responseBinaryHintStyle)
				return
			}
			ui.Text(fmt.Sprintf(i18n.S("以下为前 %d 字节的十六进制预览。"), min(len(v.body), binaryPreviewBytes))).
				Style(responseBinaryHintStyle)
			responseHexPreview(v)
		})
	})
	return panel
}

func (a *App) responseHeadersPanel(v *responseVariant) ui.Element {
	panel := ui.Box().Style(responseHeadersStyle)
	panel.Children(func() {
		for _, line := range redirectInfoLines(v) {
			ui.Text(line).Style(responseMetaStyle).Style(s.Width(s.Fill)).Tooltip(line)
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			for _, header := range v.headers {
				ui.Row().Style(headerRowStyle).Children(func() {
					ui.Text(header.Key).Style(headerKeyStyle).Tooltip(header.Key)
					ui.Text(header.Value).Style(headerValueStyle).Tooltip(header.Value)
				})
			}
		})
	})
	return panel
}

func (a *App) variantMenuButton(req *request) {
	button := ui.Button("").Label(i18n.S("状态变体")).Tooltip(i18n.S("查看保存的响应变体")).
		Style(variantMenuButtonStyle)
	button.Children(func() {
		ui.Text("◷").Style(variantMenuGlyphStyle)
	})
	button.Menu(func(m *ui.Menu) {
		if hasLiveState(req) {
			m.Item(i18n.S("实时响应")).Checked(req.showLive.Peek()).OnClick(func() { req.showLive.Set(true) })
			m.Separator()
		}
		if len(req.variants.Get()) == 0 {
			m.Item(i18n.S("还没有保存的响应变体")).Disabled(true)
			return
		}
		for _, v := range req.variants.Peek() {
			variant := v
			m.Item(variantDisplayName(variant)).Checked(savedVariantShown(req, variant)).
				OnClick(func() {
					req.selected.Set(variant)
					req.showLive.Set(false)
				})
		}
	})
}

func bodyPreview(body string) string {
	preview := strings.Join(strings.Fields(body), " ")
	runes := []rune(preview)
	if len(runes) > 84 {
		preview = string(runes[:84]) + "…"
	}
	if preview == "" {
		return i18n.S("空响应体")
	}
	return preview
}
