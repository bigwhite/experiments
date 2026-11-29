//go:build cgo

package main

/*
#include <stdint.h>
#include <stdlib.h>

// sum_abs 由包目录下的 sumabs.c 提供，cgo 会自动编译该文件。
extern int32_t sum_abs(const int32_t *values, size_t n);
*/
import "C"

import "unsafe"

func nativeAbs(v int32) int32 {
    return int32(C.abs(C.int(v)))
}

func nativeSumAbs(vals []int32) int32 {
    if len(vals) == 0 {
        return 0
    }
    return int32(C.sum_abs(
        (*C.int32_t)(unsafe.Pointer(&vals[0])),
        C.size_t(len(vals)),
    ))
}

func nativeMalloc(size int) unsafe.Pointer {
    return C.malloc(C.size_t(size))
}

func nativeFree(p unsafe.Pointer) {
    C.free(p)
}
