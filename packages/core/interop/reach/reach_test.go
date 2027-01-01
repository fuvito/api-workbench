package reach_test

import (
	"context"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
)

// One rule for every protocol: without TLS is a warning, unless nothing leaves this computer.
func TestWithoutTLS(t *testing.T) {
	for host, want := range map[string]interop.Status{
		"127.0.0.1": interop.NotApplicable, "localhost": interop.NotApplicable, "::1": interop.NotApplicable,
		"192.0.2.1": interop.Warned, "agent.example.com": interop.Warned,
	} {
		var got interop.Step
		reach.Target{Ctx: context.Background(), Host: host, Prefix: "CS-MCP",
			Add: func(s interop.Step, _ time.Time) { got = s }}.Handshake(nil)
		if got.Status != want || got.CheckID != "CS-MCP-007" {
			t.Errorf("%s: %s %s", host, got.Status, got.CheckID)
		}
	}
}
