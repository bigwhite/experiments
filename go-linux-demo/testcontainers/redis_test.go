// Package testcontainers_test verifies the article's claim that a test
// using testcontainers-go needs no Docker daemon when go-linux serves
// the Docker Engine API in the test process itself.
//
// TestMain is the article's snippet with the imports it omitted; the
// test is ordinary testcontainers-go code, unchanged.
package testcontainers_test

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-linux/engine"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

func TestMain(m *testing.M) {
	daemon, err := engine.Listen(
		"127.0.0.1:0",
		engine.Options{},
	)
	if err != nil {
		log.Fatal(err)
	}

	os.Setenv("DOCKER_HOST", daemon.Host())
	os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")

	code := m.Run()

	daemon.Close()
	os.Exit(code)
}

func TestRedisWithTestcontainers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// 普通的 testcontainers-go 代码，没有任何 go-linux 特有的调用。
	redis, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := redis.Terminate(context.Background()); err != nil {
			t.Logf("terminate: %v", err)
		}
	})

	endpoint, err := redis.Endpoint(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("redis container endpoint: %s", endpoint)

	conn, err := net.DialTimeout("tcp", endpoint, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprint(conn, "PING\r\n"); err != nil {
		t.Fatal(err)
	}
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(reply); got != "+PONG" {
		t.Fatalf("PING -> %q, want +PONG", got)
	}
	t.Logf("PING -> %s", strings.TrimSpace(reply))
}