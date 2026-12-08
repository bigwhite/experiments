package main

import (
	"bufio"
	"context"
	"log"
	"os/exec"

	"github.com/egoist/mygo"
)

// Shell runs commands for the page.
type Shell struct{}

// Tail runs a command and sends the lines it prints.
func (Shell) Tail(
	ctx context.Context,
	command string,
	lines *mygo.Channel[string],
) error {
	cmd := exec.CommandContext(
		ctx,
		"sh",
		"-c",
		command,
	)

	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(out)

	for scanner.Scan() {
		if err := lines.Send(scanner.Text()); err != nil {
			return err // the page stopped listening
		}
	}

	return cmd.Wait()
}

func main() {
	mygo.Bind(Shell{})

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Tail",
			URL:   "/",
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
