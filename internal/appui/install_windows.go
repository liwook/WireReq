package appui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const windowsUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\io.github.liwook.wirereq`

func windowsExeName() string {
	exe, err := os.Executable()
	if err == nil && filepath.Base(exe) != "" {
		return filepath.Base(exe)
	}
	return "WireReq.exe"
}

func windowsInstalledExe() string {
	name := windowsExeName()
	key, err := registry.OpenKey(registry.CURRENT_USER, windowsUninstallKey, registry.QUERY_VALUE)
	if err == nil {
		defer key.Close()
		if location, _, err := key.GetStringValue("InstallLocation"); err == nil && strings.TrimSpace(location) != "" {
			return filepath.Join(location, name)
		}
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	return filepath.Join(local, "Programs", "WireReq", name)
}

func startDetachedProcess(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd.Start()
}

func escapePowerShell(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// installDownloadedUpdate runs the NSIS installer silently. The installer
// reads InstallLocation from the registry, so it updates the existing install
// in place. A detached helper waits for the installer to exit and relaunches
// the new version after the current app has been closed by the installer.
func installDownloadedUpdate(path, assetName string) (string, error) {
	if !strings.HasSuffix(strings.ToLower(assetName), ".exe") {
		if err := startDetachedProcess("rundll32.exe", "SHELL32.DLL,ShellExec_RunDLL", path); err != nil {
			return "", err
		}
		return "已打开安装包", nil
	}

	cmd := exec.Command(path, "/S")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}

	exe := windowsInstalledExe()
	if exe == "" {
		return "正在静默安装，请手动启动新版本", nil
	}
	quoted := escapePowerShell(exe)
	script := fmt.Sprintf(
		"$ErrorActionPreference='SilentlyContinue'; $p=Get-Process -Id %d -ErrorAction SilentlyContinue; "+
			"while ($p) { Start-Sleep -Milliseconds 300; $p=Get-Process -Id %d -ErrorAction SilentlyContinue }; "+
			"Start-Sleep -Milliseconds 500; if (Test-Path '%s') { Start-Process -FilePath '%s' }",
		cmd.Process.Pid, cmd.Process.Pid, quoted, quoted,
	)
	if err := startDetachedProcess("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script); err != nil {
		return "正在静默安装，请手动启动新版本", nil
	}
	return "正在静默安装并自动重启…", nil
}
