package appui

import (
	"context"
	"testing"

	"github.com/liwook/WireReq/internal/updatecheck"
)

func TestApplyInstallResultRelaunchesOnlyWhenRequired(t *testing.T) {
	app, _ := newTestAppWithUpdateDeps(t,
		func(context.Context) (*updatecheck.Release, error) { return nil, nil },
		nil,
	)

	tests := []struct {
		name     string
		result   InstallResult
		wantArg  []string
		wantQuit bool
	}{
		{"relaunch required", InstallResult{Outcome: InstallRelaunchRequired, DetailKey: "正在静默安装并自动重启…"}, []string{"--updated"}, false},
		{"silent helper scheduled", silentRestartResult(), nil, true},
		{"manual installer", manualInstallerResult(), nil, false},
		{"manual folder", manualFolderResult(), nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app.lastRelaunchArgs = nil
			quitCalled := false
			app.quit = func() { quitCalled = true }
			app.applyInstallResult(tt.result)
			if quitCalled != tt.wantQuit {
				t.Fatalf("quit called = %v, want %v", quitCalled, tt.wantQuit)
			}
			if tt.wantArg == nil {
				if app.lastRelaunchArgs != nil {
					t.Fatalf("unexpected relaunch: %v", app.lastRelaunchArgs)
				}
				return
			}
			if len(app.lastRelaunchArgs) != 1 || app.lastRelaunchArgs[0] != tt.wantArg[0] {
				t.Fatalf("relaunch args = %v, want %v", app.lastRelaunchArgs, tt.wantArg)
			}
		})
	}
}

func TestInstallResultDetailUsesI18nKey(t *testing.T) {
	app, _ := newTestAppWithUpdateDeps(t,
		func(context.Context) (*updatecheck.Release, error) { return nil, nil },
		nil,
	)
	app.applyInstallResult(manualInstallerResult())
	if got := app.downloadDetail.Peek(); got != "已打开安装包" {
		t.Errorf("detail = %q", got)
	}
}
