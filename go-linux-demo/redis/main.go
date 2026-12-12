// Command redis is the article's OCI example: pull redis:7-alpine and
// run it as a container inside the Go process, with no Docker daemon.
//
// The article stops at "Redis is ready". This example adds one extra
// step, a PING over the published host port, so the result can be
// verified rather than merely printed.
package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"time"

	linux "github.com/goccy/go-linux"
	"github.com/goccy/go-linux/oci"
)

func main() {
	ctx := context.Background()

	// 拉取 OCI 镜像
	image, err := oci.Pull(
		ctx,
		"redis:7-alpine",
		oci.Options{},
	)
	if err != nil {
		log.Fatal(err)
	}
	defer image.Close()

	// 创建 Linux Machine
	vm, err := linux.New(linux.Config{
		Image: image,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer vm.Close()

	// 启动镜像的默认入口程序
	if err := vm.Entrypoint().Start(ctx); err != nil {
		log.Fatal(err)
	}

	// 等待 Redis 端口就绪
	if err := vm.WaitFor(
		ctx,
		"tcp",
		"127.0.0.1:6379",
	); err != nil {
		log.Fatal(err)
	}

	// 将 Guest 的 Redis 端口发布到 Host
	port, err := vm.Publish(
		"tcp",
		"127.0.0.1:0",
		"127.0.0.1:6379",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Redis is ready at", port.Addr())

	// 文章之外额外做的一步：通过发布的端口发送 PING，确认它真是
	// 一个在运行的 Redis。
	conn, err := net.DialTimeout("tcp", port.Addr().String(), 5*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		log.Fatal(err)
	}
	if _, err := fmt.Fprint(conn, "PING\r\n"); err != nil {
		log.Fatal(err)
	}
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PING -> %s", reply)
}
