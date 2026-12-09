package isqrt

import "testing"

func TestIsqrt(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 1},
		{4, 2},
		{8, 2},
		{9, 3},
		{15, 3},
		{16, 4},
		{17, 4},
		{99, 9},
		{100, 10},
	}
	for _, c := range cases {
		if got := Isqrt(c.n); got != c.want {
			t.Errorf("Isqrt(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

// TestIsqrtProperty checks the postcondition over a dense range. It cannot
// cover every int, which is exactly why the contract is proved in Lean.
func TestIsqrtProperty(t *testing.T) {
	for n := 0; n <= 1_000_000; n++ {
		r := Isqrt(n)
		if r < 0 || r*r > n || (r+1)*(r+1) <= n {
			t.Fatalf("Isqrt(%d) = %d violates the postcondition", n, r)
		}
	}
}
