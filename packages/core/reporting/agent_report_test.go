package reporting

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

func riskyReport(t *testing.T) *agentready.Report {
	t.Helper()
	data, err := os.ReadFile("../agentready/testdata/risky.yaml")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := openapi.ParseBytes(data, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	return agentready.Analyze(spec, data)
}

func TestAgentSARIFIsValidAndHasOneResultPerFinding(t *testing.T) {
	r := riskyReport(t)
	out, err := AgentSARIF(r, "specs/risky.yaml", "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	var log struct {
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Rules []struct{ ID string } `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID    string `json:"ruleId"`
				Level     string `json:"level"`
				Locations []struct {
					Physical struct {
						Artifact struct{ URI string } `json:"artifactLocation"`
						Region   struct{ StartLine int }
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(out, &log); err != nil || log.Version != "2.1.0" || len(log.Runs) != 1 {
		t.Fatalf("%v\n%s", err, out)
	}
	run := log.Runs[0]
	if len(run.Results) != len(r.Findings) {
		t.Fatalf("%d results for %d findings", len(run.Results), len(r.Findings))
	}
	ids := map[string]bool{}
	for i, rule := range run.Tool.Driver.Rules {
		if ids[rule.ID] || (i > 0 && run.Tool.Driver.Rules[i-1].ID > rule.ID) {
			t.Fatalf("rules are not unique and sorted: %v", run.Tool.Driver.Rules)
		}
		ids[rule.ID] = true
	}
	levels := map[string]string{}
	for _, res := range run.Results {
		levels[res.RuleID] = res.Level
		if !ids[res.RuleID] || len(res.Locations) != 1 || res.Locations[0].Physical.Artifact.URI != "specs/risky.yaml" || res.Locations[0].Physical.Region.StartLine == 0 {
			t.Fatalf("result %+v", res)
		}
	}
	if levels["CS-AGENT-015"] != "error" || levels["CS-AGENT-018"] != "warning" || levels["CS-AGENT-013"] != "note" {
		t.Fatalf("levels %v", levels)
	}
}

func TestAgentSARIFWithoutAFileHasNoLocations(t *testing.T) {
	out, _ := AgentSARIF(riskyReport(t), "", "")
	if strings.Contains(string(out), "locations") {
		t.Fatal("a spec outside the repository has no location to point at")
	}
}

func TestAgentGitHubUsesLevelsFileAndLine(t *testing.T) {
	out := AgentGitHub(riskyReport(t), "api/risky.yaml")
	for _, want := range []string{"::error file=api/risky.yaml,line=32,title=CS-AGENT-015 POST /notes::", "::warning file=", "::notice file=", "::notice title=Agent Readiness%3A not ready::"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(AgentGitHub(riskyReport(t), ""), "file=") {
		t.Error("with no file there must be no file= property")
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if !strings.HasPrefix(line, "::") {
			t.Errorf("a line that is not a workflow command: %q", line)
		}
	}
}

func TestAgentJUnitFailsOperationsWithAFailureOnly(t *testing.T) {
	r := riskyReport(t)
	out, err := AgentJUnit(r)
	if err != nil {
		t.Fatal(err)
	}
	var suites jUnitTestSuites
	if err := xml.Unmarshal(out, &suites); err != nil {
		t.Fatal(err)
	}
	if suites.Tests != len(r.Operations) || suites.Failures != 3 {
		t.Fatalf("tests %d, failures %d", suites.Tests, suites.Failures)
	}
	for _, c := range suites.TestSuites[0].Cases {
		if (c.Failure != nil) != map[string]bool{"POST /notes": true, "GET /notes/export": true, "DELETE /notes/{noteId}": true}[c.Name] {
			t.Errorf("%s: failure %v", c.Name, c.Failure)
		}
	}
}

func TestAgentHTMLAndMarkdownCarryTheVerdictFindingsAndSafetyClasses(t *testing.T) {
	r := riskyReport(t)
	html, err := AgentHTML("risky.yaml", r)
	if err != nil {
		t.Fatal(err)
	}
	md := string(AgentMarkdown("risky.yaml", r))
	for name, text := range map[string]string{"html": string(html), "markdown": md} {
		for _, want := range []string{"NOT READY", "CS-AGENT-015", "POST /notes", "A person should confirm before an agent may call", "no server was tested"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: missing %q", name, want)
			}
		}
	}
}

func TestAgentReportsSayThatTheVerdictIsForNewFindingsWithABaseline(t *testing.T) {
	full := riskyReport(t)
	kept, _ := agentready.NewBaseline(full).Apply(full)
	if !strings.Contains(AgentVerdictLine(kept), "new findings only") || !strings.Contains(AgentSummary(kept), "accepted by the baseline") {
		t.Fatalf("%q / %q", AgentVerdictLine(kept), AgentSummary(kept))
	}
	if strings.Contains(AgentVerdictLine(full), "new findings only") {
		t.Fatal("no baseline, no such note")
	}
}

func TestAgentEvidenceIsRedacted(t *testing.T) {
	r := &agentready.Report{Verdict: agentready.NeedsWork, Operations: []agentready.Operation{{Operation: "GET /a"}},
		Findings: []agentready.Finding{{ID: "CS-AGENT-001", Title: "T", Operation: "GET /a", Where: "x", Evidence: "server https://user:abcdef1234567890@host.example/x", Why: "w", Fix: "f", Severity: "warning", Dimension: agentready.Discoverability}}}
	out, _ := AgentSARIF(r, "", "")
	md := string(AgentMarkdown("s", r)) + AgentGitHub(r, "") + string(out)
	if strings.Contains(md, "abcdef1234567890") {
		t.Fatalf("a credential reached a report:\n%s", md)
	}
}
