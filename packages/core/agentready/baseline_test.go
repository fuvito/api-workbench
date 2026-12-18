package agentready_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

func TestBaselineAcceptsWhatItRecordsAndOnlyThat(t *testing.T) {
	full := analyze(t, "risky.yaml")
	base := agentready.NewBaseline(full)
	kept, fixed := base.Apply(full)
	if len(kept.Findings) != 0 || kept.Accepted != len(full.Findings) || len(fixed) != 0 || !kept.Baselined || kept.Verdict != agentready.Ready {
		t.Fatalf("kept %d, accepted %d, fixed %d, verdict %s", len(kept.Findings), kept.Accepted, len(fixed), kept.Verdict)
	}
	if len(full.Findings) == 0 || full.Accepted != 0 || full.Baselined {
		t.Fatal("the report given must not change")
	}

	// drop one entry: that finding is new again, and nothing else
	base.Findings = base.Findings[1:]
	kept, _ = base.Apply(full)
	if len(kept.Findings) != 1 || kept.Accepted != len(full.Findings)-1 {
		t.Fatalf("kept %d, accepted %d", len(kept.Findings), kept.Accepted)
	}
	n := 0
	for _, o := range kept.Operations {
		n += o.Findings
	}
	if n != 1 {
		t.Fatalf("the operations count %d findings, want 1", n)
	}
}

func TestBaselineReportsEntriesThatNoLongerMatch(t *testing.T) {
	full := analyze(t, "risky.yaml")
	base := agentready.NewBaseline(full)
	base.Findings = append(base.Findings, agentready.BaselineEntry{ID: "CS-AGENT-001", Operation: "GET /gone"})
	_, fixed := base.Apply(full)
	if len(fixed) != 1 || fixed[0].Operation != "GET /gone" {
		t.Fatalf("%+v", fixed)
	}
}

func TestBaselineSurvivesTheOperationMovingInTheFile(t *testing.T) {
	data, _ := os.ReadFile("testdata/risky.yaml")
	moved := append([]byte("# a comment line\n# another\n"), data...)
	spec, err := openapi.ParseBytes(moved, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := agentready.Analyze(spec, moved)
	kept, _ := agentready.NewBaseline(analyze(t, "risky.yaml")).Apply(r)
	if len(kept.Findings) != 0 {
		t.Fatalf("a changed line number brought back %d finding(s)", len(kept.Findings))
	}
}

func TestBaselineFileRoundTripsInBothFormatsAndWritesTheSameBytesTwice(t *testing.T) {
	base := agentready.NewBaseline(analyze(t, "risky.yaml"))
	dir := t.TempDir()
	for _, name := range []string{"b.yaml", "b.json"} {
		path := filepath.Join(dir, "sub", name)
		if err := base.WriteFile(path); err != nil {
			t.Fatal(err)
		}
		first, _ := os.ReadFile(path)
		if err := base.WriteFile(path); err != nil {
			t.Fatal(err)
		}
		second, _ := os.ReadFile(path)
		if string(first) != string(second) {
			t.Errorf("%s: writing twice gives different files", name)
		}
		back, err := agentready.ParseBaseline(first, name)
		if err != nil || len(back.Findings) != len(base.Findings) {
			t.Errorf("%s: %v, %d findings", name, err, len(back.Findings))
		}
		if _, err := os.Stat(path + ".tmp"); err == nil {
			t.Errorf("%s: the temporary file was left", name)
		}
	}
}

func TestBaselineRefusesWhatItDoesNotKnow(t *testing.T) {
	cases := map[string]string{
		"b.yaml": "schemaVersion: \"9\"\nfindings: []\n",
	}
	for name, text := range cases {
		if _, err := agentready.ParseBaseline([]byte(text), name); err == nil || !strings.Contains(err.Error(), "not supported") {
			t.Errorf("a newer version: %v", err)
		}
	}
	if _, err := agentready.ParseBaseline([]byte("schemaVersion: \"1\"\nfindngs: []\n"), "b.yaml"); err == nil {
		t.Error("a misspelled field must be an error")
	}
	if _, err := agentready.ParseBaseline([]byte(`{"schemaVersion":"1","findings":[{"id":"CS-AGENT-001"}]}`), "b.json"); err == nil {
		t.Error("a finding without an operation must be an error")
	}
}
