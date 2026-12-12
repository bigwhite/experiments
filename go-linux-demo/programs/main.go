// Command programs completes the article's linux.Program snippet: the
// Go function upper is registered as /usr/bin/upper in the guest, and
// the guest runs it as an ordinary Linux process.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"

	linux "github.com/goccy/go-linux"
)

func main() {
	ctx := context.Background()

	vm, err := linux.New(linux.Config{
		Programs: []linux.Program{
			{
				Path: "/usr/bin/upper",
				Run: func(
					ctx context.Context,
					p *linux.Process,
				) int {
					input, err := io.ReadAll(p.Stdin())
					if err != nil {
						fmt.Fprintln(p.Stderr(), "upper:", err)
						return 1
					}
					if _, err := p.Stdout().Write(bytes.ToUpper(input)); err != nil {
						fmt.Fprintln(p.Stderr(), "upper:", err)
						return 1
					}
					return 0
				},
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer vm.Close()

	// Guest Linux 像调用普通命令一样调用它
	res, err := vm.Exec(ctx, "sh", "-c", "echo hello | upper")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(res.Stdout)

	// 进一步说明 Guest 看到的是普通进程：管道和退出码都有效。
	res, err = vm.Exec(ctx, "sh", "-c", `printf 'abc' | upper; echo; echo "exit=$?"`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(res.Stdout)
}
