// Command snapshot completes the article's snapshot section, which
// shows no code: it boots a machine, leaves a file and a running
// background process in it, saves the machine with vm.Snapshot, writes
// the snapshot to a file and reads it back, then restores it twice.
//
// The file written before the snapshot is still there after a restore,
// and the background counter keeps counting: a snapshot holds the
// machine's processes too.
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	linux "github.com/goccy/go-linux"
)

func main() {
	ctx := context.Background()

	vm, err := linux.New(linux.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// 在 Guest 中留下文件状态。
	res, err := vm.Exec(
		ctx,
		"sh",
		"-c",
		"echo hello from before the snapshot > /tmp/state.txt && cat /tmp/state.txt",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(res.Stdout)

	// 再启动一个脱离 Exec 的后台进程，每 50ms 把计数器加一。
	if _, err := vm.Exec(
		ctx,
		"sh",
		"-c",
		"(i=0; while :; do i=$((i+1)); echo $i > /tmp/counter; sleep 0.05; done) &",
	); err != nil {
		log.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)

	before := readCounter(ctx, vm)

	// 保存整台 Machine（其中包括后台计数进程）。
	start := time.Now()
	snap, err := vm.Snapshot(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("snapshot took %v (memory %d MiB)\n",
		time.Since(start), snap.MemoryBytes()>>20)

	// 将快照写入文件，再从文件读回。
	var file bytes.Buffer
	if _, err := snap.WriteTo(&file); err != nil {
		log.Fatal(err)
	}
	fromFile, err := linux.ReadSnapshot(bytes.NewReader(file.Bytes()))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("snapshot file is %d bytes\n", file.Len())

	vm.Close()

	// 从内存中的快照恢复一台新 Machine。
	start = time.Now()
	restored, err := linux.Restore(snap, linux.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer restored.Close()
	fmt.Printf("restore took %v\n", time.Since(start))

	res, err = restored.Exec(ctx, "cat", "/tmp/state.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("after restore: ", res.Stdout)

	// 计数器进程被快照保存了下来，恢复后仍在运行。
	justAfter := readCounter(ctx, restored)
	time.Sleep(300 * time.Millisecond)
	later := readCounter(ctx, restored)
	fmt.Printf("counter: before snapshot=%s, after restore=%s, 300ms later=%s\n",
		before, justAfter, later)

	// 同一份快照文件可以恢复任意多次，每台 Machine 各自继续。
	second, err := linux.Restore(fromFile, linux.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer second.Close()
	res, err = second.Exec(ctx, "cat", "/tmp/state.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("second restore: ", res.Stdout)
}

// readCounter reads the guest's counter file, retrying briefly while
// the background loop has not written it yet.
func readCounter(ctx context.Context, vm *linux.Machine) string {
	for range 50 {
		res, err := vm.Exec(ctx, "cat", "/tmp/counter")
		if err != nil {
			log.Fatal(err)
		}
		if v := strings.TrimSpace(res.Stdout); v != "" {
			return v
		}
		time.Sleep(10 * time.Millisecond)
	}
	return "?"
}
