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
	ctx.After(updateCheckDelay, func() {
		go func() {
			release, err := updatecheck.Fetch(context.Background(), nil)
			if err != nil || release == nil || !updatecheck.Newer(mygo.App.Version(), release.Version) {
				return
			}
			ctx.Post(func() {
				a.updateInfo.Set(release)
				a.updateOpen.Set(true)
				notifyUpdate(release.Version)
			})
		}()
	})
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
