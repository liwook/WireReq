package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var httpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

func (a *App) httpWorkspace(req *request) {
	ui.Split(a.variantWidth,
		func() { a.httpMain(req) },
		func() { a.httpVariants(req) },
	).Second().
		Limits(ui.SplitLimits{FirstMin: 480, SecondMin: 290, SecondMax: 460}).
		Reset(variantWidthDefault).
		Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) httpMain(req *request) {
	ui.SplitVertical(a.requestHeight,
		func() { a.httpRequest(req) },
		func() { a.httpResponse(req) },
	).Limits(ui.SplitLimits{FirstMin: 260, FirstMax: 520, SecondMin: 220}).
		Reset(requestHeightDefault).
		Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) httpRequest(req *request) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(requestBarStyle).Children(func() {
			ui.Select(req.method, httpMethods).Label("请求方法").Style(requestMethodStyle)
			ui.TextInput(req.url).Placeholder("输入请求 URL").Label("请求 URL").Style(requestURLStyle)
			ui.PrimaryButton("发送").Label("发送").Disabled(true).
				Tooltip("HTTP 发送将在 M2 接入").Style(requestSendStyle)
		})

		ui.Row().Style(optionTabsRowStyle).Children(func() {
			ui.Tabs(req.section, "Params", "Headers", "Body", "Auth").Label("请求配置")
		})

		ui.Box().Style(requestContentStyle).Children(func() {
			kvPanel(req.params).Hidden(func() bool { return req.section.Get() != 0 })
			kvPanel(req.headers).Hidden(func() bool { return req.section.Get() != 1 })
			a.httpBodyPanel(req).Hidden(func() bool { return req.section.Get() != 2 })
			a.httpAuthPanel(req).Hidden(func() bool { return req.section.Get() != 3 })
		})
	})
}

func (a *App) httpBodyPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(bodyToolbarStyle).Children(func() {
			ui.Text("Body 类型").Style(bodyModeLabelStyle)
			ui.Select(req.bodyMode, []string{bodyJSON, bodyText, bodyNone}).
				Label("Body 类型").Style(bodyTypeSelectStyle)
		})
		ui.Show(func() bool { return req.bodyMode.Get() != bodyNone },
			func() {
				ui.Box().Style(editorFrameStyle).Children(func() {
					editor.View(req.body).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			},
			func() {
				emptyState("∅", "没有请求体", "Body 类型选择“无”时不会发送请求体。")
			})
	})
	return panel
}

func (a *App) httpAuthPanel(req *request) ui.Element {
	panel := ui.Column().Style(panelFillStyle)
	panel.Children(func() {
		ui.Row().Style(authRowStyle).Children(func() {
			ui.Text("鉴权类型").Style(bodyModeLabelStyle)
			ui.Select(req.authType, []string{authNone, authBearer}).
				Label("鉴权类型").Style(authTypeStyle)
		})
		ui.Show(func() bool { return req.authType.Get() == authBearer },
			func() {
				ui.Column().Style(fieldStackStyle).Children(func() {
					ui.Text("Token").Style(fieldLabelStyle)
					ui.TextInput(req.authValue).
						Placeholder("输入 Token 或 {{token}}").
						Password(true).
						Label("Token").
						Style(tokenInputStyle)
				})
			},
			func() {
				ui.Text("当前请求不使用鉴权。").Style(bodyModeLabelStyle)
			})
	})
	return panel
}

func (a *App) httpResponse(req *request) {
	ui.DynamicOn(func() *responseVariant { return req.selected.Get() }, func(variant *responseVariant) {
		if variant == nil {
			emptyState("≡", "还没有响应示例", "发送请求后可在此查看响应，并在右侧保存为变体。")
			return
		}
		ui.Column().Style(responseStyle).Children(func() {
			responseStatusBar(variant)
			ui.Row().Style(responseTabsRowStyle).Children(func() {
				ui.Tabs(req.responseTab, "Body", "Headers").Label("响应内容")
			})
			ui.Box().Style(responseContentStyle).Children(func() {
				a.responseBodyPanel(variant).Hidden(func() bool { return req.responseTab.Get() != 0 })
				a.responseHeadersPanel(variant).Hidden(func() bool { return req.responseTab.Get() != 1 })
			})
		})
	})
}

func responseStatusBar(v *responseVariant) {
	ui.Row().Style(responseStatusBarStyle).Children(func() {
		ui.Text(statusLabel(v.status)).Style(statusTextStyle).Style(s.TextColor(statusColor(v.status)))
		inlineDivider()
		ui.Text(formatDuration(v.duration)).Style(responseMetaStyle)
		inlineDivider()
		ui.Text(formatBytes(v.size)).Style(responseMetaStyle)
		inlineDivider()
		ui.Text(contentTypeLabel(v.contentType)).Style(responseMetaStyle)
		ui.Spacer()
		tag("示例", s.Palette.TextMuted)
		if v.name != "" {
			ui.Text(v.name).Style(responseMetaStyle)
		}
	})
}

func (a *App) responseBodyPanel(v *responseVariant) ui.Element {
	panel := ui.Box().Style(responseBodyFrameStyle)
	panel.Children(func() {
		editor.View(v.ed).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
	return panel
}

func (a *App) responseHeadersPanel(v *responseVariant) ui.Element {
	panel := ui.Box().Style(responseHeadersStyle)
	panel.Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			for _, header := range v.headers {
				ui.Row().Style(headerRowStyle).Children(func() {
					ui.Text(header.key).Style(headerKeyStyle)
					ui.Text(header.value).Style(headerValueStyle)
				})
			}
		})
	})
	return panel
}

func (a *App) httpVariants(req *request) {
	ui.Column().Style(variantsPanelStyle).Children(func() {
		ui.Row().Style(variantsHeaderStyle).Children(func() {
			ui.Text("状态变体").Style(variantsTitleStyle)
			ui.Spacer()
			tag(fmt.Sprintf("%d", len(req.variants)), s.Palette.TextMuted)
		})
		ui.Text("保存的响应示例").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			if len(req.variants) == 0 {
				emptyState("◫", "还没有响应变体", "发送请求后，可将响应保存为变体。")
				return
			}
			a.variantList(req)
		})

		ui.Button("保存当前响应").Label("保存当前响应").Disabled(true).
			Tooltip("HTTP 响应接入后可保存为变体").
			Style(s.Width(s.Fill), s.NoShrink(false))
	})
}

func (a *App) variantList(req *request) {
	ui.ScrollView().Style(variantsListStyle).Children(func() {
		ui.For(req.variants, func(v *responseVariant) string { return v.id }, func(v *responseVariant) {
			card := ui.ButtonBase().
				Label(statusLabel(v.status) + " " + v.name).
				OnClick(func() { req.selected.Set(v) }).
				Style(variantCardStyle)
			card.Style(s.Dynamic(func() s.Attr {
				if req.selected.Get() == v {
					return variantCardSelectedStyle
				}
				return s.Attr{}
			}))
			card.Children(func() {
				ui.Row().Style(variantCardRowStyle).Children(func() {
					statusBadge(v.status)
					ui.Text(v.name).Style(variantNameStyle, s.Grow(1), s.MinWidth(0))
				})
				ui.Text(fmt.Sprintf("%s · %s · %s",
					formatDuration(v.duration), formatBytes(v.size), contentTypeLabel(v.contentType))).
					Style(variantMetaStyle)
				ui.Text(bodyPreview(v.body)).Style(variantMetaStyle, s.SingleLine(true))
			})
		})
	})
}

func bodyPreview(body string) string {
	preview := strings.Join(strings.Fields(body), " ")
	runes := []rune(preview)
	if len(runes) > 84 {
		preview = string(runes[:84]) + "…"
	}
	if preview == "" {
		return "空响应体"
	}
	return preview
}
