package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/appui"
)

func main() {
	mygo.App.WhenReady(func() {
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatal(err)
		}
		var window *mygo.Window
		app, err := appui.New(appui.Options{
			DataDir: dir,
			SaveFile: func(suggestedName string, data []byte) (string, error) {
				path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
					Parent:      window,
					Title:       "保存响应",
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
			log.Fatal(err)
		}
		window = mygo.NewWindow(mygo.WindowOptions{
			Title:     "WireReq",
			Width:     1440,
			Height:    900,
			MinWidth:  1120,
			MinHeight: 720,
			StateKey:  "main",
			Content:   ui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
