package main

import (
	"log"

	"github.com/egoist/mygo"
)

type Greeter struct{}

// Greet returns a greeting.
func (Greeter) Greet(name string) string {
	return "Hello, " + name
}

func main() {
	mygo.Bind(Greeter{})

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Hello",
			URL:   "/",
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
