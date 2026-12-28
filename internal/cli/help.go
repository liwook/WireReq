package cli

import (
	"os"
	"strings"
)

// DefaultExePath is the Windows default install path mentioned in the
// embedded agent guide. It is replaced with the running executable's path in
// `help` output so the guide is immediately usable.
const DefaultExePath = `%LOCALAPPDATA%\Programs\WireReq\WireReq.exe`

// PowerShellUTF8Setup makes Windows PowerShell 5.1 decode the CLI's UTF-8
// stdout correctly instead of using the system ANSI code page (GBK).
const PowerShellUTF8Setup = "[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)"

// ExecutablePath returns the path of the running WireReq executable.
func ExecutablePath() string {
	path, err := os.Executable()
	if err != nil {
		return "WireReq"
	}
	return path
}

// AgentRule returns a ready-to-paste rule snippet for external AI agents,
// pre-filled with the local executable path.
func AgentRule(exe string) string {
	return "WireReq CLI: \"" + exe + "\"\n" +
		"无参启动 GUI；带子命令以单行 JSON 输出，不需要图形界面。\n" +
		"可用子命令：list、get <id>、schema <id>、send <id>、help。\n" +
		"运行 help 可查看完整用法、PowerShell 设置与凭据注入约定。\n" +
		"公共选项：--data-dir <dir>、--env <name>、--env-var NAME=VALUE（可重复）、--timeout 10s。\n" +
		"send 支持 HTTP、GraphQL 与 gRPC 请求；WebSocket 请求请在 GUI 中使用。\n" +
		"gRPC 选项：--proto <file>、--proto-path <dir>、--reflection、--plaintext。\n" +
		"PowerShell 5.1 需先设置 UTF-8 输出编码并重定向 stdout（否则中文乱码）：\n" +
		PowerShellUTF8Setup + "\n" +
		".\\WireReq.exe list | Out-String\n" +
		"PowerShell 7 / Bash / macOS / Linux 无需额外设置。"
}

// GuideText adapts the embedded markdown guide to the local executable path.
func GuideText(guide, exe string) string {
	if guide == "" || exe == "" {
		return guide
	}
	return strings.ReplaceAll(guide, DefaultExePath, exe)
}

func cmdHelp(guide, exe string) any {
	return map[string]any{
		"executable": exe,
		"commands":   []string{"list", "get <id>", "schema <id>", "send <id>", "help"},
		"options":    []string{"--data-dir <dir>", "--env <name>", "--env-var NAME=VALUE", "--timeout <duration>", "--proto <file>", "--proto-path <dir>", "--reflection", "--plaintext"},
		"powershell": "In PowerShell 5.1, run " + PowerShellUTF8Setup + " before redirecting stdout (e.g. WireReq.exe list | Out-String) so UTF-8 Chinese is decoded correctly; PowerShell 7, Bash and pipe callers need no setup.",
		"agentRule":  AgentRule(exe),
		"guide":      GuideText(guide, exe),
	}
}
