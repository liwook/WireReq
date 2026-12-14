package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/appui"
)

func main() {
	mygo.App.WhenReady(func() {
		app := appui.New()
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
