package appui

import "github.com/egoist/mygo"

// InstallOutcome tells the app whether an installer opened manually or a
// silent install already scheduled a restart.
type InstallOutcome string

const (
	InstallRelaunchRequired       InstallOutcome = "relaunchRequired"
	InstallSilentRestartScheduled InstallOutcome = "silentRestartScheduled"
	InstallManualInstallerOpened  InstallOutcome = "manualInstallerOpened"
	InstallManualFolderOpened     InstallOutcome = "manualFolderOpened"
	InstallFailed                 InstallOutcome = "failed"
)

// InstallResult carries an i18n key instead of translated text so the detail
// follows the language selected when the result is displayed.
type InstallResult struct {
	Outcome    InstallOutcome
	DetailKey  string
	DetailArgs []any
}

func manualInstallerResult() InstallResult {
	return InstallResult{Outcome: InstallManualInstallerOpened, DetailKey: "已打开安装包"}
}

func manualFolderResult() InstallResult {
	return InstallResult{Outcome: InstallManualFolderOpened, DetailKey: "已打开下载目录"}
}

func silentRestartResult() InstallResult {
	return InstallResult{Outcome: InstallSilentRestartScheduled, DetailKey: "正在静默安装并自动重启…"}
}

func silentManualStartResult() InstallResult {
	return InstallResult{Outcome: InstallManualFolderOpened, DetailKey: "正在静默安装，请手动启动新版本"}
}

func (a *App) applyInstallResult(result InstallResult) {
	a.downloadDetail.Set(a.trs(result.DetailKey, result.DetailArgs...))
	switch result.Outcome {
	case InstallRelaunchRequired:
		a.restartAfterUpdate()
	case InstallSilentRestartScheduled:
		a.savePreferencesNow()
		a.quitAfterUpdate()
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

func (a *App) quitAfterUpdate() {
	if a.quit != nil {
		a.quit()
		return
	}
	mygo.App.Quit()
}
