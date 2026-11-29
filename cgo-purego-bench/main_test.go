package main

import (
    "fmt"
    "os"
    "runtime"
    "strings"
    "testing"
)

var result int32

func BenchmarkDirectGo(b *testing.B) {
    var r int32

    for i := 0; i < b.N; i++ {
        r = goAbs(int32(i))
    }

    result = r
}

func BenchmarkNativeAbs(b *testing.B) {
    var r int32

    for i := 0; i < b.N; i++ {
        r = nativeAbs(int32(i))
    }

    result = r
}

var batchSizes = []int{1, 16, 256, 4096}

func batchValues(n int) []int32 {
    vals := make([]int32, n)
    for i := range vals {
        vals[i] = int32(i%101) - 50
    }
    return vals
}

func BenchmarkGoSumAbs(b *testing.B) {
    for _, n := range batchSizes {
        vals := batchValues(n)

        b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
            var r int32

            for i := 0; i < b.N; i++ {
                r = goSumAbs(vals)
            }

            result = r
        })
    }
}

func BenchmarkNativeSumAbs(b *testing.B) {
    for _, n := range batchSizes {
        vals := batchValues(n)

        b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
            var r int32

            for i := 0; i < b.N; i++ {
                r = nativeSumAbs(vals)
            }

            result = r
        })
    }
}

// TestNativeMemLifecycle 观察「C 分配内存 -> Go 使用 -> C 释放」循环中
// Go 堆与进程 RSS 的变化：原生内存不经过 Go GC，两套内存需要分别观测。
func TestNativeMemLifecycle(t *testing.T) {
    const (
        rounds   = 10
        perRound = 200_000
        bufSize  = 256
    )

    rssKB := func() int64 {
        data, err := os.ReadFile("/proc/self/status")
        if err != nil {
            t.Fatal(err)
        }
        for _, line := range strings.Split(string(data), "\n") {
            var kb int64
            if n, _ := fmt.Sscanf(line, "VmRSS: %d kB", &kb); n == 1 {
                return kb
            }
        }
        return -1
    }

    var ms runtime.MemStats
    runtime.ReadMemStats(&ms)
    t.Logf("round  0: HeapAlloc=%d KB NumGC=%d VmRSS=%d KB",
        ms.HeapAlloc/1024, ms.NumGC, rssKB())

    for r := 1; r <= rounds; r++ {
        for i := 0; i < perRound; i++ {
            p := nativeMalloc(bufSize)
            if p == nil {
                t.Fatal("nativeMalloc returned nil")
            }

            // Go 直接写入 C 分配的内存
            *(*int32)(p) = int32(i)
            if *(*int32)(p) != int32(i) {
                t.Fatal("write through native pointer failed")
            }

            nativeFree(p)
        }

        runtime.ReadMemStats(&ms)
        t.Logf("round %2d: HeapAlloc=%d KB NumGC=%d VmRSS=%d KB",
            r, ms.HeapAlloc/1024, ms.NumGC, rssKB())
    }
}
