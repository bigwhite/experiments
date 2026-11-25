package main

import (
	"fmt"

	"example.com/cgobinding/mathx"
)

func main() {
	sum := mathx.Add(20, 22)
	mid := mathx.Midpoint(mathx.Point{X: 2, Y: 4}, mathx.Point{X: 8, Y: 10})
	z := mathx.CMul(mathx.Complex{Re: 3, Im: 2}, mathx.Complex{Re: 1, Im: 4})
	fmt.Printf("add=%d mid=(%d,%d) mul=(%.1f+%.1fi) calls=%d\n",
		sum, mid.X, mid.Y, z.Re, z.Im, mathx.CallCount())
}