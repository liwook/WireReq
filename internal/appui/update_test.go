package appui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/updatecheck"
)

func newTestAppWithFetch(t *testing.T, fetch func(context.Context) (*updatecheck.Release, error)) (*App, *ui.Tester) {
	t.Helper()
	app, err := New(Options{
		DataDir:      writeTestWorkspace(t, testWorkspaceData()),
		Secrets:      newMemorySecrets(),
		FetchRelease: fetch,
	})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	return app, tt
}

func waitForCheckStatus(t *testing.T, app *App, tt *ui.Tester, want string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		tt.Frame()
		if strings.Contains(app.updateCheckStatus.Peek(), want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("check status = %q, want to contain %q", app.updateCheckStatus.Peek(), want)
}

func TestAboutDialogShowsVersionAndUpdateCheck(t *testing.T) {
	app, tt := newTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("关于 WireReq"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.aboutOpen.Peek() {
		t.Fatal("about dialog did not open")
	}
	for _, want := range []string{"WireReq", "版本", "检查更新"} {
		if !tt.HasText(want) {
			t.Errorf("about dialog missing %q", want)
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if app.aboutOpen.Peek() {
		t.Fatal("about dialog did not close")
	}
}

func TestManualCheckUpToDateKeepsAboutDialogOpen(t *testing.T) {
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		return &updatecheck.Release{Version: "0.0.0", URL: "https://example.com/release"}, nil
	})
	app.aboutOpen.Set(true)
	tt.Frame()

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitForCheckStatus(t, app, tt, "当前已是最新版本")
	if !app.aboutOpen.Peek() {
		t.Fatal("about dialog closed when already up to date")
	}
	if !tt.HasText("当前已是最新版本 v0.0.0") {
		t.Errorf("status text not rendered: %q", app.updateCheckStatus.Peek())
	}
}

func TestManualCheckFailureKeepsAboutDialogOpen(t *testing.T) {
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		return nil, errors.New("offline")
	})
	app.aboutOpen.Set(true)
	tt.Frame()

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitForCheckStatus(t, app, tt, "检查失败")
	if !app.aboutOpen.Peek() {
		t.Fatal("about dialog closed when the check failed")
	}
}

func TestManualCheckNewVersionOpensUpdateDialog(t *testing.T) {
	app, tt := newTestAppWithFetch(t, func(context.Context) (*updatecheck.Release, error) {
		return &updatecheck.Release{
			Version: "9.9.9", Notes: "新版说明", URL: "https://example.com/release",
		}, nil
	})
	app.aboutOpen.Set(true)
	tt.Frame()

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
	if app.aboutOpen.Peek() {
		t.Error("about dialog stayed open when a new version was found")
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
	for _, want := range []string{"发现新版本", "9.9.9", "测试更新说明", "去下载", "稍后"} {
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
