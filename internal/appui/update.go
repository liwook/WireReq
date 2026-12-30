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
	"github.com/egoist/mygo/ui/markdown"
	"github.com/liwook/WireReq/locales"
)

// updateState holds the update check, download and dialog state.
type updateState struct {
	check    func(context.Context) (*mygo.Update, error)
	install  func(context.Context, *mygo.Update, func(downloaded, total int64)) error
	relaunch func(args ...string)

	checking         *ui.Signal[bool]
	noticeOpen       *ui.Signal[bool]
	noticeKey        *ui.Signal[string]
	statusToken      uint64
	info             *ui.Signal[*mygo.Update]
	open             *ui.Signal[bool]
	downloadState    *ui.Signal[string]
	downloadProgress *ui.Signal[float32]
	downloadDetail   *ui.Signal[string]
	downloadError    *ui.Signal[string]
	downloadCancel   context.CancelFunc
	downloadToken    uint64
	lastRelaunchArgs []string
	md               markdown.Options
}

func newUpdateState(
	check func(context.Context) (*mygo.Update, error),
	install func(context.Context, *mygo.Update, func(downloaded, total int64)) error,
	relaunch func(args ...string),
) *updateState {
	return &updateState{
		check:            check,
		install:          install,
		relaunch:         relaunch,
		checking:         ui.NewSignal(false),
		noticeOpen:       ui.NewSignal(false),
		noticeKey:        ui.NewSignal(""),
		info:             ui.NewSignal[*mygo.Update](nil),
		open:             ui.NewSignal(false),
		downloadState:    ui.NewSignal("idle"),
		downloadProgress: ui.NewSignal[float32](0),
		downloadDetail:   ui.NewSignal(""),
		downloadError:    ui.NewSignal(""),
	}
}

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
		a.update.statusToken++
		token = a.update.statusToken
		a.update.checking.Set(true)
		a.update.noticeOpen.Set(false)
	} else {
		token = a.update.statusToken
	}
	go func() {
		update, err := a.update.check(context.Background())
		ctx.Post(func() {
			if manual && a.update.statusToken != token {
				return
			}
			if !manual && a.update.checking.Peek() {
				return
			}
			if manual {
				a.update.checking.Set(false)
			}
			if err != nil {
				if !manual {
					return
				}
				if errors.Is(err, mygo.ErrUpdatesDisabled) {
					a.update.noticeKey.Set("当前版本不支持自动更新")
				} else {
					a.update.noticeKey.Set("检查更新失败，请稍后重试")
				}
				a.update.noticeOpen.Set(true)
				return
			}
			if update == nil {
				if !manual {
					return
				}
				a.update.noticeKey.Set("WireReq 已是最新版本")
				a.update.noticeOpen.Set(true)
				return
			}
			if manual {
				a.update.statusToken++
				a.update.noticeOpen.Set(false)
			}
			a.update.downloadState.Set(downloadIdle)
			a.update.downloadError.Set("")
			a.update.downloadProgress.Set(0)
			a.update.downloadDetail.Set("")
			a.update.info.Set(update)
			a.update.open.Set(true)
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
	ui.Dialog(a.update.noticeOpen, func(panel ui.Element) {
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
			ui.DynamicOn(a.update.noticeKey.Get, func(key string) {
				ui.Text(locales.BySource(key)).Style(paramsHintStyle)
			})
			ui.Button(locales.Msg0296).Label(locales.Msg0296).
				OnClick(func() { a.update.noticeOpen.Set(false) }).
				Style(s.Width(160), s.Height(34))
		})
	})
}

var (
	updateDialogStyle = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Padding(22, 20), s.Gap(14))

	updateHeaderStyle       = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12))
	updateIconFallbackStyle = s.Of(s.Width(40), s.Height(40), s.Radius(10), s.Background(accentTint), s.Align(s.Center), s.Justify(s.Center))
	updateHeaderTextStyle   = s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))
	updateTitleRowStyle     = s.Of(s.Align(s.Center), s.Gap(8))
	updateTitleStyle        = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	updateVersionBadgeStyle = s.Of(s.Padding(2, 8), s.Radius(999), s.Background(accentTint))
	updateVersionBadgeText  = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(accentStrong), s.SingleLine(true))
	updateNotesCardStyle    = s.Of(
		s.Width(s.Fill), s.Height(300), s.Overflow(s.Scroll), s.Radius(10),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	updateNotesContentStyle = s.Of(s.Width(s.Fill), s.Padding(12, 14))
	updateNotesEmptyStyle   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	updateStatusStyle       = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Gap(6))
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
	a.update.downloadError.Set("")
	a.update.downloadProgress.Set(0)
	a.update.downloadDetail.Set(locales.Msg0310())
	a.update.downloadState.Set(downloadDownloading)

	a.update.downloadToken++
	token := a.update.downloadToken
	installCtx, cancel := context.WithCancel(context.Background())
	a.update.downloadCancel = cancel
	go func() {
		err := a.update.install(installCtx, update, func(done, total int64) {
			progress := float32(0)
			if total > 0 && done > 0 {
				progress = float32(done) / float32(total)
				if progress > 1 {
					progress = 1
				}
			}
			detail := formatDownloadProgress(done, total)
			ctx.Post(func() {
				if a.update.downloadToken != token {
					return
				}
				if total > 0 {
					a.update.downloadProgress.Set(progress)
				}
				a.update.downloadDetail.Set(detail)
			})
		})
		ctx.Post(func() {
			if a.update.downloadToken != token {
				return
			}
			a.update.downloadCancel = nil
			switch {
			case err == nil:
				a.update.downloadProgress.Set(1)
				a.update.downloadDetail.Set(locales.Msg0311())
				a.update.downloadState.Set(downloadDone)
				a.flushSave()
				a.restartAfterUpdate()
			case errors.Is(err, context.Canceled):
				a.update.downloadError.Set(locales.Msg0304())
				a.update.downloadState.Set(downloadCancelled)
			default:
				a.update.downloadError.Set(locales.Msg0302() + err.Error())
				a.update.downloadState.Set(downloadErrorState)
			}
		})
	}()
}

func (a *App) cancelDownload() {
	if a.update.downloadCancel != nil {
		a.update.downloadCancel()
	}
}

func (a *App) restartAfterUpdate() {
	a.update.lastRelaunchArgs = []string{"--updated"}
	if a.update.relaunch != nil {
		a.update.relaunch(a.update.lastRelaunchArgs...)
		return
	}
	mygo.App.Relaunch(a.update.lastRelaunchArgs...)
}

func (a *App) updateDialog() {
	ui.Dialog(a.update.open, func(panel ui.Element) {
		info := a.update.info.Peek()
		if info == nil {
			return
		}
		panel.Style(s.Width(560), s.MaxWidth(560), s.MinWidth(0), s.Padding(0), s.Gap(0))
		ui.Column().Style(updateDialogStyle).Children(func() {
			ui.Row().Style(updateHeaderStyle).Children(func() {
				if a.titleIcon != nil {
					ui.Image(a.titleIcon).Style(s.Width(40), s.Height(40), s.Radius(10))
				} else {
					ui.Box().Style(updateIconFallbackStyle).Children(func() {
						ui.Text("W").Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(accentStrong))
					})
				}
				ui.Column().Style(updateHeaderTextStyle).Children(func() {
					ui.Row().Style(updateTitleRowStyle).Children(func() {
						ui.Text(locales.Msg0305).Style(updateTitleStyle)
						ui.Box().Style(updateVersionBadgeStyle).Children(func() {
							ui.Text("v" + strings.TrimPrefix(info.Version, "v")).Style(updateVersionBadgeText)
						})
					})
					ui.Text(func() string {
						return locales.Msg0432() + mygo.App.Version() + locales.Msg0433() + info.Version
					}).Style(paramsHintStyle)
				})
			})
			notes := strings.TrimSpace(info.Notes)
			ui.ScrollView().Style(updateNotesCardStyle).Children(func() {
				ui.Column().Style(updateNotesContentStyle).Children(func() {
					if notes == "" {
						ui.Text(locales.Msg0308).Style(updateNotesEmptyStyle)
						return
					}
					markdown.View(notes, &a.update.md)
				})
			})
			ui.Column().Style(updateStatusStyle).Children(func() {
				ui.DynamicOn(a.update.downloadState.Get, func(state string) {
					switch state {
					case downloadDownloading:
						ui.DynamicOn(a.update.downloadDetail.Get, func(detail string) {
							ui.Text(detail).Style(paramsHintStyle)
						})
						ui.DynamicOn(a.update.downloadProgress.Get, func(progress float32) {
							ui.ProgressBar(progress).Style(s.Width(s.Fill))
						})
					case downloadDone:
						ui.DynamicOn(a.update.downloadDetail.Get, func(detail string) {
							if strings.TrimSpace(detail) != "" {
								ui.Text(detail).Style(paramsHintStyle)
							}
						})
					case downloadErrorState, downloadCancelled:
						ui.Text(a.update.downloadError.Peek()).Style(paramsHintStyle)
					}
				})
			})
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.Spacer()
				ui.DynamicOn(a.update.downloadState.Get, func(state string) {
					switch state {
					case downloadDownloading:
						ui.Button(locales.Msg0018).Label(locales.Msg0313()).
							OnClick(a.cancelDownload).
							Style(responseLiveButtonStyle)
					case downloadDone:
						ui.Button(locales.Msg0021).Label(locales.Msg0316()).
							OnClick(func() { a.update.open.Set(false) }).
							Style(responseLiveButtonStyle)
					default:
						ui.Button(locales.Msg0317).Label(locales.Msg0318()).
							OnClick(func() { a.update.open.Set(false) }).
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
							Style(s.Height(30), s.Padding(6, 16), s.Radius(7), s.NoShrink(true))
					}
				})
			})
		})
	})
}
