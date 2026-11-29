// dlopencost 用于测量 purego 在进程启动阶段的一次性成本：
// 动态库加载、符号注册与首次调用。
//
// 必须以 CGO_ENABLED=0 构建运行，否则 libc 已经由动态链接器加载，
// Dlopen 只会命中缓存，测不到冷加载成本。
package main

import (
    "fmt"
    "time"

    "github.com/ebitengine/purego"
)

func main() {
    t0 := time.Now()

    libc, err := purego.Dlopen(
        "libc.so.6",
        purego.RTLD_NOW|purego.RTLD_GLOBAL,
    )
    t1 := time.Now()
    if err != nil {
        panic(err)
    }

    var cAbs func(int32) int32
    purego.RegisterLibFunc(&cAbs, libc, "abs")
    t2 := time.Now()

    r := cAbs(-42)
    t3 := time.Now()

    const n = 1 << 22
    for i := 0; i < n; i++ {
        r = cAbs(int32(-i))
    }
    t4 := time.Now()

    fmt.Printf("Dlopen(libc.so.6):        %v\n", t1.Sub(t0))
    fmt.Printf("RegisterLibFunc(abs):     %v\n", t2.Sub(t1))
    fmt.Printf("first call:               %v (result=%d)\n", t3.Sub(t2), r)
    fmt.Printf("steady state, per call:   %v (%d calls)\n", t4.Sub(t3)/n, n)
}
