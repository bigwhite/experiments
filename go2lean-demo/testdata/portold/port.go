// Package portold has Port.Unstring from Kit before the fix, with the same
// contracts as package port. In case 2 it does not check the first error, so
// ":8080" gives container port 0 and "70000:80" gives 65535, both with a nil
// error. go2lean cannot prove the contract, which is how Lean finds the bug.
//
// The directory is named testdata so that `go tool go2lean check ./...` and
// `go test ./...` skip it. To reproduce the failure, run:
//
//	go tool go2lean check ./testdata/portold
package portold

import (
	"fmt"
	"strconv"
	"strings"
)

// Port is a port to expose.
type Port struct {
	ContainerPort uint16 `json:"containerPort,omitempty"`
	HostPort      uint16 `json:"hostPort,omitempty"`
}

// Unstring reads "container" or "container:host". In the contracts,
// decimal(x) is the value of x as a decimal numeral, or -1 if x is not one.
//
// The limit on len(s) is necessary: strings.Split panics in Go when it gets
// 2^63 parts.
//
//lean:requires p != nil && len(s) < 1000000000000
//lean:ensures p != nil
//lean:ensures (result == nil) == (len(strings.Split(s, ":")) <= 2 && 0 <= decimal(strings.Split(s, ":")[0]) && decimal(strings.Split(s, ":")[0]) <= 65535 && (len(strings.Split(s, ":")) == 2 ==> 0 <= decimal(strings.Split(s, ":")[1]) && decimal(strings.Split(s, ":")[1]) <= 65535))
//lean:ensures result == nil ==> int(p.ContainerPort) == decimal(strings.Split(s, ":")[0])
//lean:ensures result == nil && len(strings.Split(s, ":")) == 1 ==> p.HostPort == p.ContainerPort
//lean:ensures result == nil && len(strings.Split(s, ":")) == 2 ==> int(p.HostPort) == decimal(strings.Split(s, ":")[1])
//lean:ensures len(strings.Split(s, ":")) > 2 ==> result != nil
func (p *Port) Unstring(s string) error {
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
