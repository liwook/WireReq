package appui

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/updatecheck"
)

func newTestAppWithFetch(t *testing.T, fetch func(context.Context) (*updatecheck.Release, error)) (*App, *ui.Tester) {
	return newTestAppWithUpdateDeps(t, fetch, nil)
}

func newTestAppWithUpdateDeps(t *testing.T, fetch func(context.Context) (*updatecheck.Release, error), download func(context.Context, *updatecheck.Asset, string, func(int64, int64)) (string, error), install ...func(string, string) (InstallResult, error)) (*App, *ui.Tester) {
	t.Helper()
	relaunched := make(chan []string, 1)
	installFn := func(string, string) (InstallResult, error) {
		return InstallResult{Outcome: InstallManualInstallerOpened, DetailKey: "测试安装已启动"}, nil
	}
	if len(install) > 0 && install[0] != nil {
		installFn = install[0]
	}
	app, err := New(Options{
		DataDir:         writeTestWorkspace(t, testWorkspaceData()),
		Secrets:         newMemorySecrets(),
		FetchRelease:    fetch,
		DownloadRelease: download,
		InstallUpdate:   installFn,
		Relaunch: func(args ...string) {
			relaunched <- args
		},
		Quit: func() {},
	})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	return app, tt
}

func openAboutSettings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("关于 WireReq"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func waitForNotice(t *testing.T, app *App, tt *ui.Tester, wantKey string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		tt.Frame()
		if app.updateNoticeOpen.Peek() && app.updateNoticeKey.Peek() == wantKey {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("notice open=%v key=%q, want %q", app.updateNoticeOpen.Peek(), app.updateNoticeKey.Peek(), wantKey)
}

func TestAboutSettingsShowsVersionAndCheckButton(t *testing.T) {
	app, tt := newTestApp(t)
	openAboutSettings(t, tt)
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed")
	}
	for _, want := range []string{"关于 WireReq", app.versionLine(), "检查更新"} {
		if !tt.HasText(want) {
			t.Errorf("about settings missing %q", want)
		}
	}
}

func TestStaleManualCheckDoesNotOpenNotice(t *testing.T) {
	called := make(chan struct{})
	result := make(chan *updatecheck.Release)
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		close(called)
		return <-result, nil
	})
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	<-called
	app.updateStatusToken++
	app.updateNoticeOpen.Set(false)
	tt.Frame()

	result <- &updatecheck.Release{Version: "0.0.0", URL: "https://example.com/release"}
	for i := 0; i < 20; i++ {
		tt.Frame()
	}
	if app.updateNoticeOpen.Peek() {
		t.Fatal("stale check opened the update notice")
	}
}

func TestManualCheckUpToDateShowsNotice(t *testing.T) {
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		return &updatecheck.Release{Version: "0.0.0", URL: "https://example.com/release"}, nil
	})
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitForNotice(t, app, tt, "WireReq 已是最新版本")
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed when already up to date")
	}
	if !tt.HasText("WireReq 已是最新版本") || !tt.HasText("好") {
		t.Error("update notice content is missing")
	}
	if err := tt.Click("好"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.updateNoticeOpen.Peek() {
		t.Fatal("update notice did not close")
	}
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed after closing the update notice")
	}
}

func TestManualCheckFailureShowsNotice(t *testing.T) {
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		return nil, errors.New("offline")
	})
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitForNotice(t, app, tt, "检查更新失败，请稍后重试")
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed when the check failed")
	}
}

func TestManualCheckNewVersionOpensUpdateDialog(t *testing.T) {
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		return &updatecheck.Release{
			Version: "9.9.9", Notes: "新版说明", URL: "https://example.com/release",
		}, nil
	})
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		tt.Frame()
		if app.updateOpen.Peek() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !app.updateOpen.Peek() {
		t.Fatal("update dialog did not open")
	}
	if !app.settingsOpen.Peek() {
		t.Error("settings dialog closed when a new version was found")
	}
	if tt.HasText("WireReq 已是最新版本") {
		t.Error("up-to-date notice shown for a new version")
	}
}

func waitForDownloadState(t *testing.T, app *App, tt *ui.Tester, want string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		tt.Frame()
		if app.downloadState.Peek() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("download state = %q, want %q", app.downloadState.Peek(), want)
}

func currentPlatformRelease() *updatecheck.Release {
	const version = "9.9.9"
	name := "wirereq-" + version + ".dmg"
	switch runtime.GOOS {
	case "windows":
		name = "wirereq-setup-" + version + "-amd64.exe"
	case "linux":
		name = "wirereq-" + version + "-linux-amd64.tar.gz"
	}
	return &updatecheck.Release{
		Version: version,
		Assets:  []updatecheck.Asset{{Name: name, URL: "https://example.com/installer"}},
	}
}

func TestFormatDownloadProgress(t *testing.T) {
	if got := formatBytes(1536); got != "1.5 KB" {
		t.Errorf("formatBytes(1536) = %q", got)
	}
	if got := formatDownloadProgress(512, 1024); got != "512 B / 1.0 KB（50%）" {
		t.Errorf("formatDownloadProgress(512, 1024) = %q", got)
	}
	if got := formatDownloadProgress(512, -1); got != "512 B" {
		t.Errorf("formatDownloadProgress with unknown total = %q", got)
	}
}

func TestUpdateDialogDownloadsMatchingAsset(t *testing.T) {
	release := currentPlatformRelease()
	app, tt := newTestAppWithUpdateDeps(t,
		func(context.Context) (*updatecheck.Release, error) { return release, nil },
		func(_ context.Context, asset *updatecheck.Asset, destDir string, progress func(int64, int64)) (string, error) {
			progress(5, 10)
			progress(10, 10)
			return filepath.Join(destDir, asset.Name), nil
		},
	)
	app.updateInfo.Set(release)
	app.updateOpen.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadDone)
	if app.downloadPath.Peek() == "" {
		t.Error("download path is empty")
	}
	if !tt.HasText("已下载到") || !tt.HasText("打开所在目录") {
		t.Error("download result actions are missing")
	}
	if app.downloadDetail.Peek() != "测试安装已启动" {
		t.Errorf("install detail = %q", app.downloadDetail.Peek())
	}
}

func TestUpdateDialogDownloadAutoInstallsAndQuits(t *testing.T) {
	release := currentPlatformRelease()
	app, tt := newTestAppWithUpdateDeps(t,
		func(context.Context) (*updatecheck.Release, error) { return release, nil },
		func(_ context.Context, asset *updatecheck.Asset, destDir string, _ func(int64, int64)) (string, error) {
			return filepath.Join(destDir, asset.Name), nil
		},
		func(string, string) (InstallResult, error) { return silentRestartResult(), nil },
	)
	quitCalled := false
	app.quit = func() { quitCalled = true }
	app.updateInfo.Set(release)
	app.updateOpen.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadDone)
	if !quitCalled {
		t.Fatal("old process was not asked to quit after silent install was scheduled")
	}
}

func TestUpdateDialogInstallFailureKeepsManualActions(t *testing.T) {
	release := currentPlatformRelease()
	app, tt := newTestAppWithUpdateDeps(t,
		func(context.Context) (*updatecheck.Release, error) { return release, nil },
		func(_ context.Context, asset *updatecheck.Asset, destDir string, _ func(int64, int64)) (string, error) {
			return filepath.Join(destDir, asset.Name), nil
		},
		func(string, string) (InstallResult, error) { return InstallResult{}, errors.New("installer blocked") },
	)
	app.updateInfo.Set(release)
	app.updateOpen.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadErrorState)
	if !tt.HasText("安装失败") || !tt.HasText("手动安装") || !tt.HasText("打开所在目录") {
		t.Error("install failure actions are missing")
	}
}

func TestUpdateDialogDownloadFailureKeepsReleaseLink(t *testing.T) {
	release := currentPlatformRelease()
	app, tt := newTestAppWithUpdateDeps(t,
		func(context.Context) (*updatecheck.Release, error) { return release, nil },
		func(context.Context, *updatecheck.Asset, string, func(int64, int64)) (string, error) {
			return "", errors.New("network down")
		},
	)
	app.updateInfo.Set(release)
	app.updateOpen.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadErrorState)
	if !tt.HasText("打开下载页面") {
		t.Error("release page fallback is missing")
	}
}

func TestUpdateDialogShowsRelease(t *testing.T) {
	app, tt := newTestApp(t)
	app.updateInfo.Set(&updatecheck.Release{
		Version: "9.9.9",
		Notes:   "测试更新说明",
		URL:     "https://example.com/release",
	})
	app.updateOpen.Set(true)
	tt.Frame()
	for _, want := range []string{"发现新版本", "9.9.9", "测试更新说明", "下载", "稍后"} {
		if !tt.HasText(want) {
			t.Errorf("update dialog missing %q", want)
		}
	}
	if err := tt.Click("稍后"); err != nil {
		t.Fatal(err)
	}
	if app.updateOpen.Peek() {
		t.Fatal("dialog did not close")
	}
}
