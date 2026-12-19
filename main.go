package main

import (
	"io"
	"log"
	"log/slog"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/appui"
	"github.com/liwook/WireReq/internal/i18n"
	"github.com/liwook/WireReq/internal/logging"
)

func main() {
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

		logger, closer, err = logging.New(dir)
		if err != nil {
			logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
			logger.Warn("file logger unavailable", "err", err)
		}

		var window *mygo.Window
		app, err := appui.New(appui.Options{
			DataDir: dir,
			Logger:  logger,
			SaveFile: func(suggestedName string, data []byte) (string, error) {
				path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
					Parent:      window,
					Title:       i18n.S("保存文件"),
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
			Title:     "WireReq",
			Width:     1280,
			Height:    800,
			MinWidth:  1024,
			MinHeight: 680,
			StateKey:  "main-v2",
			Content:   ui.View(app.View),
		})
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
