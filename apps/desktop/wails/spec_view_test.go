package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const panelSpec = `openapi: 3.0.3
info:
  title: Panel
  version: "1"
paths:
  /things:
    get:
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Thing'
components:
  schemas:
    Thing:
      type: object
`

func TestSpecPanelViews(t *testing.T) {
	ws := t.TempDir()
	spec := filepath.Join(ws, "openapi.yaml")
	if err := os.WriteFile(spec, []byte(panelSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newTestConformanceService(t)
	s.ws.workspacePath = ws
	op := SpecPlaceIO{Method: "GET", Path: "/things", Status: 200, Part: "response body"}

	t.Run("whole spec", func(t *testing.T) {
		v := s.ViewSpec(SpecSourceIO{SpecPath: spec})
		if v.Error != "" || v.Name != "openapi.yaml" || len(v.Operations) != 1 {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("a result without the text of its run says so", func(t *testing.T) {
		v := s.ViewRunSpec(spec, op)
		if v.Error != "" || v.MarkFrom != 9 || v.Note != changedSinceRun {
			t.Fatalf("%+v", v)
		}
		ref := s.ViewSpecRef(v.Refs[0].Ref)
		if ref.Error != "" || strings.TrimSpace(ref.Lines[0]) != "Thing:" {
			t.Fatalf("%+v", ref)
		}
	})
	t.Run("report finding", func(t *testing.T) {
		if r := s.SpecReport(SpecSourceIO{SpecPath: spec}); r.Error != "" {
			t.Fatal(r.Error)
		}
		v := s.ViewReportSpec(SpecPlaceIO{Component: "components.schemas.Thing"})
		if v.Error != "" || v.First != 17 {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("scenario field", func(t *testing.T) {
		v := s.ViewScenarioSpec(filepath.Join(ws, "scenarios", "a.yaml"), "../openapi.yaml")
		if v.Error != "" || len(v.Lines) == 0 {
			t.Fatalf("%+v", v)
		}
	})
	t.Run("outside the workspace", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "other.yaml")
		if err := os.WriteFile(outside, []byte(panelSpec), 0o644); err != nil {
			t.Fatal(err)
		}
		if v := s.ViewSpec(SpecSourceIO{SpecPath: outside}); v.Error == "" {
			t.Error("a whole spec outside the workspace was read")
		}
		if v := s.ViewRunSpec(outside, op); v.Error == "" {
			t.Error("a run spec outside the workspace was read")
		}
	})
}

// Every failure the built-in Conformance Server gives must lead to marked lines of its spec.
func TestSpecPanelMarksEveryFailureOfARealRun(t *testing.T) {
	svc := newTestConformanceService(t)
	srv := httptest.NewServer(newConformanceMux())
	defer srv.Close()
	spec := conformanceSpecFile(t)
	out := svc.RunConformance(ConformRunInput{SpecPath: spec, BaseURL: srv.URL, EnvPath: conformanceEnvFile(t), AllowWrites: true})
	if out.Error != "" {
		t.Fatal(out.Error)
	}
	seen := 0
	for _, op := range out.Operations {
		for _, f := range op.Findings {
			if f.Part == "network" {
				continue
			}
			seen++
			v := svc.ViewRunSpec(spec, SpecPlaceIO{Method: op.Method, Path: op.SpecPath, Status: op.StatusCode, Part: f.Part, Where: f.Where, Pointer: f.Pointer})
			if v.Error != "" || v.MarkFrom == 0 {
				t.Errorf("%s %s (%s %q): %q, marked line %d", op.Method, op.SpecPath, f.Part, f.Where, v.Error, v.MarkFrom)
				continue
			}
			t.Logf("%s | %s %q → %s", v.Title, f.Part, f.Where, strings.TrimSpace(v.Lines[v.MarkFrom-v.First]))
			var marks []string
			for _, sec := range v.Sections {
				if sec.Marked {
					marks = append(marks, sec.Title)
				}
				marks = append(marks, markedFields(sec.Fields)...)
			}
			if len(marks) == 0 {
				t.Errorf("%s | %s %q: nothing is marked in the structured view", v.Title, f.Part, f.Where)
			}
			t.Logf("  structured: %v", marks)
		}
	}
	if seen < 6 {
		t.Errorf("only %d findings", seen)
	}
}

func markedFields(fields []SpecFieldIO) []string {
	var out []string
	for _, f := range fields {
		if f.Marked {
			out = append(out, f.Name)
		}
		out = append(out, markedFields(f.Children)...)
	}
	return out
}
