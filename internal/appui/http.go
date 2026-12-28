package appui

import (
	"fmt"
	"github.com/liwook/WireReq/locales"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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
			tabs.Label(locales.Msg0111())
			if variant != nil && len(variant.headers) > 0 {
				tabs.Choice(1).Children(func() {
					ui.Text(fmt.Sprintf("%d", len(variant.headers))).Style(countBadgeStyle)
				})
			}
			ui.Spacer()
			ui.Button(locales.Msg0112).Label(locales.Msg0112()).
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
							return locales.Msg0113()
						}
						return "Hex"
					}).Label(locales.Msg0114()).Tooltip(locales.Msg0115()).
						OnClick(func() { variant.showHex.Set(!variant.showHex.Get()) }).
						Style(responseLiveButtonStyle)
				})
				ui.Button(locales.Msg0116).Label(locales.Msg0117()).Tooltip(locales.Msg0117()).
					OnClick(func() { a.copyResponseBody(variant) }).
					Style(responseLiveButtonStyle)
				ui.Button(locales.Msg0001).Label(locales.Msg0118()).Tooltip(locales.Msg0118()).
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
			return locales.Msg0119()
		}
		return locales.Msg0120()
	}
	button := ui.Button(label).Label(locales.Msg0121()).Tooltip(locales.Msg0122()).
		Style(responseLiveButtonStyle)
	button.Menu(func(menu *ui.Menu) {
		kinds := []struct{ label, value string }{
			{locales.Msg0123(), "auto"},
			{"JSON", "json"},
			{"HTML", "html"},
			{locales.Msg0124(), "text"},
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
		menu.Item(locales.Msg0125()).Radio(!v.jsonFormatted.Peek()).
			OnClick(func() { v.jsonFormatted.Set(false) })
		menu.Item(locales.Msg0126()).Radio(v.jsonFormatted.Peek()).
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
			tag(locales.Msg0127(), s.Palette.Warning)
		}
		ui.Spacer()
		if v.live {
			tag(locales.Msg0128(), s.Palette.Accent)
			return
		}
		if canShowLive {
			ui.Button(locales.Msg0129).Label(locales.Msg0130()).
				Tooltip(locales.Msg0131()).
				OnClick(func() { req.showLive.Set(true) }).
				Style(responseLiveButtonStyle)
		}
		tag(locales.Msg0132(), s.Palette.TextMuted)
		if name := variantNameNote(v); name != "" {
			ui.Text(name).Style(responseMetaStyle)
		}
	})
}

func responseLoadingState() {
	ui.Column().Style(emptyBoxStyle).Children(func() {
		ui.Spinner().Label(locales.Msg0133())
		ui.Text(locales.Msg0133).Style(emptyTitleStyle)
		ui.Text(locales.Msg0134).Style(emptyTextStyle)
	})
}

func responseErrorState(message string) {
	ui.Column().Style(emptyBoxStyle).Children(func() {
		ui.Box().Style(emptyGlyphBoxStyle).Children(func() {
			ui.Text("!").Style(emptyGlyphStyle, s.TextColor(s.Palette.Danger))
		})
		ui.Text(locales.Msg0135).Style(emptyTitleStyle)
		ui.Text(message).Style(emptyTextStyle)
	})
}

func responseEmptyState() {
	emptyState("≡", locales.Msg0136, locales.Msg0137)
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
				ui.Text(locales.Msg0138).Style(responseBodyBannerTextStyle)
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
						ui.Text(locales.Msg0139).Style(responseBodyBannerTextStyle)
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
				ui.Text(locales.Msg0138).Style(responseBodyBannerTextStyle)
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
					ui.Text(locales.Msg0140).Style(responseBinaryTitleStyle)
					ui.Text(err.Error() + locales.Msg0141()).Style(responseBodyBannerTextStyle)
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
		ui.Text(locales.Msg0142).Style(responseBinaryTitleStyle)
		ui.Text(responseMetaText(v.contentType, formatBytes(v.size))).Style(responseBinaryMetaStyle)
		if v.body == "" {
			ui.Text(locales.Msg0143).Style(responseBinaryHintStyle)
			return
		}
		ui.Text(locales.Msg0144(min(len(v.body), binaryPreviewBytes))).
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
			ui.Text(locales.Msg0145).Style(responseBinaryTitleStyle)
			ui.Text(fmt.Sprintf("%s · %s", contentTypeLabel(v.contentType), formatBytes(v.size))).
				Style(responseBinaryMetaStyle)
			if v.truncated {
				ui.Text(locales.Msg0138).Style(responseBodyBannerTextStyle)
			}
			if v.body == "" {
				ui.Text(locales.Msg0143).Style(responseBinaryHintStyle)
				return
			}
			ui.Text(locales.Msg0144(min(len(v.body), binaryPreviewBytes))).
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
	button := ui.Button("").Label(locales.Msg0146()).Tooltip(locales.Msg0147()).
		Style(variantMenuButtonStyle)
	button.Children(func() {
		ui.Text("◷").Style(variantMenuGlyphStyle)
	})
	button.Menu(func(m *ui.Menu) {
		if hasLiveState(req) {
			m.Item(locales.Msg0129()).Checked(req.showLive.Peek()).OnClick(func() { req.showLive.Set(true) })
			m.Separator()
		}
		if len(req.variants.Get()) == 0 {
			m.Item(locales.Msg0148()).Disabled(true)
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
		return locales.Msg0149()
	}
	return preview
}
