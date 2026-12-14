package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var httpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

func (a *App) httpWorkspace(req *request) {
	a.httpRequest(req)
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
