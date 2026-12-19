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
// in place. A detached helper waits for both the installer and the current
// app to exit before starting the new version; otherwise the single instance
// lock would swallow the relaunch while the old process is still running.
func installDownloadedUpdate(path, assetName string) (InstallResult, error) {
	if !strings.HasSuffix(strings.ToLower(assetName), ".exe") {
		if err := startDetachedProcess("rundll32.exe", "SHELL32.DLL,ShellExec_RunDLL", path); err != nil {
			return InstallResult{}, err
		}
		return manualInstallerResult(), nil
	}

	cmd := exec.Command(path, "/S")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	if err := cmd.Start(); err != nil {
		return InstallResult{}, err
	}

	exe := windowsInstalledExe()
	if exe == "" {
		return silentManualStartResult(), nil
	}
	quoted := escapePowerShell(exe)
	script := fmt.Sprintf(
		"$ErrorActionPreference='SilentlyContinue'; $deadline=(Get-Date).AddMinutes(5); "+
			"while ((Get-Process -Id %d -ErrorAction SilentlyContinue) -and (Get-Date) -lt $deadline) { Start-Sleep -Milliseconds 300 }; "+
			"while ((Get-Process -Id %d -ErrorAction SilentlyContinue) -and (Get-Date) -lt $deadline) { Start-Sleep -Milliseconds 300 }; "+
			"Start-Sleep -Milliseconds 500; if (Test-Path '%s') { Start-Process -FilePath '%s' }",
		cmd.Process.Pid, os.Getpid(), quoted, quoted,
	)
	if err := startDetachedProcess("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script); err != nil {
		return silentManualStartResult(), nil
	}
	return silentRestartResult(), nil
}
