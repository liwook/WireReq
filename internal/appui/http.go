package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/locales"
)

var httpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

var bodyModeOptions = []string{bodyJSON, bodyGraphQL, bodyText, bodyForm, bodyMultipart, bodyBinary, bodyNone}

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
	preview := ui.NewMemoFunc(func() []urlPreviewSegment {
		return a.urlPreviewSegments(req.url.Get())
	}, equalURLPreviewSegments)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(requestBarStyle).Children(func() {
			methodSelect := ui.Select(req.method, httpMethods).Label(locales.Msg0069()).Style(requestMethodStyle)
			methodSelect.Style(s.Dynamic(func() s.Attr {
				c := methodColor(req.method.Get())
				return s.Of(s.Background(c.Alpha(0.10)), s.BorderColor(c), s.TextColor(c))
			}))
			ui.TextInput(req.url).Placeholder(locales.Msg0070()).
				TextRanges(func() []ui.TextRange { return a.urlVariableRanges(req.url.Get()) }).
				Label(locales.Msg0071()).Style(requestURLStyle)
			ui.Show(func() bool { return !req.sending.Get() },
				func() {
					ui.PrimaryButton(locales.Msg0072).Label(locales.Msg0072()).Tooltip(shortcutTooltip(locales.Msg0073(), ui.Cmd, ui.KeyEnter)).
						OnClick(func() { a.sendRequest(req) }).Style(requestSendStyle)
				},
				func() {
					ui.Button(locales.Msg0018).Label(locales.Msg0018()).
						Tooltip(shortcutTooltip(locales.Msg0074(), ui.Cmd, ui.KeyPeriod) + " 或 " + ui.ShortcutText(0, ui.KeyEscape)).
						OnClick(func() { a.cancelRequest(req) }).Style(requestSendStyle)
				})
		})

		ui.Show(func() bool { return strings.Contains(req.url.Get(), "{{") }, func() {
			ui.Row().Style(requestURLPreviewStyle).Children(func() {
				ui.Show(func() bool { return !urlPreviewHasUndefined(preview.Get()) }, func() {
					ui.Box().Style(s.Padding(0, 6, 0, 0)).Children(func() {
						ui.Text("→").Style(requestURLPreviewArrowStyle)
					})
				})
				ui.DynamicOn(func() string { return urlPreviewKey(preview.Get()) }, func(_ string) {
					for _, seg := range preview.Peek() {
						st := requestURLPreviewTextStyle
						switch {
						case seg.Undefined:
							st = requestURLPreviewUndefinedStyle
						case seg.Secret:
							st = requestURLPreviewSecretStyle
						}
						ui.Text(seg.Text).Style(st).Selectable()
					}
				})
				ui.Spacer()
				ui.Show(func() bool { return !urlPreviewHasUndefined(preview.Get()) }, func() {
					ui.Button("").Label(locales.Msg0511()).Tooltip(locales.Msg0511()).
						OnClick(func() { a.copyResolvedURL(req.url.Peek()) }).
						Style(requestURLPreviewCopyStyle).Children(func() {
						ui.Icon(copyIcon).Style(s.Width(13), s.Height(13))
					})
				})
			})
		})

		ui.Row().Style(optionTabsRowStyle).Children(func() {
			tabs := ui.Tabs(req.section, "Params", "Headers", "Body", "Auth")
			tabs.Label(locales.Msg0076())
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
			control := ui.Segmented(req.paramsTab, locales.Msg0077(), locales.Msg0078())
			control.Label(locales.Msg0079())
			control.Choice(0).Label(locales.Msg0077())
			control.Choice(1).Label(locales.Msg0078())
			control.Style(paramsTypeStyle)
			ui.Spacer()
			ui.Text(locales.Msg0080).Style(paramsHintStyle).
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
			ui.Text(locales.Msg0081).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.bodyMode, bodyModeOptions, localizedBodyMode).
				OnChange(func() { a.bodyModeChanged(req) }).
				Label(locales.Msg0081()).Style(bodyTypeSelectStyle)
		})
		ui.DynamicOn(func() string { return req.bodyMode.Get() }, func(mode string) {
			switch mode {
			case bodyJSON, bodyText:
				ui.Box().Style(editorFrameStyle).Children(func() {
					editor.View(req.body).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			case bodyGraphQL:
				a.graphQLBodyPanel(req)
			case bodyForm:
				a.formBodyPanel(req)
			case bodyMultipart:
				a.multipartBodyPanel(req)
			case bodyBinary:
				a.binaryBodyPanel(req)
			default:
				emptyState("∅", locales.Msg0082, locales.Msg0083)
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
	if req.bodyMode.Peek() == bodyGraphQL {
		req.method.Set("POST")
	}
	req.body.Buffer.SetLanguage(nil)
}

func (a *App) graphQLBodyPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(bodyToolbarStyle).Children(func() {
			ui.Text(locales.Msg0513).Style(bodyModeLabelStyle)
			ui.Spacer()
			ui.TextInput(req.gqlOperation).Placeholder(locales.Msg0515()).Label(locales.Msg0515()).
				Style(s.Width(260))
		})
		ui.SplitVerticalPercent(req.gqlSplit,
			func() {
				ui.Box().Style(gqlEditorFrameStyle).Children(func() {
					editor.View(req.gqlQuery).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			},
			func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(6)).Children(func() {
					ui.Text(locales.Msg0514).Style(bodyModeLabelStyle)
					ui.Box().Style(gqlEditorFrameStyle).Children(func() {
						editor.View(req.gqlVariables).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				})
			},
		).Limits(ui.SplitLimits{FirstMin: 48, SecondMin: 48}).
			Reset(65).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	})
	return panel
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
			ui.Button(locales.Msg0084).Label(locales.Msg0085()).Tooltip(locales.Msg0085()).
				OnClick(func() { req.multipart.add(multipartText) }).Style(kvAddButtonStyle)
			ui.Button(locales.Msg0086).Label(locales.Msg0087()).Tooltip(locales.Msg0087()).
				OnClick(func() { req.multipart.add(multipartFile) }).Style(kvAddButtonStyle)
		})
		ui.Show(func() bool { return len(req.multipart.parts.Get()) == 0 },
			func() {
				emptyState("◫", locales.Msg0088, locales.Msg0089)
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
			ui.Checkbox(part.enabled, "").Label(locales.Msg0090()).
				Style(s.Gap(0), s.Width(18), s.Height(18), s.NoShrink(true))
			ui.TextInput(part.name).Placeholder(locales.Msg0091()).Label(locales.Msg0091()).
				Style(s.Grow(1), s.MinWidth(0))
			kind := ui.SelectNamed(part.kind, []string{multipartText, multipartFile}, multipartKindName)
			kind.Label(locales.Msg0092()).Style(multipartKindStyle)
			ui.Button("×").Label(locales.Msg0093()).Tooltip(locales.Msg0093()).
				OnClick(func() { list.remove(part.id) }).Style(kvDeleteButtonStyle)
		})
		ui.Row().Style(multipartRowStyle).Children(func() {
			ui.Show(func() bool { return part.kind.Get() == multipartFile },
				func() {
					ui.TextInput(part.filePath).Placeholder(locales.Msg0094()).Label(locales.Msg0094()).
						Style(s.Grow(1), s.MinWidth(0))
				},
				func() {
					ui.TextInput(part.value).Placeholder(locales.Msg0095()).Label(locales.Msg0095()).
						Style(s.Grow(1), s.MinWidth(0))
				})
			ui.TextInput(part.contentType).Placeholder("Content-Type").Label(locales.Msg0096()).
				Style(multipartContentTypeStyle)
		})
	})
}

func (a *App) binaryBodyPanel(req *request) {
	ui.Column().Style(panelFillStyle).Children(func() {
		ui.Text(locales.Msg0097).Style(paramsHintStyle)
		ui.TextInput(req.binaryPath).Placeholder(locales.Msg0098()).Label(locales.Msg0094()).
			Style(s.Width(s.Fill))
	})
}

func (a *App) httpAuthPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(authRowStyle).Children(func() {
			ui.Text(locales.Msg0099).Style(bodyModeLabelStyle)
			ui.SelectNamed(req.authType, []string{authNone, authBearer, authBasic, authAPIKey}, localizedAuthType).
				OnChange(func() { a.authTypeChanged(req) }).
				Label(locales.Msg0099()).Style(authTypeStyle)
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
				ui.Text(locales.Msg0100).Style(bodyModeLabelStyle)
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
		input.Placeholder(locales.Msg0101()).
			Password(true).
			Label("Token").
			Style(tokenInputStyle)
	})
}

func (a *App) basicAuthFields(req *request) {
	ui.Column().Style(fieldStackStyle).Children(func() {
		ui.Text(locales.Msg0102).Style(fieldLabelStyle)
		ui.TextInput(req.authUsername).Placeholder(locales.Msg0103()).
			Label(locales.Msg0102()).Style(s.Width(400), s.MaxWidth(s.Fill))
		ui.Text(locales.Msg0104).Style(fieldLabelStyle)
		password := ui.TextInput(req.authPassword)
		password.OnChange(func() { a.authSecretChanged(req) })
		password.OnFocusLeave(func() { a.flushAuthSecrets(req) })
		password.Placeholder(locales.Msg0105()).
			Password(true).
			Label(locales.Msg0104()).
			Style(s.Width(400), s.MaxWidth(s.Fill))
	})
}

func (a *App) apiKeyAuthFields(req *request) {
	ui.Column().Style(fieldStackStyle).Children(func() {
		ui.Text(locales.Msg0106).Style(fieldLabelStyle)
		ui.TextInput(req.authAPIKeyName).Placeholder(locales.Msg0107()).
			Label(locales.Msg0106()).Style(s.Width(400), s.MaxWidth(s.Fill))
		ui.Text(locales.Msg0108).Style(fieldLabelStyle)
		value := ui.TextInput(req.authAPIKeyValue)
		value.OnChange(func() { a.authSecretChanged(req) })
		value.OnFocusLeave(func() { a.flushAuthSecrets(req) })
		value.Placeholder(locales.Msg0109()).
			Password(true).
			Label(locales.Msg0108()).
			Style(s.Width(400), s.MaxWidth(s.Fill))
		ui.Text(locales.Msg0110).Style(fieldLabelStyle)
		ui.SelectNamed(req.authAPIKeyIn, []string{apiKeyHeader, apiKeyQuery}, apiKeyLocationName).
			Label(locales.Msg0110()).Style(s.Width(180), s.MinWidth(0))
	})
}
