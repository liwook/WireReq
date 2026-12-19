package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
)

var (
	preferencesDialogStyle = s.Of(s.Width(520), s.Gap(12), s.Padding(4))
	preferencesGroupStyle  = s.Of(
		s.Width(s.Fill), s.Padding(12), s.Radius(8), s.Gap(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	preferencesGroupTitleStyle = s.Of(s.FontSize(14), s.FontWeight(s.Semibold))
	preferencesHintStyle       = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	preferencesRadioStyle      = s.Of(s.Height(30), s.Padding(0, 4))
)

func (a *App) preferencesDialog() {
	ui.Dialog(a.preferencesOpen, func(_ ui.Element) {
		ui.Column().Style(preferencesDialogStyle).Children(func() {
			ui.Text(a.tr("偏好设置")).Style(envManagerTitleStyle)
			ui.Text(a.tr("这些设置会立即生效并自动保存。")).Style(preferencesHintStyle)

			ui.Box().Style(preferencesGroupStyle).Children(func() {
				ui.Text(a.tr("语言")).Style(preferencesGroupTitleStyle)
				ui.RadioGroup(func() {
					ui.Radio(a.language, i18n.Chinese, a.trs("简体中文")).Style(preferencesRadioStyle)
					ui.Radio(a.language, i18n.English, "English").Style(preferencesRadioStyle)
				}).Label(a.trs("界面语言"))
			})

			ui.Box().Style(preferencesGroupStyle).Children(func() {
				ui.Text(a.tr("主题")).Style(preferencesGroupTitleStyle)
				ui.RadioGroup(func() {
					ui.Radio(a.theme, themeLight, a.trs("浅色")).Style(preferencesRadioStyle)
					ui.Radio(a.theme, themeDark, a.trs("深色")).Style(preferencesRadioStyle)
					ui.Radio(a.theme, themeSystem, a.trs("跟随系统")).Style(preferencesRadioStyle)
				}).Label(a.trs("外观主题"))
				ui.Text(a.tr("跟随系统会自动响应系统外观变化。")).Style(preferencesHintStyle)
			})

			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button(a.tr("完成")).Label(a.trs("关闭偏好设置")).
					OnClick(func() { a.preferencesOpen.Set(false) }).
					Style(responseLiveButtonStyle)
			})
		})
	})
}
