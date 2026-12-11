package kv

import (
	"fmt"
	"testing"

	"github.com/prince776/go-dst-kit/dst"
	"github.com/prince776/go-dst-kit/dsttest"
)

const (
	clients = 3
	writes  = 5
)

func TestStore(t *testing.T) {
	dsttest.Run(
		t,
		dsttest.Options{
			Seeds: 100,
		},
		func(h *dsttest.Harness) {

			// 记录每个版本号被返回的次数
			returned := make(map[int]int)

			// 创建一个模拟主机
			h.Host("kv", func(w *dst.World) {

				s := NewStore(w)

				var wg dst.WaitGroup

				// 启动三个并发客户端
				for c := range clients {
					wg.Add(1)

					w.Go(func() {
						defer wg.Done()

						for i := range writes {
							version := s.Put(
								"x",
								fmt.Sprintf(
									"client %d, write %d",
									c, i,
								),
							)

							returned[version]++
						}
					})
				}

				wg.Wait()
			})

			// 整个工作负载结束后检查结果
			h.Final(
				"every write got a version of its own",
				func(*dst.World) error {

					for v := 1; v <= clients*writes; v++ {
						if returned[v] != 1 {
							return fmt.Errorf(
								"version %d was returned %d times",
								v, returned[v],
							)
						}
					}

					return nil
				},
			)
		},
	)
}
