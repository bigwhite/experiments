package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func counter() {
	count := ui.NewSignal(0)

	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Textf("%d", count)
		ui.Button("Add").OnClick(func() {
			count.Update(func(v int) int { return v + 1 })
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Counter",
			Width:   360,
			Height:  260,
			Content: ui.View(counter),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}