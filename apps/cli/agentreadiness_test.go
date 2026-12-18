package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const poorSpec = `openapi: 3.0.3
info: {title: Poor, version: "1"}
servers:
  - url: %s
paths:
  /things:
    get:
      operationId: list
      summary: List things
      description: List things
      responses: {"200": {description: ok}}
`

const goodSpec = `openapi: 3.0.3
info: {title: Good, version: "1"}
paths:
  /invoices/{invoiceId}:
    get:
      operationId: getInvoiceById
      summary: Get an invoice
      description: Returns one invoice so an agent can read it before approving a payment. Changes nothing.
      parameters:
        - {name: invoiceId, in: path, required: true, description: The invoice to return., schema: {type: string, format: uuid}}
      responses: {"200": {description: ok}, "404": {description: No such invoice.}}
`

func runAgentReadiness(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := newRootCmd()
	out := &bytes.Buffer{}
	root.SetOut(out)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(append([]string{"agent-readiness"}, args...))
	err := root.Execute()
	return out.String(), err
}

func TestAgentReadinessSendsNoRequestToTheServerInTheSpec(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	spec := writeTempFile(t, "poor.yaml", fmt.Sprintf(poorSpec, srv.URL))

	out, err := runAgentReadiness(t, spec)
	if exitCodeOf(err) != 0 {
		t.Fatalf("warnings alone must not fail by default: %v", err)
	}
	if !strings.Contains(out, "Verdict: needs work") || !strings.Contains(out, "nothing was sent") {
		t.Fatalf("output:\n%s", out)
	}
	if hits.Load() != 0 {
		t.Fatalf("the server in the spec got %d request(s)", hits.Load())
	}
}

func TestAgentReadinessFailOnWarningFailsOnWarnings(t *testing.T) {
	spec := writeTempFile(t, "poor.yaml", fmt.Sprintf(poorSpec, "http://127.0.0.1:1"))
	if _, err := runAgentReadiness(t, spec, "--fail-on", "warning"); exitCodeOf(err) != 1 {
		t.Fatalf("exit code %d, want 1", exitCodeOf(err))
	}
}

func TestAgentReadinessCleanSpecIsReadyAndPasses(t *testing.T) {
	spec := writeTempFile(t, "good.yaml", goodSpec)
	out, err := runAgentReadiness(t, spec, "--fail-on", "warning")
	if exitCodeOf(err) != 0 || !strings.Contains(out, "ready as far as a spec can show") || !strings.Contains(out, "No findings") {
		t.Fatalf("exit %d\n%s", exitCodeOf(err), out)
	}
}

func TestAgentReadinessJSON(t *testing.T) {
	spec := writeTempFile(t, "poor.yaml", fmt.Sprintf(poorSpec, "http://127.0.0.1:1"))
	out, _ := runAgentReadiness(t, spec, "--format", "json")
	var doc struct {
		ReportVersion int    `json:"reportVersion"`
		Verdict       string `json:"verdict"`
		Counts        struct{ Failures, Warnings, Notes int }
		Operations    []map[string]any
		Findings      []map[string]any
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if doc.ReportVersion != 1 || doc.Verdict != "needs-work" || len(doc.Operations) != 1 || len(doc.Findings) == 0 {
		t.Fatalf("%+v", doc)
	}
	for _, key := range []string{"id", "title", "dimension", "severity", "operation", "where", "evidence", "why", "fix", "detection"} {
		if _, ok := doc.Findings[0][key]; !ok {
			t.Errorf("a finding has no %q", key)
		}
	}
}

func TestAgentReadinessRefusesWhatItCannotRead(t *testing.T) {
	spec := writeTempFile(t, "good.yaml", goodSpec)
	if _, err := runAgentReadiness(t, spec, "--format", "xml"); exitCodeOf(err) != -1 {
		t.Errorf("an unsupported format: not an error exit (main exits 2): code %d", exitCodeOf(err))
	}
	if _, err := runAgentReadiness(t, spec, "--fail-on", "note"); exitCodeOf(err) != -1 {
		t.Errorf("an unsupported --fail-on: not an error exit (main exits 2): code %d", exitCodeOf(err))
	}
	bad := writeTempFile(t, "bad.yaml", "not: an openapi document\n")
	if _, err := runAgentReadiness(t, bad); exitCodeOf(err) != -1 {
		t.Errorf("a spec that does not load: not an error exit (main exits 2): code %d", exitCodeOf(err))
	}
}

func TestAgentReadinessSaysWhatEachOperationCanDoAndWhoMustConfirm(t *testing.T) {
	spec := writeTempFile(t, "poor.yaml", fmt.Sprintf(poorSpec, "http://127.0.0.1:1"))
	out, _ := runAgentReadiness(t, spec)
	if !strings.Contains(out, "Safety: ") {
		t.Fatalf("no safety line:\n%s", out)
	}
	js, _ := runAgentReadiness(t, spec, "--format", "json")
	var doc struct {
		Operations []struct {
			Operation   string `json:"operation"`
			SafetyClass string `json:"safetyClass"`
			NeedsReview bool   `json:"needsReview"`
		} `json:"operations"`
	}
	if err := json.Unmarshal([]byte(js), &doc); err != nil || len(doc.Operations) == 0 || doc.Operations[0].SafetyClass == "" {
		t.Fatalf("%v\n%s", err, js)
	}
}

func TestAgentReadinessEveryFormatRendersTheSameFindings(t *testing.T) {
	spec := writeTempFile(t, "poor.yaml", fmt.Sprintf(poorSpec, "http://127.0.0.1:1"))
	for format, want := range map[string]string{
		"text": "CS-AGENT-001", "json": `"CS-AGENT-001"`, "markdown": "CS-AGENT-001", "html": "<!DOCTYPE html>",
		"junit": "<testsuites", "github": "::warning ", "sarif": `"ruleId": "CS-AGENT-001"`,
	} {
		out, err := runAgentReadiness(t, spec, "--format", format)
		if exitCodeOf(err) != 0 || !strings.Contains(out, want) {
			t.Errorf("%s: exit %d, missing %q in\n%.300s", format, exitCodeOf(err), want, out)
		}
	}
}

func TestAgentReadinessBaselineAcceptsKnownFindingsAndFailsOnNewOnes(t *testing.T) {
	base := t.TempDir() + "/agent-baseline.yaml"
	poor := writeTempFile(t, "poor.yaml", fmt.Sprintf(poorSpec, "http://127.0.0.1:1"))

	if _, err := runAgentReadiness(t, poor, "--fail-on", "warning", "--write-baseline", base); exitCodeOf(err) != 0 {
		t.Fatalf("recording a baseline must exit 0, got %d", exitCodeOf(err))
	}
	out, err := runAgentReadiness(t, poor, "--fail-on", "warning", "--baseline", base)
	if exitCodeOf(err) != 0 || !strings.Contains(out, "accepted and not shown") || !strings.Contains(out, "(new findings only)") {
		t.Fatalf("exit %d\n%s", exitCodeOf(err), out)
	}

	worse := writeTempFile(t, "worse.yaml", fmt.Sprintf(poorSpec, "http://127.0.0.1:1")+`  /other:
    get:
      operationId: process
      summary: Process
      description: Process
      responses: {"200": {description: ok}}
`)
	out, err = runAgentReadiness(t, worse, "--fail-on", "warning", "--baseline", base)
	if exitCodeOf(err) != 1 || !strings.Contains(out, "GET /other") || strings.Contains(out, "GET /things") {
		t.Fatalf("only the new operation may be reported and fail the run: exit %d\n%s", exitCodeOf(err), out)
	}
}

func TestAgentReadinessBaselineMistakesAreErrors(t *testing.T) {
	spec := writeTempFile(t, "good.yaml", goodSpec)
	dir := t.TempDir()
	if _, err := runAgentReadiness(t, spec, "--baseline", dir+"/none.yaml"); exitCodeOf(err) != -1 || err == nil || !strings.Contains(err.Error(), "--write-baseline") {
		t.Errorf("a missing baseline file must say how to record one: %v", err)
	}
	both := dir + "/b.yaml"
	if _, err := runAgentReadiness(t, spec, "--baseline", both, "--write-baseline", both); exitCodeOf(err) != -1 {
		t.Errorf("--baseline with --write-baseline: code %d", exitCodeOf(err))
	}
	bad := writeTempFile(t, "bad.yaml", "schemaVersion: \"9\"\nfindings: []\n")
	if _, err := runAgentReadiness(t, spec, "--baseline", bad); exitCodeOf(err) != -1 {
		t.Errorf("an unsupported baseline version: code %d", exitCodeOf(err))
	}
}
