package port

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

// decimal gives the value of s as a decimal numeral, or -1. It is the Go
// version of the decimal(s) that the contracts use.
func decimal(s string) int64 {
	if s == "" {
		return -1
	}
	var n int64
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return -1
		}
		if n < 1<<58 {
			n = n*10 + int64(s[i]-'0')
		} else {
			n = 1 << 62
		}
	}
	return n
}

// violations runs unstring on s and gives the //lean:ensures conditions of
// Unstring that the result does not satisfy.
func violations(s string, unstring func(*Port, string) error) []string {
	p := &Port{ContainerPort: 1, HostPort: 2}
	err := unstring(p, s)
	parts := strings.Split(s, ":")
	ok := func(x string) bool { d := decimal(x); return 0 <= d && d <= 65535 }
	var bad []string
	if want := len(parts) <= 2 && ok(parts[0]) && (len(parts) != 2 || ok(parts[1])); (err == nil) != want {
		bad = append(bad, fmt.Sprintf("err = %v, but the error must be nil: %v", err, want))
	}
	if err == nil && int64(p.ContainerPort) != decimal(parts[0]) {
		bad = append(bad, fmt.Sprintf("ContainerPort = %d, want %d", p.ContainerPort, decimal(parts[0])))
	}
	if err == nil && len(parts) == 1 && p.HostPort != p.ContainerPort {
		bad = append(bad, "HostPort != ContainerPort")
	}
	if err == nil && len(parts) == 2 && int64(p.HostPort) != decimal(parts[1]) {
		bad = append(bad, fmt.Sprintf("HostPort = %d, want %d", p.HostPort, decimal(parts[1])))
	}
	if len(parts) > 2 && err == nil {
		bad = append(bad, "err = nil for more than two parts")
	}
	return bad
}

var edgeInputs = []string{
	"", "0", "80", "8080", "65535", "65536", "70000", "080", "+80", "-1",
	" 80", "80 ", "8080:80", "80:8080", ":8080", "8080:", ":", "70000:80",
	"80:70000", "1:2:3", "a:b", "0x50", "１", "18446744073709551616",
	"1:18446744073709551616",
}

// inputs gives the edge inputs and random inputs.
func inputs() []string {
	in := append([]string{}, edgeInputs...)
	rng := rand.New(rand.NewSource(1))
	alphabet := []string{"0", "1", "5", "6", "9", ":", "a", "-", "65535", "65536"}
	for i := 0; i < 10000; i++ {
		var b strings.Builder
		for n := rng.Intn(6); n > 0; n-- {
			b.WriteString(alphabet[rng.Intn(len(alphabet))])
		}
		in = append(in, b.String())
	}
	return in
}

// TestUnstring checks the contracts of Unstring with the real strings and
// strconv packages. It tests what the contracts say about Go; the Lean proof
// covers every input.
func TestUnstring(t *testing.T) {
	for _, s := range inputs() {
		for _, v := range violations(s, (*Port).Unstring) {
			t.Errorf("Unstring(%q): %s", s, v)
		}
	}
	for s, want := range map[string]Port{
		"80":      {80, 80},
		"8080:80": {8080, 80},
		"0:65535": {0, 65535},
	} {
		var p Port
		if err := p.Unstring(s); err != nil || p != want {
			t.Errorf("Unstring(%q) = %v, %v; want %v", s, p, err, want)
		}
	}
	if p, err := Parse("1:2"); err != nil || p != (Port{1, 2}) {
		t.Errorf("Parse(\"1:2\") = %v, %v", p, err)
	}
}

// unstringOld is Unstring before the fix in Kit: in case 2 it did not check
// the first error. See the article: Lean found this bug.
func (p *Port) unstringOld(s string) error {
	parts := strings.Split(s, ":")

	containerPort, err := strconv.ParseUint(parts[0], 10, 16)
	p.ContainerPort = uint16(containerPort)

	switch len(parts) {
	case 1:
		p.HostPort = p.ContainerPort
		return err
	case 2:
		hostPort, err := strconv.ParseUint(parts[1], 10, 16)
		p.HostPort = uint16(hostPort)
		return err
	default:
		return fmt.Errorf("invalid port string %q", s)
	}
}

// TestOldUnstringBreaksContract is the regression test of the bug: the old
// code does not satisfy the contract. ":8080" gives container port 0, and
// "70000:80" gives 65535, both with a nil error.
func TestOldUnstringBreaksContract(t *testing.T) {
	for _, s := range []string{":8080", "70000:80"} {
		if len(violations(s, (*Port).unstringOld)) == 0 {
			t.Errorf("the old Unstring(%q) satisfies the contract; it must not", s)
		}
	}
}
