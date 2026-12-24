package appui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/locales"
)

const (
	updateCheckDelay     = 3 * time.Second
	updateReleaseBaseURL = "https://github.com/liwook/WireReq/releases/tag/v"
)

// installUpdateCheck checks for updates once shortly after the window opens.
// The network call runs off the UI thread; a failure is silent.
func (a *App) installUpdateCheck() {
	if strings.TrimSpace(mygo.App.Version()) == "" {
		return
	}
	ctx := ui.Current()
	ctx.After(updateCheckDelay, func() { a.checkForUpdate(ctx, false, true) })
}

// checkForUpdate asks MyGo's updater for a newer release. A background check
// stays silent unless a newer version exists. A manual check reports its result
// in a small modal: up to date, failure, or the update dialog when a new version
// exists.
func (a *App) checkForUpdate(ctx *ui.Context, manual, notify bool) {
	var token uint64
	if manual {
		a.updateStatusToken++
		token = a.updateStatusToken
		a.updateChecking.Set(true)
		a.updateNoticeOpen.Set(false)
	} else {
		token = a.updateStatusToken
	}
	go func() {
		update, err := a.checkUpdate(context.Background())
		ctx.Post(func() {
			if manual && a.updateStatusToken != token {
				return
			}
			if !manual && a.updateChecking.Peek() {
				return
			}
			if manual {
				a.updateChecking.Set(false)
			}
			if err != nil {
				if !manual {
					return
				}
				if errors.Is(err, mygo.ErrUpdatesDisabled) {
					a.updateNoticeKey.Set("当前版本不支持自动更新")
				} else {
					a.updateNoticeKey.Set("检查更新失败，请稍后重试")
				}
				a.updateNoticeOpen.Set(true)
				return
			}
			if update == nil {
				if !manual {
					return
				}
				a.updateNoticeKey.Set("WireReq 已是最新版本")
				a.updateNoticeOpen.Set(true)
				return
			}
			if manual {
				a.updateStatusToken++
				a.updateNoticeOpen.Set(false)
			}
			a.downloadState.Set(downloadIdle)
			a.downloadError.Set("")
			a.downloadProgress.Set(0)
			a.downloadDetail.Set("")
			a.updateInfo.Set(update)
			a.updateOpen.Set(true)
			if notify {
				notifyUpdate(update.Version)
			}
		})
	}()
}

const updateNotificationID = "wirereq-update"

func notifyUpdate(version string) {
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:       updateNotificationID,
		Title:    locales.Msg0291(),
		Subtitle: "v" + strings.TrimPrefix(version, "v"),
		Body:     locales.Msg0292(),
	})
	_ = n.Show()
}

func updateReleaseURL(version string) string {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" {
		return "https://github.com/liwook/WireReq/releases"
	}
	return updateReleaseBaseURL + version
}

var updateNoticeStyle = s.Of(s.Width(280), s.Align(s.Center), s.Gap(10))

func (a *App) versionLine() string {
	version := strings.TrimSpace(mygo.App.Version())
	if version == "" {
		return locales.Msg0293()
	}
	return locales.Msg0294() + version
}

func (a *App) updateNoticeDialog() {
	ui.Dialog(a.updateNoticeOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(320), s.MaxWidth(320), s.MinHeight(280),
			s.Padding(26, 22), s.Align(s.Center), s.Justify(s.Center), s.Gap(12),
		)
		ui.Column().Style(updateNoticeStyle).Children(func() {
			if a.titleIcon != nil {
				ui.Image(a.titleIcon).Style(s.Width(46), s.Height(46), s.Radius(10))
			} else {
				ui.Box().Style(
					s.Width(46), s.Height(46), s.Radius(23),
					s.Background(accentTint), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Text("W").Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(accentStrong))
				})
			}
			ui.Text("WireReq").Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.Text(func() string { return a.versionLine() }).Style(paramsHintStyle)
			ui.DynamicOn(a.updateNoticeKey.Get, func(key string) {
				ui.Text(locales.BySource(key)).Style(paramsHintStyle)
			})
			ui.Button(locales.Msg0296).Label(locales.Msg0296).
				OnClick(func() { a.updateNoticeOpen.Set(false) }).
				Style(s.Width(160), s.Height(34))
		})
	})
}

var (
	updateDialogStyle = s.Of(s.Width(520), s.Gap(10))
	updateNotesStyle  = s.Of(
		s.Width(s.Fill), s.Padding(8, 10), s.Radius(6),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		fontSize(12),
	)
)

const (
	downloadIdle        = "idle"
	downloadDownloading = "downloading"
	downloadDone        = "done"
	downloadErrorState  = "error"
	downloadCancelled   = "cancelled"
)

func formatDownloadProgress(done, total int64) string {
	if total <= 0 {
		if done < 0 {
			return locales.Msg0299()
		}
		return formatBytes(int(done))
	}
	percent := float64(done) / float64(total) * 100
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	return fmt.Sprintf("%s / %s（%.0f%%）", formatBytes(int(done)), formatBytes(int(total)), percent)
}

func (a *App) startDownload(ctx *ui.Context, update *mygo.Update) {
	if update == nil {
		return
	}
	a.downloadError.Set("")
	a.downloadProgress.Set(0)
	a.downloadDetail.Set(locales.Msg0310())
	a.downloadState.Set(downloadDownloading)

	a.downloadToken++
	token := a.downloadToken
	installCtx, cancel := context.WithCancel(context.Background())
	a.downloadCancel = cancel
	go func() {
		err := a.installUpdate(installCtx, update, func(done, total int64) {
			progress := float32(0)
			if total > 0 && done > 0 {
				progress = float32(done) / float32(total)
				if progress > 1 {
					progress = 1
				}
			}
			detail := formatDownloadProgress(done, total)
			ctx.Post(func() {
				if a.downloadToken != token {
					return
				}
				if total > 0 {
					a.downloadProgress.Set(progress)
				}
				a.downloadDetail.Set(detail)
			})
		})
		ctx.Post(func() {
			if a.downloadToken != token {
				return
			}
			a.downloadCancel = nil
			switch {
			case err == nil:
				a.downloadProgress.Set(1)
				a.downloadDetail.Set(locales.Msg0311())
				a.downloadState.Set(downloadDone)
				a.savePreferencesNow()
				a.restartAfterUpdate()
			case errors.Is(err, context.Canceled):
				a.downloadError.Set(locales.Msg0304())
				a.downloadState.Set(downloadCancelled)
			default:
				a.downloadError.Set(locales.Msg0302() + err.Error())
				a.downloadState.Set(downloadErrorState)
			}
		})
	}()
}

func (a *App) cancelDownload() {
	if a.downloadCancel != nil {
		a.downloadCancel()
	}
}

func (a *App) restartAfterUpdate() {
	a.lastRelaunchArgs = []string{"--updated"}
	if a.relaunch != nil {
		a.relaunch(a.lastRelaunchArgs...)
		return
	}
	mygo.App.Relaunch(a.lastRelaunchArgs...)
}

func (a *App) updateDialog() {
	ui.Dialog(a.updateOpen, func(_ ui.Element) {
		ui.Column().Style(updateDialogStyle).Children(func() {
			ui.Text(locales.Msg0305).Style(envManagerTitleStyle)
			info := a.updateInfo.Peek()
			if info == nil {
				return
			}
			ui.Text(locales.Msg0432() + mygo.App.Version() + locales.Msg0433() + info.Version).
				Style(paramsHintStyle)
			notes := strings.TrimSpace(info.Notes)
			if notes == "" {
				notes = locales.Msg0308()
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(220), s.Overflow(s.Scroll)).Children(func() {
				ui.Text(notes).Style(updateNotesStyle)
			})
			ui.DynamicOn(a.downloadState.Get, func(state string) {
				switch state {
				case downloadDownloading:
					ui.DynamicOn(a.downloadDetail.Get, func(detail string) {
						ui.Text(detail).Style(paramsHintStyle)
					})
					ui.DynamicOn(a.downloadProgress.Get, func(progress float32) {
						ui.ProgressBar(progress).Style(s.Width(s.Fill))
					})
				case downloadDone:
					ui.DynamicOn(a.downloadDetail.Get, func(detail string) {
						if strings.TrimSpace(detail) != "" {
							ui.Text(detail).Style(paramsHintStyle)
						}
					})
				case downloadErrorState, downloadCancelled:
					ui.Text(a.downloadError.Peek()).Style(paramsHintStyle)
				}
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.DynamicOn(a.downloadState.Get, func(state string) {
					switch state {
					case downloadDownloading:
						ui.Button(locales.Msg0018).Label(locales.Msg0313()).
							OnClick(a.cancelDownload).
							Style(responseLiveButtonStyle)
					case downloadDone:
						ui.Button(locales.Msg0021).Label(locales.Msg0316()).
							OnClick(func() { a.updateOpen.Set(false) }).
							Style(responseLiveButtonStyle)
					default:
						ui.Button(locales.Msg0317).Label(locales.Msg0318()).
							OnClick(func() { a.updateOpen.Set(false) }).
							Style(responseLiveButtonStyle)
						if state == downloadErrorState {
							ui.Button(locales.Msg0303).Label(locales.Msg0303()).
								OnClick(func() { a.startDownload(ui.Current(), info) }).
								Style(responseLiveButtonStyle)
							ui.Button(locales.Msg0320).Label(locales.Msg0320()).
								OnClick(func() { ui.Current().OpenURL(updateReleaseURL(info.Version)) }).
								Style(responseLiveButtonStyle)
						}
						ui.Button(locales.Msg0297).Label(locales.Msg0298()).
							OnClick(func() { a.startDownload(ui.Current(), info) }).
							Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
					}
				})
			})
		})
	})
}
