package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
)

type shortcutRow struct {
	keys   string
	action string
}

var shortcutGroups = []struct {
	title string
	rows  []shortcutRow
}{
	{
		title: i18n.S("请求"),
		rows: []shortcutRow{
			{"Ctrl/Cmd + N", i18n.S("新建请求")},
			{"Ctrl/Cmd + Enter", i18n.S("发送当前请求；WS 已连接时发送消息")},
			{i18n.S("Ctrl/Cmd + .  或  Esc"), i18n.S("取消正在发送的请求或正在连接的 WS")},
		},
	},
	{
		title: i18n.S("视图"),
		rows: []shortcutRow{
			{"Ctrl/Cmd + 1", i18n.S("切换到集合")},
			{"Ctrl/Cmd + 2", i18n.S("切换到历史")},
			{"Ctrl/Cmd + 3", i18n.S("打开环境管理")},
			{"Ctrl/Cmd + I", i18n.S("导入集合")},
		},
	},
}

var (
	shortcutsDialogStyle = s.Of(s.Width(460), s.Height(360), s.Gap(10))
	shortcutGroupStyle   = s.Of(s.Width(s.Fill), s.Gap(4))
	shortcutRowStyle     = s.Of(
		s.Width(s.Fill), s.Padding(4, 8), s.Align(s.Center), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	shortcutKeyStyle = s.Of(s.Width(150), s.FontSize(12), s.Font("monospace"), s.NoShrink(true))
)

func (a *App) shortcutsDialog() {
	ui.Dialog(a.shortcutsOpen, func(_ ui.Element) {
		ui.Column().Style(shortcutsDialogStyle).Children(func() {
			ui.Text(i18n.L("快捷键")).Style(envManagerTitleStyle)
			ui.Text(i18n.L("Windows / Linux 使用 Ctrl，macOS 使用 Cmd。")).Style(paramsHintStyle)
			for _, group := range shortcutGroups {
				ui.Column().Style(shortcutGroupStyle).Children(func() {
					ui.Text(group.title).Style(fieldLabelStyle)
					for _, row := range group.rows {
						r := row
						ui.Row().Style(shortcutRowStyle).Children(func() {
							ui.Text(r.keys).Style(shortcutKeyStyle)
							ui.Text(r.action).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12))
						})
					}
				})
			}
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(i18n.L("关闭")).Label(i18n.S("关闭快捷键说明")).
					OnClick(func() { a.shortcutsOpen.Set(false) }).
					Style(responseLiveButtonStyle)
			})
		})
	})
}
