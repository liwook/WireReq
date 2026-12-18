//go:build !windows

package appui

import (
	"runtime"

	"github.com/egoist/mygo"
)

// installDownloadedUpdate opens the downloaded installer on macOS and reveals
// the download on Linux, where unattended installation needs elevated rights.
func installDownloadedUpdate(path, assetName string) (string, error) {
	if runtime.GOOS == "darwin" {
		if err := mygo.Shell.OpenPath(path); err != nil {
			return "", err
		}
		return "已打开安装包", nil
	}
	mygo.Shell.ShowItemInFolder(path)
	return "已打开下载目录", nil
}
