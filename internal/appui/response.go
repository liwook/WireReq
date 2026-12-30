package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liwook/WireReq/locales"
)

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
					a.responseView(req, state.live)
				case responseSavedView:
					if state.saved == nil {
						responseEmptyState()
						return
					}
					a.responseView(req, state.saved)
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

func (a *App) responseView(req *request, variant *responseVariant) {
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
	label := statusLabel(v.status)
	color := statusColor(v.status)
	if v.statusText != "" {
		label = v.statusText
		if v.status == 0 {
			color = s.Palette.Success
		}
	}
	ui.Row().Style(responseStatusBarStyle).Children(func() {
		ui.Text(label).Style(statusTextStyle).Style(s.TextColor(color))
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
