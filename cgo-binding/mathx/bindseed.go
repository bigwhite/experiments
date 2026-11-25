//go:build ignore

package mathx

// #cgo CFLAGS: -I${SRCDIR}/../native
// #cgo LDFLAGS: -Wl,-rpath,${SRCDIR}/../lib
// #include "mathx.h"
import "C"

import "structs"

//cgo:type Point C.Point
type Point struct {
    _ structs.HostLayout
    X int32
    Y int32
}

//cgo:type Complex C.Complex
type Complex struct {
    _     structs.HostLayout
    Re, Im float64
}

//cgo:var callCount C.CallCount "libmathx.so"
var callCount int32

//cgo:func Add C.Add "libmathx.so"
func Add(a, b int32) int32

//cgo:func Midpoint C.Midpoint "libmathx.so"
func Midpoint(a, b Point) Point

//cgo:func CMul C.CMul "libmathx.so"
func CMul(a, b Complex) Complex
