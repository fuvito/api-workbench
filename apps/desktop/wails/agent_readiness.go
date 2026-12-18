package main

import (
	"fmt"
	"slices"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/reporting"
)

// maxAgentItems is how many findings of one check the page lists; the downloaded report has all.
const maxAgentItems = 100

type AgentReadinessIO struct {
	Source   string `json:"source"`
	Title    string `json:"title"`
	Version  string `json:"version"`
	Verdict  string `json:"verdict"`
	Words    string `json:"verdictText"`
	Failures int    `json:"failures"`
	Warnings int    `json:"warnings"`
	Notes    int    `json:"notes"`
	// Operations is how many operations the spec has.
	Operations int                   `json:"operations"`
	Safety     []AgentSafetyIO       `json:"safety"`
	Confirm    []string              `json:"confirm"`
	Groups     []AgentReadinessGroup `json:"groups"`
	Error      string                `json:"error,omitempty"`
}

type AgentSafetyIO struct {
	Class string `json:"class"`
	Text  string `json:"text"`
	Count int    `json:"count"`
}

type AgentReadinessGroup struct {
	Dimension string               `json:"dimension"`
	Check     string               `json:"check"`
	Title     string               `json:"title"`
	Severity  string               `json:"severity"`
	Heuristic bool                 `json:"heuristic"`
	Why       string               `json:"why"`
	Fix       string               `json:"fix"`
	Total     int                  `json:"total"`
	Items     []AgentReadinessItem `json:"items"`
}

type AgentReadinessItem struct {
	Operation string `json:"operation"`
	Evidence  string `json:"evidence"`
	Line      int    `json:"line"`
}

type shownAgent struct {
	source SpecSourceIO
	name   string
	report *agentready.Report
}

func (s *ConformanceService) analyzeAgent(source SpecSourceIO) (string, *agentready.Report, error) {
	name, data, format, err := s.readSource(source)
	if err != nil {
		return "", nil, err
	}
	spec, err := openapi.ParseBytes(data, format)
	if err != nil {
		return "", nil, fmt.Errorf("the spec does not load, so its readiness cannot be read (the Spec Report says why): %w", err)
	}
	return name, agentready.Analyze(spec, data), nil
}

var agentSafetyOrder = []agentready.SafetyClass{agentready.ReadOnly, agentready.ChangesData, agentready.Destructive, agentready.CannotTell}

var agentSafetyWords = map[agentready.SafetyClass]string{
	agentready.ReadOnly: "read-only", agentready.ChangesData: "changes data", agentready.Destructive: "destructive", agentready.CannotTell: "cannot tell",
}

// AgentReadiness reads a spec and says how ready its operations are to be offered to AI agents as
// tools: the same report as clrsig agent-readiness. Nothing is sent to the API the spec describes.
func (s *ConformanceService) AgentReadiness(source SpecSourceIO) AgentReadinessIO {
	name, report, err := s.analyzeAgent(source)
	s.mu.Lock()
	s.shownAgent = shownAgent{source: source, name: name, report: report}
	s.mu.Unlock()
	empty := AgentReadinessIO{Safety: []AgentSafetyIO{}, Confirm: []string{}, Groups: []AgentReadinessGroup{}}
	if err != nil {
		empty.Error = redact.Credentials(err.Error())
		return empty
	}
	out := empty
	out.Source, out.Title, out.Version = name, report.Title, report.Version
	out.Verdict, out.Words = string(report.Verdict), reporting.AgentVerdictText(report.Verdict)
	out.Failures, out.Warnings, out.Notes = report.Counts()
	out.Operations = len(report.Operations)

	counts := map[agentready.SafetyClass]int{}
	for _, o := range report.Operations {
		counts[o.Safety]++
		if o.NeedsReview {
			out.Confirm = append(out.Confirm, fmt.Sprintf("%s (%s)", o.Operation, agentSafetyWords[o.Safety]))
		}
	}
	for _, c := range agentSafetyOrder {
		if counts[c] > 0 {
			out.Safety = append(out.Safety, AgentSafetyIO{Class: string(c), Text: agentSafetyWords[c], Count: counts[c]})
		}
	}

	byCheck := map[string]*AgentReadinessGroup{}
	var order []string
	for _, f := range report.Findings {
		g := byCheck[f.ID]
		if g == nil {
			g = &AgentReadinessGroup{
				Dimension: string(f.Dimension), Check: f.ID, Title: f.Title, Severity: string(f.Severity),
				Heuristic: f.Detection == agentready.Heuristic, Why: f.Why, Fix: f.Fix, Items: []AgentReadinessItem{},
			}
			byCheck[f.ID] = g
			order = append(order, f.ID)
		}
		g.Total++
		if len(g.Items) < maxAgentItems {
			g.Items = append(g.Items, AgentReadinessItem{Operation: f.Operation, Evidence: redact.Credentials(f.Evidence), Line: f.Line})
		}
	}
	// the page lists the checks in the order of the report: by dimension, then by check
	for _, dim := range []agentready.Dimension{agentready.Discoverability, agentready.Input, agentready.Output, agentready.Safety} {
		for _, id := range sorted(order) {
			if g := byCheck[id]; g.Dimension == string(dim) {
				out.Groups = append(out.Groups, *g)
			}
		}
	}
	return out
}

// ExportAgentReadiness renders the whole report as html or markdown.
func (s *ConformanceService) ExportAgentReadiness(source SpecSourceIO, format string) RunReportIO {
	// what is downloaded is what is shown: the spec is not read or fetched again
	s.mu.Lock()
	shown := s.shownAgent
	s.mu.Unlock()
	name, report, err := shown.name, shown.report, error(nil)
	if shown.source != source || report == nil {
		name, report, err = s.analyzeAgent(source)
	}
	if err != nil {
		return RunReportIO{Error: redact.Credentials(err.Error())}
	}
	switch format {
	case "html":
		page, err := reporting.AgentHTML(name, report)
		if err != nil {
			return RunReportIO{Error: fmt.Sprintf("generating the report: %v", err)}
		}
		return RunReportIO{Content: string(page)}
	case "markdown":
		return RunReportIO{Content: string(reporting.AgentMarkdown(name, report))}
	}
	return RunReportIO{Error: fmt.Sprintf("unknown report format %q (use html or markdown)", format)}
}

func sorted(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return out
}
