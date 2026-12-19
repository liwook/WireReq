//go:build !windows

package appui

import (
	"runtime"

	"github.com/egoist/mygo"
)

// installDownloadedUpdate opens the downloaded installer on macOS and reveals
// the download on Linux, where unattended installation needs elevated rights.
func installDownloadedUpdate(path, assetName string) (InstallResult, error) {
	if runtime.GOOS == "darwin" {
		if err := mygo.Shell.OpenPath(path); err != nil {
			return InstallResult{}, err
		}
		return manualInstallerResult(), nil
	}
	mygo.Shell.ShowItemInFolder(path)
	return manualFolderResult(), nil
}
