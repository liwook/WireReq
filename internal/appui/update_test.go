package appui

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/i18n"
)

func newTestAppWithUpdates(t *testing.T, check func(context.Context) (*mygo.Update, error), install func(context.Context, *mygo.Update, func(int64, int64)) error) (*App, *ui.Tester, chan []string) {
	t.Helper()
	relaunched := make(chan []string, 1)
	if install == nil {
		install = func(context.Context, *mygo.Update, func(int64, int64)) error { return nil }
	}
	app, err := New(Options{
		DataDir:       writeTestWorkspace(t, testWorkspaceData()),
		Secrets:       newMemorySecrets(),
		CheckUpdate:   check,
		InstallUpdate: install,
		Relaunch: func(args ...string) {
			relaunched <- args
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.SetLocale(i18n.ToTag(app.language.Peek()))
	tt.Frame()
	return app, tt, relaunched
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
		if app.update.noticeOpen.Peek() && app.update.noticeKey.Peek() == wantKey {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("notice open=%v key=%q, want %q", app.update.noticeOpen.Peek(), app.update.noticeKey.Peek(), wantKey)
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
	result := make(chan *mygo.Update)
	app, tt, _ := newTestAppWithUpdates(t, func(context.Context) (*mygo.Update, error) {
		close(called)
		return <-result, nil
	}, nil)
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	<-called
	app.update.statusToken++
	app.update.noticeOpen.Set(false)
	tt.Frame()

	result <- &mygo.Update{Version: "9.9.9"}
	for i := 0; i < 20; i++ {
		tt.Frame()
	}
	if app.update.noticeOpen.Peek() {
		t.Fatal("stale check opened the update notice")
	}
}

func TestManualCheckUpToDateShowsNotice(t *testing.T) {
	app, tt, _ := newTestAppWithUpdates(t, func(context.Context) (*mygo.Update, error) {
		return nil, nil
	}, nil)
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
	if app.update.noticeOpen.Peek() {
		t.Fatal("update notice did not close")
	}
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed after closing the update notice")
	}
}

func TestManualCheckFailureShowsNotice(t *testing.T) {
	app, tt, _ := newTestAppWithUpdates(t, func(context.Context) (*mygo.Update, error) {
		return nil, errors.New("offline")
	}, nil)
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitForNotice(t, app, tt, "检查更新失败，请稍后重试")
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed when the check failed")
	}
}

func TestManualCheckUpdatesDisabledShowsNotice(t *testing.T) {
	app, tt, _ := newTestAppWithUpdates(t, func(context.Context) (*mygo.Update, error) {
		return nil, mygo.ErrUpdatesDisabled
	}, nil)
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitForNotice(t, app, tt, "当前版本不支持自动更新")
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog closed when updates are disabled")
	}
}

func TestManualCheckNewVersionOpensUpdateDialog(t *testing.T) {
	app, tt, _ := newTestAppWithUpdates(t, func(context.Context) (*mygo.Update, error) {
		return &mygo.Update{Version: "9.9.9", Notes: "新版说明"}, nil
	}, nil)
	openAboutSettings(t, tt)

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		tt.Frame()
		if app.update.open.Peek() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !app.update.open.Peek() {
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
		if app.update.downloadState.Peek() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("download state = %q, want %q", app.update.downloadState.Peek(), want)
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

func TestUpdateDialogInstallsUpdateAndRelaunches(t *testing.T) {
	update := &mygo.Update{Version: "9.9.9", Notes: "测试更新说明"}
	app, tt, relaunched := newTestAppWithUpdates(t,
		func(context.Context) (*mygo.Update, error) { return update, nil },
		func(_ context.Context, up *mygo.Update, progress func(int64, int64)) error {
			if up != update {
				t.Errorf("installed update = %p, want %p", up, update)
			}
			progress(5, 10)
			progress(10, 10)
			return nil
		},
	)
	app.update.info.Set(update)
	app.update.open.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadDone)
	if got := app.update.downloadDetail.Peek(); got != "更新已安装，正在重启…" {
		t.Errorf("update detail = %q", got)
	}
	select {
	case args := <-relaunched:
		if len(args) != 1 || args[0] != "--updated" {
			t.Errorf("relaunch args = %v, want [--updated]", args)
		}
	default:
		t.Fatal("app was not relaunched after install")
	}
}

func TestUpdateDialogInstallFailureKeepsRetryAndReleaseLink(t *testing.T) {
	update := &mygo.Update{Version: "9.9.9", Notes: "测试更新说明"}
	app, tt, _ := newTestAppWithUpdates(t,
		func(context.Context) (*mygo.Update, error) { return update, nil },
		func(context.Context, *mygo.Update, func(int64, int64)) error {
			return errors.New("network down")
		},
	)
	app.update.info.Set(update)
	app.update.open.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadErrorState)
	for _, want := range []string{"更新失败", "重试", "打开下载页面"} {
		if !tt.HasText(want) {
			t.Errorf("update failure actions missing %q", want)
		}
	}
	if tt.HasText("打开所在目录") || tt.HasText("手动安装") {
		t.Error("legacy installer actions should be removed")
	}
}

func TestUpdateDialogCanCancelDownload(t *testing.T) {
	update := &mygo.Update{Version: "9.9.9", Notes: "测试更新说明"}
	started := make(chan struct{})
	app, tt, relaunched := newTestAppWithUpdates(t,
		func(context.Context) (*mygo.Update, error) { return update, nil },
		func(ctx context.Context, _ *mygo.Update, _ func(int64, int64)) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		},
	)
	app.update.info.Set(update)
	app.update.open.Set(true)
	tt.Frame()

	if err := tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	<-started
	tt.Frame()
	if err := tt.Click("取消下载"); err != nil {
		t.Fatal(err)
	}
	waitForDownloadState(t, app, tt, downloadCancelled)
	if !tt.HasText("已取消下载") {
		t.Error("cancel message is missing")
	}
	select {
	case args := <-relaunched:
		t.Fatalf("cancelled update relaunched the app: %v", args)
	default:
	}
}

func TestUpdateDialogShowsRelease(t *testing.T) {
	app, tt, _ := newTestAppWithUpdates(t, nil, nil)
	app.update.info.Set(&mygo.Update{
		Version: "9.9.9",
		Notes:   "测试更新说明",
	})
	app.update.open.Set(true)
	tt.Frame()
	for _, want := range []string{"发现新版本", "9.9.9", "测试更新说明", "下载", "稍后"} {
		if !tt.HasText(want) {
			t.Errorf("update dialog missing %q", want)
		}
	}
	if err := tt.Click("稍后"); err != nil {
		t.Fatal(err)
	}
	if app.update.open.Peek() {
		t.Fatal("dialog did not close")
	}
}

func TestUpdateDialogRendersMarkdownNotes(t *testing.T) {
	app, tt, _ := newTestAppWithUpdates(t, nil, nil)
	app.update.info.Set(&mygo.Update{
		Version: "1.2.3",
		Notes:   "## 新功能\n\n- **更快的保存** 与 `autosave`\n\n### 优化\n\n1. 列表项",
	})
	app.update.open.Set(true)
	tt.Frame()
	for _, want := range []string{"新功能", "更快的保存", "autosave", "优化", "列表项"} {
		if !tt.HasText(want) {
			t.Errorf("update dialog missing rendered text %q", want)
		}
	}
	for _, raw := range []string{"## 新功能", "**更快的保存**", "`autosave`"} {
		if tt.HasText(raw) {
			t.Errorf("update dialog still shows raw markdown %q", raw)
		}
	}
}
