package main

import (
	_ "embed"
	"io"
	"log"
	"log/slog"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/appui"
	"github.com/liwook/WireReq/internal/cli"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/logging"
	"github.com/liwook/WireReq/locales"
)

//go:embed resources/icon.png
var appIconPNG []byte

//go:embed docs/agent-cli.md
var agentGuide string

func configureWindowClose(window *mygo.Window, mode string) {
	if mode != "ask" && mode != "tray" {
		return
	}
	window.OnClose(func(e *mygo.CloseEvent) {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:        window,
			Title:         locales.Msg0488(),
			Message:       locales.Msg0489(),
			Buttons:       []string{locales.Msg0018(), locales.Msg0464()},
			DefaultButton: 1,
			CancelButton:  0,
		})
		if err != nil || result.Button != 1 {
			e.PreventDefault()
		}
	})
}

// shouldRunCLI distinguishes headless CLI invocations from GUI startup flags.
// MyGo's updater relaunches the app with "--updated" (and startup can add
// "--mygo-opened-at-login"); those must reach mygo.App.Run, not the CLI.
func shouldRunCLI(args []string) bool {
	return len(args) > 1 && !strings.HasPrefix(args[1], "-")
}

func main() {
	if shouldRunCLI(os.Args) {
		os.Exit(cli.RunWithGuide(os.Args[1:], os.Stdout, os.Stderr, agentGuide))
	}

	var (
		logger *slog.Logger
		closer io.Closer
	)

	mygo.App.WhenReady(func() {
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatal(err)
		}

		appui.EnableThemeApply()
		mygo.Theme.SetSource(appui.InitialThemeSource(dir))
		mygo.App.SetLanguages("zh-Hans", "en")
		i18n.SetLanguage(i18n.ParseLanguage(string(appui.InitialLanguage(dir))))

		logger, closer, err = logging.New(dir)
		if err != nil {
			logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
			logger.Warn("file logger unavailable", "err", err)
		}

		var window *mygo.Window
		closeMode := appui.InitialOnWindowClose(dir)
		app, err := appui.New(appui.Options{
			DataDir:    dir,
			Logger:     logger,
			AppIcon:    appIconPNG,
			Executable: cli.ExecutablePath(),
			SaveFile: func(suggestedName string, data []byte) (string, error) {
				path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
					Parent:      window,
					Title:       locales.Msg0001(),
					DefaultPath: suggestedName,
				})
				if err != nil || path == "" {
					return path, err
				}
				if err := os.WriteFile(path, data, 0o600); err != nil {
					return "", err
				}
				return path, nil
			},
		})
		if err != nil {
			logger.Error("create app failed", "err", err)
			if closer != nil {
				_ = closer.Close()
			}
			log.Fatal(err)
		}
		window = mygo.NewWindow(mygo.WindowOptions{
			Title:        "WireReq",
			Width:        1280,
			Height:       800,
			MinWidth:     1024,
			MinHeight:    680,
			StateKey:     "main-v2",
			Frameless:    true,
			CornerRadius: 10,
			Content:      ui.View(app.View),
		})
		app.SetWindowControls(appui.WindowControls{
			Minimize:       window.Minimize,
			ToggleMaximize: window.ToggleMaximize,
			Close:          window.Close,
			IsMaximized:    window.IsMaximized,
			OnMaximize: func(fn func()) {
				window.OnMaximize(fn)
			},
			OnUnmaximize: func(fn func()) {
				window.OnUnmaximize(fn)
			},
		})
		configureWindowClose(window, closeMode)
	})

	if err := mygo.App.Run(); err != nil {
		if logger != nil {
			logger.Error("app run failed", "err", err)
		}
		if closer != nil {
			_ = closer.Close()
		}
		log.Fatal(err)
	}
	if closer != nil {
		_ = closer.Close()
	}
}
