package agentready_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

func analyze(t *testing.T, file string) *agentready.Report {
	t.Helper()
	data, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := openapi.ParseBytes(data, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	return agentready.Analyze(spec, data)
}

// got is "ID operation where" for each finding, which is what a rule's test asserts.
func got(r *agentready.Report) []string {
	var out []string
	for _, f := range r.Findings {
		out = append(out, f.ID+" "+f.Operation+" | "+f.Where)
	}
	return out
}

func TestFaultySpecGivesExactlyTheExpectedFindings(t *testing.T) {
	r := analyze(t, "faulty.yaml")
	expected := []string{
		"CS-AGENT-001 GET /things | operationId",
		"CS-AGENT-003 GET /things | description",
		"CS-AGENT-004 GET /things | query parameter limit",
		"CS-AGENT-007 GET /things | query parameter limit",
		"CS-AGENT-002 GET /things/{thingId} | summary",
		"CS-AGENT-006 GET /things/{thingId} | query parameter expand",
		"CS-AGENT-005 GET /things/{thingId} | query parameter mode",
		"CS-AGENT-008 GET /things/{thingId} | path parameter thingId",
		"CS-AGENT-010 GET /things | summary",
		"CS-AGENT-010 GET /things/search | summary",
		"CS-AGENT-006 POST /things/search | request body application/json",
		"CS-AGENT-009 POST /deep | request body application/json",
	}
	g := got(r)
	slices.Sort(g)
	slices.Sort(expected)
	if !slices.Equal(g, expected) {
		t.Fatalf("findings differ\n got: %s\nwant: %s", strings.Join(g, "\n      "), strings.Join(expected, "\n      "))
	}
}

func TestEachFindingIsComplete(t *testing.T) {
	for _, f := range analyze(t, "faulty.yaml").Findings {
		if f.Title == "" || f.Why == "" || f.Fix == "" || f.Evidence == "" || f.Operation == "" || f.Line == 0 {
			t.Errorf("incomplete finding: %+v", f)
		}
		if f.Severity != checks.SeverityOf(f.ID) {
			t.Errorf("%s: severity %s, the check data says %s", f.ID, f.Severity, checks.SeverityOf(f.ID))
		}
		if f.Detection == agentready.Heuristic && f.Severity != checks.Note {
			t.Errorf("%s is heuristic and must be a note, not %s", f.ID, f.Severity)
		}
	}
}

func TestCleanSpecIsReady(t *testing.T) {
	r := analyze(t, "clean.yaml")
	if r.Verdict != agentready.Ready || len(r.Findings) != 0 {
		t.Fatalf("verdict %s, findings %v", r.Verdict, got(r))
	}
	if len(r.Operations) != 1 || r.Operations[0].OperationID != "getInvoiceById" {
		t.Fatalf("operations: %+v", r.Operations)
	}
}

func TestVerdictFollowsTheWorstSeverity(t *testing.T) {
	if v := analyze(t, "faulty.yaml").Verdict; v != agentready.NeedsWork {
		t.Fatalf("a spec with warnings: %s", v)
	}
}

func TestOnlyNotesStillCountAsReady(t *testing.T) {
	data := []byte(`openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /a:
    get:
      operationId: getA
      summary: Get A
      description: Returns A so an agent can read it.
      parameters:
        - {name: limit, in: query, description: How many., schema: {type: integer}}
      responses: {"200": {description: ok}}
`)
	spec, err := openapi.ParseBytes(data, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := agentready.Analyze(spec, data)
	if len(r.Findings) != 1 || r.Findings[0].ID != "CS-AGENT-007" || r.Verdict != agentready.Ready {
		t.Fatalf("verdict %s, findings %v", r.Verdict, got(r))
	}
}

func TestAnalyzeIsDeterministic(t *testing.T) {
	a, b := got(analyze(t, "faulty.yaml")), got(analyze(t, "faulty.yaml"))
	if !slices.Equal(a, b) {
		t.Fatal("two runs differ")
	}
}

func TestAnalyzeWithoutTheSpecTextStillWorks(t *testing.T) {
	data, _ := os.ReadFile("testdata/faulty.yaml")
	spec, err := openapi.ParseBytes(data, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := agentready.Analyze(spec, nil)
	if len(r.Findings) == 0 || r.Findings[0].Line != 0 {
		t.Fatalf("%+v", r.Findings)
	}
}
