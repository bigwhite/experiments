//go:build !cgo

package main

import (
    "unsafe"

    "github.com/ebitengine/purego"
)

var (
    cAbs    func(int32) int32
    cSumAbs func(uintptr, uint64) int32
    cMalloc func(size uint64) unsafe.Pointer
    cFree   func(ptr unsafe.Pointer)
)

func init() {
    libc, err := purego.Dlopen(
        "libc.so.6",
        purego.RTLD_NOW|purego.RTLD_GLOBAL,
    )
    if err != nil {
        panic(err)
    }

    purego.RegisterLibFunc(
        &cAbs,
        libc,
        "abs",
    )

    purego.RegisterLibFunc(
        &cMalloc,
        libc,
        "malloc",
    )

    purego.RegisterLibFunc(
        &cFree,
        libc,
        "free",
    )

    sumlib, err := purego.Dlopen(
        "./libsumabs.so",
        purego.RTLD_NOW|purego.RTLD_GLOBAL,
    )
    if err != nil {
        panic(err)
    }

    purego.RegisterLibFunc(
        &cSumAbs,
        sumlib,
        "sum_abs",
    )
}

func nativeAbs(v int32) int32 {
    return cAbs(v)
}

func nativeSumAbs(vals []int32) int32 {
    if len(vals) == 0 {
        return 0
    }
    return cSumAbs(
        uintptr(unsafe.Pointer(&vals[0])),
        uint64(len(vals)),
    )
}

func nativeMalloc(size int) unsafe.Pointer {
    return cMalloc(uint64(size))
}

func nativeFree(p unsafe.Pointer) {
    cFree(p)
}
