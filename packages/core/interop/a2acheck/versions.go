package a2acheck

import (
	"slices"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// versions reads what the card declares.
func (r *run) versions(c *agentCard) {
	var declared []string
	add := func(v string) {
		if v = interop.Clean(r.hide(v)); !slices.Contains(declared, v) {
			declared = append(declared, v)
		}
	}
	if c.old {
		if c.ProtocolVersion != "" {
			add(c.ProtocolVersion)
		} else {
			add("0.3 or earlier")
		}
	}
	for _, i := range c.SupportedInterfaces {
		if i.ProtocolVersion != "" {
			add(i.ProtocolVersion)
		} else {
			add("1.0")
		}
	}
	v := &interop.Versions{Spoken: declared, Declared: true}
	one := slices.ContainsFunc(declared, func(s string) bool { return strings.HasPrefix(s, "1.") })
	switch other := slices.ContainsFunc(declared, func(s string) bool { return !strings.HasPrefix(s, "1.") }); {
	case one && !other:
		v.Note = "Clients of 0.3 and earlier cannot use it."
	case other && !one:
		v.Note = "Clients that speak only 1.0 cannot use it."
	}
	r.report.Versions = v
}
