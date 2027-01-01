package overview

import (
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
)

// Many checks number their findings 001 to 003; only the first layers mean "not reached".
func TestOnlyTheFirstLayersMakeAnAgentUnreachable(t *testing.T) {
	for _, tt := range []struct {
		step, id string
		want     bool
	}{
		{reach.StepDNS, "CS-MCP-001", true},
		{reach.StepTCP, "CS-REST-002", true},
		{reach.StepTLS, "CS-A2A-003", true},
		{"Schemas", "CS-SCHEMA-001", false},
		{"Identity", "CS-SEC-001", false},
		{"Lifecycle", "CS-LIFE-001", false},
		{"Lifecycle", "CS-LIFE-002", false},
		{"Claims", "CS-DISC-001", false},
		{"Identity", "CS-SEC-003", false},
	} {
		r := &interop.Report{Steps: []interop.Step{{Name: tt.step, CheckID: tt.id, Status: interop.Failed}}}
		if got := unreached(r); got != tt.want {
			t.Errorf("%s %s: unreached %v", tt.step, tt.id, got)
		}
	}
}
