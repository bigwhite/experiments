// Package isqrt computes integer square roots.
package isqrt

// Isqrt returns the integer square root of n: the largest r where r*r <= n.
//
//lean:requires n >= 0
//lean:ensures  result >= 0 && result*result <= n && n < (result+1)*(result+1)
func Isqrt(n int) int {
	r := 0
	//lean:invariant 0 <= r && r*r <= n
	//lean:decreases n - r
	for r+1 <= n/(r+1) {
		r++
	}
	return r
}
