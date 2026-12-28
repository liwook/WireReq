// Package cli provides the headless command-line entry point for WireReq.
// It has no dependency on MyGo or any UI package: requests are loaded from
// the workspace store, resolved with explicit values, and sent via httpengine.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type result struct {
	OK      bool   `json:"ok"`
	Command string `json:"command"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

type options struct {
	dataDir        string
	env            string
	envVars        map[string]string
	timeout        time.Duration
	targetID       string
	grpcProtos     []string
	grpcProtoDirs  []string
	grpcReflection bool
	grpcPlaintext  bool
}

var errUsage = errors.New("cli: invalid arguments")

// Run executes args (without the program name) and writes exactly one line of
// JSON to stdout, including on failure. It returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return RunWithGuide(args, stdout, stderr, "")
}

// RunWithGuide is Run with the embedded markdown agent guide, which the help
// command returns alongside the machine-specific usage details.
func RunWithGuide(args []string, stdout, stderr io.Writer, guide string) int {
	_ = stderr // errors are reported on stdout as JSON so PowerShell GUI-subsystem callers can see them
	command := ""
	if len(args) > 0 {
		command = args[0]
	}
	write := func(res result) int {
		// Raw UTF-8 JSON keeps Chinese readable; PowerShell 5.1 callers set
		// [Console]::OutputEncoding (see AgentRule / help) before redirecting stdout.
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(res); err != nil {
			return 2
		}
		if res.OK {
			return 0
		}
		return 1
	}

	if command == "help" {
		return write(result{OK: true, Command: command, Data: cmdHelp(guide, ExecutablePath())})
	}

	if command != "list" && command != "get" && command != "schema" && command != "send" {
		return write(result{
			Command: command,
			Error:   "usage: wirereq <list|get|schema|send|help> [id] [--data-dir DIR] [--env NAME] [--env-var NAME=VALUE] [--timeout DURATION] [--proto FILE] [--proto-path DIR] [--reflection] [--plaintext]",
		})
	}

	opts, err := parseArgs(args[1:])
	if err != nil {
		return write(result{Command: command, Error: err.Error()})
	}
	if command != "list" && opts.targetID == "" {
		return write(result{Command: command, Error: "missing request id"})
	}
	if command == "list" && opts.targetID != "" {
		return write(result{Command: command, Error: "list takes no request id"})
	}

	var data any
	switch command {
	case "list":
		data, err = cmdList(opts)
	case "get":
		data, err = cmdGet(opts)
	case "schema":
		data, err = cmdSchema(opts)
	case "send":
		data, err = cmdSend(opts)
	}
	if err != nil {
		return write(result{Command: command, Error: redact(err.Error(), opts.envVars)})
	}
	return write(result{OK: true, Command: command, Data: data})
}

func parseArgs(args []string) (options, error) {
	opts := options{envVars: map[string]string{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--data-dir":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%w: --data-dir needs a value", errUsage)
			}
			i++
			opts.dataDir = args[i]
		case strings.HasPrefix(arg, "--data-dir="):
			opts.dataDir = strings.TrimPrefix(arg, "--data-dir=")
		case arg == "--env":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%w: --env needs a value", errUsage)
			}
			i++
			opts.env = args[i]
		case strings.HasPrefix(arg, "--env="):
			opts.env = strings.TrimPrefix(arg, "--env=")
		case arg == "--env-var":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%w: --env-var needs NAME=VALUE", errUsage)
			}
			i++
			if err := setEnvVar(opts.envVars, args[i]); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "--env-var="):
			if err := setEnvVar(opts.envVars, strings.TrimPrefix(arg, "--env-var=")); err != nil {
				return opts, err
			}
		case arg == "--timeout":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%w: --timeout needs a duration", errUsage)
			}
			i++
			if err := setTimeout(&opts, args[i]); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "--timeout="):
			if err := setTimeout(&opts, strings.TrimPrefix(arg, "--timeout=")); err != nil {
				return opts, err
			}
		case arg == "--proto":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%w: --proto needs a file path", errUsage)
			}
			i++
			opts.grpcProtos = append(opts.grpcProtos, args[i])
		case strings.HasPrefix(arg, "--proto="):
			opts.grpcProtos = append(opts.grpcProtos, strings.TrimPrefix(arg, "--proto="))
		case arg == "--proto-path":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%w: --proto-path needs a directory", errUsage)
			}
			i++
			opts.grpcProtoDirs = append(opts.grpcProtoDirs, args[i])
		case strings.HasPrefix(arg, "--proto-path="):
			opts.grpcProtoDirs = append(opts.grpcProtoDirs, strings.TrimPrefix(arg, "--proto-path="))
		case arg == "--reflection":
			opts.grpcReflection = true
		case arg == "--plaintext":
			opts.grpcPlaintext = true
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("%w: unknown flag %q", errUsage, arg)
		default:
			if opts.targetID != "" {
				return opts, fmt.Errorf("%w: unexpected argument %q", errUsage, arg)
			}
			opts.targetID = arg
		}
	}
	return opts, nil
}

func setEnvVar(values map[string]string, raw string) error {
	name, value, ok := strings.Cut(raw, "=")
	name = strings.TrimSpace(name)
	if !ok || name == "" {
		return fmt.Errorf("%w: --env-var needs NAME=VALUE", errUsage)
	}
	values[name] = value
	return nil
}

func setTimeout(opts *options, raw string) error {
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return fmt.Errorf("%w: invalid --timeout %q (use e.g. 10s)", errUsage, raw)
	}
	opts.timeout = d
	return nil
}

// defaultDataDir mirrors mygo.App.Path(mygo.PathUserData) without importing
// MyGo: os.UserConfigDir() joined with the application name from mygo.json.
func defaultDataDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cli: resolve user config dir: %w", err)
	}
	return filepath.Join(dir, "WireReq"), nil
}

func redact(text string, values map[string]string) string {
	for name, value := range values {
		if len(value) >= 3 && strings.Contains(text, value) {
			text = strings.ReplaceAll(text, value, "[REDACTED:"+name+"]")
		}
	}
	return text
}
