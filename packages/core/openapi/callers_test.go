package openapi

import (
	"testing"

	"github.com/fuvito/api-workbench/packages/core/checks"
)

func TestEverySpecCheckSaysWhatItMeansForCallers(t *testing.T) {
	spec := map[string]bool{}
	for _, c := range checks.All() {
		if c.Area == checks.AreaSpec {
			spec[c.ID] = true
			if CallerNote(c.ID) == "" {
				t.Errorf("%s has no sentence for callers", c.ID)
			}
		}
	}
	for id := range callerNotes {
		if !spec[id] {
			t.Errorf("%s has a sentence but is not a spec check", id)
		}
	}
}
