package reporting

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

// B-229: a run that skipped a pattern says so, so it cannot be read as having checked it.
func TestReportsSayThatAPatternWasNotChecked(t *testing.T) {
	run := &scenario.Result{Scenario: &domain.Scenario{Title: "s"}, HasSpec: true, UncheckedPatterns: 2}
	const want = "2 patterns cannot be read and are not checked (CS-SPEC-011)"
	if line := SpecLine(run); !strings.Contains(line, want) {
		t.Errorf("run line: %q", line)
	}
	check := &conformance.ConformResult{SpecTitle: "T", UncheckedPatterns: 2}
	if text := ConformText(check, nil); !strings.Contains(text, want) {
		t.Errorf("check text: %s", text)
	}
	page, err := ConformHTML(check, nil, nil)
	if err != nil || !strings.Contains(string(page), want) {
		t.Errorf("check page: %v", err)
	}
	data, err := ConformJSON(check, nil, nil)
	if err != nil || !strings.Contains(string(data), `"uncheckedPatterns": 2`) {
		t.Errorf("check json: %v %s", err, data)
	}
	xmlDoc, err := ConformJUnit(check, nil)
	if err != nil || !strings.Contains(string(xmlDoc), `name="patterns not checked"`) || !strings.Contains(string(xmlDoc), want) {
		t.Errorf("check junit: %v %s", err, xmlDoc)
	}
	if out := ConformGitHub(check, nil, nil); !strings.Contains(out, "::warning title=CS-SPEC-011::") || !strings.Contains(out, want) {
		t.Errorf("check annotations: %s", out)
	}
	if out := RunGitHub([]GitHubRun{{Result: run, File: "s.yaml"}}); !strings.Contains(out, "::warning file=s.yaml,title=CS-SPEC-011") || !strings.Contains(out, want) {
		t.Errorf("run annotations: %s", out)
	}
	if out := ConformGitHub(&conformance.ConformResult{SpecTitle: "T"}, nil, nil); strings.Contains(out, "CS-SPEC-011") {
		t.Errorf("warned with every pattern read: %s", out)
	}
}
