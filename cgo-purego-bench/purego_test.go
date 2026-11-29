//go:build !cgo

package main

import (
    "fmt"
    "testing"
    "unsafe"

    "github.com/ebitengine/purego"
)

// absAddr/sumAbsAddr 是原生符号的地址，用于直接走 SyscallN 汇编调用路径，
// 与 RegisterLibFunc 生成的通用调用封装形成对比。
var (
    absAddr    uintptr
    sumAbsAddr uintptr
)

func init() {
    libc, err := purego.Dlopen(
        "libc.so.6",
        purego.RTLD_NOW|purego.RTLD_GLOBAL,
    )
    if err != nil {
        panic(err)
    }

    absAddr, err = purego.Dlsym(libc, "abs")
    if err != nil {
        panic(err)
    }

    sumlib, err := purego.Dlopen(
        "./libsumabs.so",
        purego.RTLD_NOW|purego.RTLD_GLOBAL,
    )
    if err != nil {
        panic(err)
    }

    sumAbsAddr, err = purego.Dlsym(sumlib, "sum_abs")
    if err != nil {
        panic(err)
    }
}

func BenchmarkPuregoSyscallNAbs(b *testing.B) {
    if absAddr == 0 {
        b.Fatal("abs symbol not found")
    }

    var r int32

    for i := 0; i < b.N; i++ {
        r1, _, _ := purego.SyscallN(absAddr, uintptr(uint32(int32(i))))
        r = int32(r1)
    }

    result = r
}

func BenchmarkPuregoSyscallNSumAbs(b *testing.B) {
    if sumAbsAddr == 0 {
        b.Fatal("sum_abs symbol not found")
    }

    for _, n := range batchSizes {
        vals := batchValues(n)

        b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
            var r int32

            for i := 0; i < b.N; i++ {
                r1, _, _ := purego.SyscallN(
                    sumAbsAddr,
                    uintptr(unsafe.Pointer(&vals[0])),
                    uintptr(len(vals)),
                )
                r = int32(r1)
            }

            result = r
        })
    }
}
