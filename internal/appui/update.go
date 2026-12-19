package appui

import (
	"context"
	"errors"
	"fmt"
	"github.com/liwook/WireReq/internal/i18n"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/updatecheck"
)

const (
	updateCheckDelay   = 3 * time.Second
	updateStatusEffect = 3 * time.Second
)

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
	var token uint64
	if manual {
		a.updateStatusToken++
		token = a.updateStatusToken
		a.updateChecking.Set(true)
		a.updateCheckStatus.Set(i18n.S("正在检查更新…"))
	} else {
		token = a.updateStatusToken
	}
	go func() {
		release, err := a.fetchRelease(context.Background())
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
			if err != nil || release == nil {
				if manual {
					a.updateCheckStatus.Set(i18n.S("检查失败，请稍后重试"))
					a.clearUpdateStatusLater(ctx, token)
				}
				return
			}
			if !updatecheck.Newer(mygo.App.Version(), release.Version) {
				if manual {
					a.updateCheckStatus.Set(i18n.S("当前已是最新版本 v") + strings.TrimPrefix(release.Version, "v"))
					a.clearUpdateStatusLater(ctx, token)
				}
				return
			}
			if manual {
				a.updateStatusToken++
				a.updateCheckStatus.Set("")
			}
			if a.aboutOpen.Peek() {
				a.aboutOpen.Set(false)
			}
			a.downloadState.Set(downloadIdle)
			a.downloadPath.Set("")
			a.downloadError.Set("")
			a.downloadProgress.Set(0)
			a.downloadDetail.Set("")
			a.updateInfo.Set(release)
			a.updateOpen.Set(true)
			if notify {
				notifyUpdate(release.Version)
			}
		})
	}()
}

func (a *App) clearUpdateStatusLater(ctx *ui.Context, token uint64) {
	ctx.After(updateStatusEffect, func() {
		if a.updateStatusToken == token {
			a.updateCheckStatus.Set("")
		}
	})
}

func (a *App) clearUpdateStatus() {
	a.updateStatusToken++
	a.updateCheckStatus.Set("")
	a.updateChecking.Set(false)
}

const updateNotificationID = "wirereq-update"

func notifyUpdate(version string) {
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:       updateNotificationID,
		Title:    i18n.S("WireReq 有新版本"),
		Subtitle: "v" + strings.TrimPrefix(version, "v"),
		Body:     i18n.S("点击查看更新说明并下载。"),
	})
	_ = n.Show()
}

var (
	aboutDialogStyle = s.Of(s.Width(440), s.Gap(10))
	aboutBrandStyle  = s.Of(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(accentStrong))
	aboutStatusStyle = s.Of(
		s.Width(210), s.SingleLine(true), s.NoShrink(true),
		s.FontSize(12), s.TextColor(s.Palette.TextMuted),
	)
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
				version = i18n.S("开发版本")
			}
			ui.Text(i18n.S("版本 v") + version).Style(paramsHintStyle)
			ui.Text(i18n.L("本地优先的 HTTP / WebSocket 桌面客户端。")).Style(paramsHintStyle)
			ui.Row().Style(bodyToolbarStyle).Children(func() {
				ui.DynamicOn(a.updateCheckStatus.Get, func(status string) {
					ui.Text(status).Style(aboutStatusStyle)
				})
				ui.Spacer()
				ui.Button(i18n.L("检查更新")).Label(i18n.S("检查更新")).
					Disabled(func() bool { return a.updateChecking.Get() }).
					OnClick(func() { a.checkForUpdate(ui.Current(), true, false) }).
					Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
				ui.Button(i18n.L("关闭")).Label(i18n.S("关闭关于")).
					OnClick(func() { a.aboutOpen.Set(false) }).
					Style(responseLiveButtonStyle)
			})
		})
	})
}

var (
	updateDialogStyle = s.Of(s.Width(520), s.Gap(10))
	updateNotesStyle  = s.Of(
		s.Width(s.Fill), s.Padding(8, 10), s.Radius(6),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		s.FontSize(12),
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
			return i18n.S("未知大小")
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

func downloadDestination(dataDir string) string {
	home, err := os.UserHomeDir()
	if err == nil {
		dir := filepath.Join(home, "Downloads")
		if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
			return dir
		}
	}
	return dataDir
}

func (a *App) startDownload(ctx *ui.Context, release *updatecheck.Release) {
	asset, err := updatecheck.PickAsset(release, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		a.downloadError.Set(err.Error())
		a.downloadState.Set(downloadErrorState)
		return
	}
	a.downloadPath.Set("")
	a.downloadError.Set("")
	a.downloadProgress.Set(0)
	a.downloadDetail.Set(formatDownloadProgress(0, asset.Size))
	a.downloadState.Set(downloadDownloading)
	assetSize := asset.Size

	a.downloadToken++
	token := a.downloadToken
	downloadCtx, cancel := context.WithCancel(context.Background())
	a.downloadCancel = cancel
	go func() {
		path, err := a.downloadRelease(downloadCtx, asset, downloadDestination(a.store.Dir()), func(done, total int64) {
			size := total
			if size <= 0 {
				size = assetSize
			}
			progress := float32(0)
			if size > 0 && done > 0 {
				progress = float32(done) / float32(size)
			}
			detail := formatDownloadProgress(done, size)
			ctx.Post(func() {
				if a.downloadToken == token {
					a.downloadProgress.Set(progress)
					a.downloadDetail.Set(detail)
				}
			})
		})
		ctx.Post(func() {
			if a.downloadToken != token {
				return
			}
			a.downloadCancel = nil
			switch {
			case err == nil:
				a.downloadPath.Set(path)
				a.downloadProgress.Set(1)
				size := assetSize
				if size <= 0 {
					if info, statErr := os.Stat(path); statErr == nil {
						size = info.Size()
					}
				}
				a.downloadDetail.Set(i18n.S("已完成 ") + formatBytes(int(size)))
				a.downloadState.Set(downloadDone)
				result, installErr := a.installUpdate(path, filepath.Base(path))
				if installErr != nil {
					a.downloadError.Set(a.trs("安装失败：") + installErr.Error())
					a.downloadState.Set(downloadErrorState)
					return
				}
				a.applyInstallResult(result)
			case errors.Is(err, context.Canceled):
				a.downloadError.Set(i18n.S("已取消下载"))
				a.downloadState.Set(downloadCancelled)
			default:
				a.downloadError.Set(err.Error())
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

func (a *App) retryInstall() {
	path := a.downloadPath.Peek()
	if path == "" {
		return
	}
	result, err := a.installUpdate(path, filepath.Base(path))
	if err != nil {
		a.downloadError.Set(a.trs("安装失败：") + err.Error())
		return
	}
	a.downloadError.Set("")
	a.applyInstallResult(result)
	a.downloadState.Set(downloadDone)
}

func (a *App) updateDialog() {
	ui.Dialog(a.updateOpen, func(_ ui.Element) {
		ui.Column().Style(updateDialogStyle).Children(func() {
			ui.Text(i18n.L("发现新版本")).Style(envManagerTitleStyle)
			info := a.updateInfo.Peek()
			if info == nil {
				return
			}
			ui.Text(i18n.S("当前 ") + mygo.App.Version() + i18n.S(" → 新版本 ") + info.Version).
				Style(paramsHintStyle)
			notes := strings.TrimSpace(info.Notes)
			if notes == "" {
				notes = i18n.S("（该版本未提供说明）")
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(220), s.Overflow(s.Scroll)).Children(func() {
				ui.Text(notes).Style(updateNotesStyle)
			})
			ui.DynamicOn(a.downloadState.Get, func(state string) {
				switch state {
				case downloadDownloading:
					ui.DynamicOn(a.downloadDetail.Get, func(detail string) {
						ui.Text(i18n.S("正在下载… ") + detail).Style(paramsHintStyle)
					})
					ui.DynamicOn(a.downloadProgress.Get, func(progress float32) {
						ui.ProgressBar(progress).Style(s.Width(s.Fill))
					})
				case downloadDone:
					ui.Text(i18n.S("已下载到 ") + a.downloadPath.Peek()).Style(paramsHintStyle)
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
						ui.Button(i18n.L("取消")).Label(i18n.S("取消下载")).
							OnClick(a.cancelDownload).
							Style(responseLiveButtonStyle)
					case downloadDone:
						ui.Button(i18n.L("打开所在目录")).Label(i18n.S("打开下载目录")).
							OnClick(func() { mygo.Shell.ShowItemInFolder(a.downloadPath.Get()) }).
							Style(responseLiveButtonStyle)
						ui.Button(i18n.L("关闭")).Label(i18n.S("关闭更新")).
							OnClick(func() { a.updateOpen.Set(false) }).
							Style(responseLiveButtonStyle)
					default:
						ui.Button(i18n.L("稍后")).Label(i18n.S("稍后再说")).
							OnClick(func() { a.updateOpen.Set(false) }).
							Style(responseLiveButtonStyle)
						if state == downloadErrorState {
							if a.downloadPath.Peek() != "" {
								ui.Button(i18n.L("打开所在目录")).Label(i18n.S("打开下载目录")).
									OnClick(func() { mygo.Shell.ShowItemInFolder(a.downloadPath.Get()) }).
									Style(responseLiveButtonStyle)
								ui.Button(i18n.L("手动安装")).Label(i18n.S("手动安装")).
									OnClick(a.retryInstall).
									Style(responseLiveButtonStyle)
							}
							ui.Button(i18n.L("打开下载页面")).Label(i18n.S("打开下载页面")).
								OnClick(func() { ui.Current().OpenURL(info.URL) }).
								Style(responseLiveButtonStyle)
						}
						ui.Button(i18n.L("下载")).Label(i18n.S("下载安装包")).
							OnClick(func() { a.startDownload(ui.Current(), info) }).
							Style(s.Height(28), s.Padding(4, 12), s.NoShrink(true))
					}
				})
			})
		})
	})
}
