package appui

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/updatecheck"
)

const updateCheckDelay = 3 * time.Second

// installUpdateCheck checks GitHub once shortly after the window opens. The
// network call runs off the UI thread; a failure is silent.
func (a *App) installUpdateCheck() {
	if strings.TrimSpace(mygo.App.Version()) == "" {
		return
	}
	ctx := ui.Current()
	ctx.After(updateCheckDelay, func() { a.checkForUpdate(ctx, false, true) })
}

// checkForUpdate fetches the latest release. A background check stays silent
// unless a newer version exists. A manual check keeps the about dialog open
// and reports checking, up-to-date, and failure states in it.
func (a *App) checkForUpdate(ctx *ui.Context, manual, notify bool) {
	if manual {
		a.updateChecking.Set(true)
		a.updateCheckStatus.Set("正在检查更新…")
	}
	go func() {
		release, err := a.fetchRelease(context.Background())
		ctx.Post(func() {
			if manual {
				a.updateChecking.Set(false)
			}
			if err != nil || release == nil {
				if manual {
					a.updateCheckStatus.Set("检查失败，请稍后重试")
				}
				return
			}
			if !updatecheck.Newer(mygo.App.Version(), release.Version) {
				if manual {
					a.updateCheckStatus.Set("当前已是最新版本 v" + strings.TrimPrefix(release.Version, "v"))
				}
				return
			}
			a.updateCheckStatus.Set("")
			if manual {
				a.aboutOpen.Set(false)
			}
			a.updateInfo.Set(release)
			a.updateOpen.Set(true)
			if notify {
				notifyUpdate(release.Version)
			}
		})
	}()
}

const updateNotificationID = "wirereq-update"

func notifyUpdate(version string) {
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:       updateNotificationID,
		Title:    "WireReq 有新版本",
		Subtitle: "v" + strings.TrimPrefix(version, "v"),
		Body:     "点击查看更新说明并下载。",
	})
	_ = n.Show()
}

var (
	aboutDialogStyle = s.Of(s.Width(400), s.Gap(10))
	aboutBrandStyle  = s.Of(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(accentStrong))
)

// aboutDialog shows the app version and a manual update check. The startup
// check is silent; a manual check reports its result here and leaves closing
// the dialog to the user.
func (a *App) aboutDialog() {
	ui.Dialog(a.aboutOpen, func(_ ui.Element) {
		ui.Column().Style(aboutDialogStyle).Children(func() {
			ui.Text("WireReq").Style(aboutBrandStyle)
			version := strings.TrimSpace(mygo.App.Version())
			if version == "" {
				version = "开发版本"
			}
			ui.Text("版本 v" + version).Style(paramsHintStyle)
			ui.Text("本地优先的 HTTP / WebSocket 桌面客户端。").Style(paramsHintStyle)
			ui.DynamicOn(a.updateCheckStatus.Get, func(status string) {
				if strings.TrimSpace(status) == "" {
					return
				}
				ui.Text(status).Style(paramsHintStyle)
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button("关闭").Label("关闭关于").
					OnClick(func() { a.aboutOpen.Set(false) }).
					Style(responseLiveButtonStyle)
				ui.Button("检查更新").Label("检查更新").
					Disabled(func() bool { return a.updateChecking.Get() }).
					OnClick(func() { a.checkForUpdate(ui.Current(), true, false) }).
					Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
			})
		})
	})
}

var (
	updateDialogStyle = s.Of(s.Width(460), s.Gap(10))
	updateNotesStyle  = s.Of(
		s.Width(s.Fill), s.Height(220), s.Padding(8, 10), s.Radius(6),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		s.FontSize(12),
	)
)

func (a *App) updateDialog() {
	ui.Dialog(a.updateOpen, func(_ ui.Element) {
		ui.Column().Style(updateDialogStyle).Children(func() {
			ui.Text("发现新版本").Style(envManagerTitleStyle)
			info := a.updateInfo.Peek()
			if info == nil {
				return
			}
			ui.Text("当前 " + mygo.App.Version() + " → 新版本 " + info.Version).
				Style(paramsHintStyle)
			notes := strings.TrimSpace(info.Notes)
			if notes == "" {
				notes = "（该版本未提供说明）"
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(220)).Children(func() {
				ui.Text(notes).Style(updateNotesStyle).Selectable()
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.Button("稍后").Label("稍后再说").
					OnClick(func() { a.updateOpen.Set(false) }).
					Style(responseLiveButtonStyle)
				ui.Button("去下载").Label("打开下载页面").
					OnClick(func() {
						ui.Current().OpenURL(info.URL)
						a.updateOpen.Set(false)
					}).
					Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
			})
		})
	})
}
