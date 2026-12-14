package main

import (
	"log"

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
		app, err := appui.New(appui.Options{DataDir: dir})
		if err != nil {
			log.Fatal(err)
		}
		mygo.NewWindow(mygo.WindowOptions{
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
