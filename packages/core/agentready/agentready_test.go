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
		"CS-AGENT-003 GET /things/search | description",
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

// What the first real specs (Stripe, Twilio, the Petstore) showed: rules that fired on things that
// are fine. Each case is a spec the rule must leave alone, and one it must still catch.
func findingsOf(t *testing.T, paths string) []string {
	t.Helper()
	data := []byte("openapi: 3.0.3\ninfo: {title: T, version: \"1\"}\npaths:\n" + paths)
	spec, err := openapi.ParseBytes(data, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	return got(agentready.Analyze(spec, data))
}

const opHead = `      operationId: getThing
      summary: Get a thing
      description: Returns one thing so an agent can read it. Changes nothing.
`

func TestAClosedEmptyBodyIsNotFreeForm(t *testing.T) {
	closed := findingsOf(t, "  /a:\n    post:\n"+opHead+`      requestBody:
        content:
          application/x-www-form-urlencoded:
            schema: {type: object, additionalProperties: false}
      responses: {"200": {description: ok}}
`)
	if len(closed) != 0 {
		t.Errorf("an object that allows no property takes no input: %v", closed)
	}
	open := findingsOf(t, "  /a:\n    post:\n"+opHead+`      requestBody:
        content:
          application/json:
            schema: {type: object}
      responses: {"200": {description: ok}}
`)
	if len(open) != 1 || !strings.HasPrefix(open[0], "CS-AGENT-006") {
		t.Errorf("an object with no properties must still be flagged: %v", open)
	}
}

func TestALimitStatedInTheDescriptionIsNotReportedAgain(t *testing.T) {
	param := func(desc string) []string {
		return findingsOf(t, "  /a:\n    get:\n"+opHead+"      parameters:\n        - {name: limit, in: query, description: \""+desc+"\", schema: {type: integer}}\n      responses: {\"200\": {description: ok}}\n")
	}
	if f := param("A limit between 1 and 100."); len(f) != 0 {
		t.Errorf("%v", f)
	}
	if f := param("How many to return."); len(f) != 1 || !strings.HasPrefix(f[0], "CS-AGENT-007") {
		t.Errorf("%v", f)
	}
}

func TestAPathParameterWithoutADescriptionIsOnlyANote(t *testing.T) {
	f := findingsOf(t, "  /a/{id}:\n    get:\n"+opHead+"      parameters:\n        - {name: id, in: path, required: true, schema: {type: string, format: uuid}}\n      responses: {\"200\": {description: ok}}\n")
	if len(f) != 1 || !strings.HasPrefix(f[0], "CS-AGENT-011") {
		t.Errorf("%v", f)
	}
}

func TestOperationsWithDifferentDescriptionsAreNotAlike(t *testing.T) {
	two := func(descB string) []string {
		return findingsOf(t, "  /a:\n    get:\n      operationId: getA\n      summary: Get one\n      description: Gets a record from the first store.\n      responses: {\"200\": {description: ok}}\n"+
			"  /b:\n    get:\n      operationId: getB\n      summary: Get one\n      description: "+descB+"\n      responses: {\"200\": {description: ok}}\n")
	}
	if f := two("Gets a record from the archive, which is slower."); len(f) != 0 {
		t.Errorf("%v", f)
	}
	if f := two("Gets a record from the first store."); len(f) != 2 {
		t.Errorf("same summary and description: %v", f)
	}
}

func TestInputNestedFiveLevelsIsNotFlagged(t *testing.T) {
	level := func(n int) string {
		body := "{type: string}"
		for i := 0; i < n; i++ {
			body = "{type: object, properties: {x: " + body + "}}"
		}
		return body
	}
	post := func(n int) []string {
		return findingsOf(t, "  /a:\n    post:\n"+opHead+"      requestBody:\n        content:\n          application/json:\n            schema: "+level(n)+"\n      responses: {\"200\": {description: ok}}\n")
	}
	if f := post(5); len(f) != 0 {
		t.Errorf("5 levels: %v", f)
	}
	if f := post(6); len(f) != 1 || !strings.HasPrefix(f[0], "CS-AGENT-009") {
		t.Errorf("6 levels: %v", f)
	}
}

func TestAPathThatNamesTheParameterNeedsNoDescription(t *testing.T) {
	at := func(path, name string) []string {
		return findingsOf(t, "  "+path+":\n    get:\n"+opHead+"      parameters:\n        - {name: "+name+", in: path, required: true, schema: {type: string, format: uuid}}\n      responses: {\"200\": {description: ok}}\n")
	}
	for _, c := range [][2]string{{"/accounts/{account}", "account"}, {"/orders/{orderId}", "orderId"}} {
		if f := at(c[0], c[1]); len(f) != 0 {
			t.Errorf("%s: %v", c[0], f)
		}
	}
	for _, c := range [][2]string{{"/things/{id}", "id"}, {"/x/{thing}/y", "thing"}} {
		if f := at(c[0], c[1]); len(f) != 1 {
			t.Errorf("%s should be a note: %v", c[0], f)
		}
	}
}
