package appui

import (
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
)

const screenshotDir = "../../docs/screenshots"

// TestGenerateScreenshots renders the README screenshots from the current UI
// and test fixtures. Run it with GENERATE_SCREENSHOTS=1 after UI changes:
//
//	GENERATE_SCREENSHOTS=1 go test ./internal/appui -run TestGenerateScreenshots -count=1
func TestGenerateScreenshots(t *testing.T) {
	if os.Getenv("GENERATE_SCREENSHOTS") == "" {
		t.Skip("set GENERATE_SCREENSHOTS=1 to regenerate README screenshots")
	}
	if err := os.MkdirAll(screenshotDir, 0o755); err != nil {
		t.Fatal(err)
	}

	render := func(name string, setup func(*App, *ui.Tester)) {
		app, tt := newTestApp(t)
		if setup != nil {
			setup(app, tt)
		}
		tt.Frame()
		path := filepath.Join(screenshotDir, name)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
	}

	render("m2-http.png", func(app *App, tt *ui.Tester) {
		app.mode.Set(modeHTTP)
		app.treeSelected.Set(testLoginID)
		tt.Frame()
	})
	render("m2-auth.png", func(app *App, tt *ui.Tester) {
		req := app.requests[testLoginID]
		req.authType.Set(authBearer)
		req.authToken.Set("demo-session-token")
		req.section.Set(3)
		for _, id := range []string{testLoginID} {
			app.openRequest(app.requests[id])
		}
		tt.Frame()
	})
	render("m2-env.png", func(_ *App, tt *ui.Tester) {
		tt.Click("管理环境")
	})
	render("m2-history.png", func(app *App, tt *ui.Tester) {
		base := time.Date(2026, 12, 17, 10, 30, 0, 0, time.Local)
		app.history.Set([]*historyEntry{
			{HistoryEntry: workspace.HistoryEntry{ID: "h1", RequestID: testLoginID, Name: "登录", Method: "POST", URL: "https://api.example.com/v1/login", Status: http.StatusOK, DurationMS: 742, At: base}, req: app.requests[testLoginID]},
			{HistoryEntry: workspace.HistoryEntry{ID: "h2", RequestID: testCaptchaID, Name: "获取验证码", Method: "GET", URL: "https://api.example.com/v1/auth/captcha", Status: http.StatusOK, DurationMS: 48, At: base.Add(-2 * time.Minute)}, req: app.requests[testCaptchaID]},
			{HistoryEntry: workspace.HistoryEntry{ID: "h3", RequestID: testLoginID, Name: "登录", Method: "POST", URL: "https://api.example.com/v1/login", Status: http.StatusUnauthorized, DurationMS: 58, At: base.Add(-5 * time.Minute)}, req: app.requests[testLoginID]},
		})
		app.sidebarTab.Set(sidebarHistory)
		tt.Frame()
	})
	render("m3-ws.png", func(app *App, tt *ui.Tester) {
		app.mode.Set(modeWS)
		app.openRequest(app.requests[testWSID])
		tt.Frame()
	})
	render("m4-import.png", func(_ *App, tt *ui.Tester) {
		tt.Click("设置")
		tt.Click("导入集合")
		tt.Frame()
		tt.Click("导入")
	})
}
