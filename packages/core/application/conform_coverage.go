package application

import (
	"time"

	"github.com/fuvito/api-workbench/packages/core/coverage"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// ConformCoverageInput is a finished conformance run to add to a workspace's coverage.
type ConformCoverageInput struct {
	Workspace string
	// SpecRef is the spec as it was named; SpecBases are the folders a relative one was written from.
	SpecRef   string
	SpecBases []string
	EnvFile   string
	BaseURL   string
	Spec      *openapi.Spec
	Output    ConformOutput
	// FilteredBy names what limited the run, for example "tags or paths"; empty for a full run.
	FilteredBy string
}

// ConformCoverage says what became of the run: the name it was added under, or why it was not.
type ConformCoverage struct {
	SpecName string
	Reason   string
}

// RecordConformCoverage adds a full conformance run to the Coverage store. The store knows a spec
// file by the file itself, so a run of a scenario that names the same file adds to the same entry.
func RecordConformCoverage(in ConformCoverageInput) ConformCoverage {
	switch {
	case in.FilteredBy != "":
		return ConformCoverage{Reason: "a run limited by " + in.FilteredBy + " would skew the totals."}
	case in.Output.Result.Outcome(in.Output.Negative).NothingJudged():
		return ConformCoverage{Reason: "nothing was checked."}
	case in.Workspace == "":
		return ConformCoverage{Reason: "no workspace is open."}
	}
	var executed []openapi.ExecutedRequest
	for _, op := range in.Output.Result.Operations {
		if op.Skipped || op.StatusCode == 0 {
			continue
		}
		executed = append(executed, openapi.ExecutedRequest{
			Method: op.Method, URL: in.BaseURL + op.Path, StatusCode: op.StatusCode, Passed: in.Output.Result.OpPassed(op), DurationMs: op.DurationMs,
		})
	}
	cr := in.Spec.ScenarioCoverage(executed)
	if cr == nil {
		return ConformCoverage{Reason: "the spec could not be matched."}
	}
	// an address with credentials in it is not written to the coverage store as it is
	name := coverage.Identify(in.Workspace, redact.Credentials(in.SpecRef), in.SpecBases...)
	stored := coverage.Load(in.Workspace, name, in.SpecBases...)
	stored.Record(coverage.Run{Environment: coverage.EnvironmentKey(in.Workspace, in.EnvFile), Passed: !in.Output.Failed, Coverage: cr, At: time.Now()})
	if err := coverage.Save(in.Workspace, stored); err != nil {
		return ConformCoverage{Reason: "the coverage store could not be written."}
	}
	return ConformCoverage{SpecName: name}
}
