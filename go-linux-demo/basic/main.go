// Command basic is the first example of the article: start a Linux
// machine inside the Go process and run a command in it.
package main

import (
	"context"
	"fmt"
	"log"

	linux "github.com/goccy/go-linux"
)

func main() {
	ctx := context.Background()

	// 创建一个独立的 Linux Machine
	vm, err := linux.New(linux.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer vm.Close()

	// 执行 Linux 命令
	res, err := vm.Exec(
		ctx,
		"sh",
		"-c",
		"uname -sm && echo hello from go-linux",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print(res.Stdout)
}
