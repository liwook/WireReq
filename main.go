package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var page = s.Of(
	s.Width(s.Fill),
	s.Height(s.Fill),
	s.Align(s.Center),
	s.Justify(s.Center),
	s.Gap(8),
	s.Padding(24),
)

// view is the temporary M0 placeholder. The real workspace layout arrives in M1.
func view() {
	ui.Column().Style(page).Children(func() {
		ui.Text("WireReq").Style(s.FontSize(28), s.FontWeight(s.Bold))
		ui.Text("HTTP / WebSocket API 客户端").Style(s.TextColor(s.Palette.TextMuted))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "WireReq",
			Width:     480,
			Height:    360,
			MinWidth:  320,
			MinHeight: 280,
			StateKey:  "main",
			Content:   ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
