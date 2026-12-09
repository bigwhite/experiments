// Package port parses port strings such as "8080" and "8080:80".
//
// The code is a copy of Kit's Port.Unstring with //lean: contracts. The
// contracts state what a port string means; go2lean checks them in Lean.
package port

import (
	"fmt"
	"strconv"
	"strings"
)

// Port is a port to expose.
type Port struct {
	// ContainerPort is the container port to expose.
	ContainerPort uint16 `json:"containerPort,omitempty"`
	// HostPort is the host port that routes to the container port.
	HostPort uint16 `json:"hostPort,omitempty"`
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
		// Check the first error before parsing the second part. Without
		// this, a new err variable hides the first one.
		if err != nil {
			return err
		}
		hostPort, err := strconv.ParseUint(parts[1], 10, 16)
		p.HostPort = uint16(hostPort)
		return err
	default:
		return fmt.Errorf("invalid port string %q", s)
	}
}

// Parse calls Unstring on a new Port, so that go2lean run-diff, which does
// not make pointers, can run it.
//
//lean:requires len(s) < 1000000000000
//lean:ensures result1 == nil && len(strings.Split(s, ":")) == 1 ==> result0.HostPort == result0.ContainerPort
func Parse(s string) (Port, error) {
	p := &Port{}
	err := p.Unstring(s)
	return *p, err
}
