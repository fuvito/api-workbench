package overview_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
)

func agent(edit func(*interop.Report)) *overview.Report {
	sub := &interop.Report{
		Versions: &interop.Versions{Spoken: []string{"2026-07-28", "2025-11-25"}},
		Steps:    []interop.Step{{Name: "Access", Status: interop.Passed}, {Name: "Origin", Status: interop.Warned, CheckID: "CS-MCP-015"}},
		Offer: &interop.Offer{Tools: []interop.Tool{{Name: "find", Arguments: []string{"id*", "verbose"}, Description: "Finds."}, {Name: "list"}},
			Skills: []string{"Find — finds"}},
		Contract: &interop.Contract{Services: []interop.Service{{Name: "a.S", Methods: []interop.Method{{Name: "Do", Request: "a.M", Response: "a.M"}}}}},
	}
	if edit != nil {
		edit(sub)
	}
	return &overview.Report{Checks: []overview.Check{{Name: "MCP", Result: overview.Answers, Report: sub}}, Findings: []overview.Finding{}}
}

func changes(r *overview.Report) string {
	var out []string
	for _, c := range r.Changes {
		out = append(out, c.ID+" "+c.Kind+" "+c.Text)
	}
	return strings.Join(out, "; ")
}

func TestCompareWithABaseline(t *testing.T) {
	first, err := overview.Snapshot(agent(nil))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "a.baseline.yaml")
	if err := overview.SaveBaseline(path, first); err != nil {
		t.Fatal(err)
	}
	base, err := overview.LoadBaseline(path)
	if err != nil {
		t.Fatal(err)
	}

	same := agent(nil)
	overview.Compare(base, same)
	if !same.Compared || len(same.Changes) != 0 || same.Verdict != overview.NoProblem {
		t.Errorf("%s %s", same.Verdict, changes(same))
	}

	for name, c := range map[string]struct {
		edit func(*interop.Report)
		want string
	}{
		"version gone":  {func(r *interop.Report) { r.Versions.Spoken = []string{"2026-07-28"} }, "CS-INTEROP-004 failure version 2025-11-25"},
		"tool gone":     {func(r *interop.Report) { r.Offer.Tools = r.Offer.Tools[:1] }, "CS-INTEROP-005 failure tool list is gone"},
		"new required":  {func(r *interop.Report) { r.Offer.Tools[0].Arguments = []string{"id*", "verbose*"} }, "CS-INTEROP-006 failure tool find now requires verbose"},
		"argument gone": {func(r *interop.Report) { r.Offer.Tools[0].Arguments = []string{"id*"} }, "CS-INTEROP-006 failure tool find no longer takes verbose"},
		"signature":     {func(r *interop.Report) { r.Contract.Services[0].Methods[0].Response = "a.N" }, "CS-INTEROP-006 failure method a.S/Do"},
		"open":          {func(r *interop.Report) { r.Steps[0].CheckID = "CS-MCP-012" }, "CS-INTEROP-007 failure"},
		"new tool":      {func(r *interop.Report) { r.Offer.Tools = append(r.Offer.Tools, interop.Tool{Name: "z"}) }, "CS-INTEROP-008 note tool z is new"},
		"reworded":      {func(r *interop.Report) { r.Offer.Skills = []string{"Find — looks up"} }, "CS-INTEROP-008 note skill Find describes"},
		"fixed":         {func(r *interop.Report) { r.Steps = r.Steps[:1] }, "CS-INTEROP-009 note no longer found: CS-MCP-015"},
		"list not read": {func(r *interop.Report) {
			r.Offer.Tools = nil
			r.Steps = append(r.Steps, interop.Step{Name: "Tools", Status: interop.Failed, CheckID: "CS-MCP-016"})
		}, "CS-MCP-016 note new finding"},
	} {
		r := agent(c.edit)
		overview.Compare(base, r)
		if got := changes(r); !strings.Contains(got, c.want) || strings.Contains(got, "is gone") != strings.Contains(c.want, "is gone") {
			t.Errorf("%s: %s", name, got)
		}
		if strings.Contains(c.want, "failure") != (r.Verdict == overview.Problems) {
			t.Errorf("%s: verdict %s", name, r.Verdict)
		}
	}

	stopped := agent(nil)
	stopped.Checks[0].Result = overview.NotFound
	overview.Compare(base, stopped)
	if !strings.Contains(changes(stopped), "CS-INTEROP-003") || stopped.Verdict != overview.Problems {
		t.Errorf("%s", changes(stopped))
	}

	refused := agent(nil)
	refused.Checks[0].Result = overview.Refused
	overview.Compare(base, refused)
	if !strings.Contains(changes(refused), "not compared") || refused.Verdict != overview.CouldNotCheck {
		t.Errorf("%s %s", refused.Verdict, changes(refused))
	}
	if _, err := overview.Snapshot(refused); err == nil {
		t.Error("a refused check was recorded")
	}
	if b, err := overview.LoadBaseline(filepath.Join(t.TempDir(), "none.yaml")); b != nil || err != nil {
		t.Errorf("%v %v", b, err)
	}
}

func TestAChangedTypeBreaksACaller(t *testing.T) {
	report := func(shapes ...interop.Shape) *overview.Report {
		return &overview.Report{Checks: []overview.Check{{Name: "REST", Result: overview.Answers, Report: &interop.Report{Shapes: shapes}}}}
	}
	shape := func(name string, fields ...interop.Field) interop.Shape {
		return interop.Shape{Name: name, Direction: interop.ShapeInput, Fields: fields}
	}
	b, err := overview.Snapshot(report(
		shape("GET /a", interop.Field{Name: "n", Type: "string"}, interop.Field{Name: "s", Type: "string enum(x|y)"}),
		shape("GET /b")))
	if err != nil {
		t.Fatal(err)
	}
	now := report(shape("GET /a", interop.Field{Name: "n", Type: "integer"}, interop.Field{Name: "s", Type: "string enum(x)"}, interop.Field{Name: "m", Type: "string", Required: true}))
	overview.Compare(b, now)
	var said []string
	for _, c := range now.Changes {
		said = append(said, c.Kind+" "+c.Text)
	}
	all := strings.Join(said, "; ")
	for _, want := range []string{`failure GET /a: n is now "integer" (was "string")`, "failure GET /a: s does not take y any more", "failure GET /a now requires m", "failure operation GET /b is gone"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in %s", want, all)
		}
	}
}
