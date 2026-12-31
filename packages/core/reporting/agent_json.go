package reporting

import (
	"encoding/json"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

type agentJSONFinding struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Dimension   string `json:"dimension"`
	Severity    string `json:"severity"`
	Operation   string `json:"operation"`
	OperationID string `json:"operationId,omitempty"`
	Where       string `json:"where"`
	Line        int    `json:"line,omitempty"`
	Evidence    string `json:"evidence"`
	Why         string `json:"why"`
	Fix         string `json:"fix"`
	Detection   string `json:"detection"`
}

// AgentJSON is the Agent Readiness report for scripts.
func AgentJSON(r *agentready.Report, clrsigVersion string) ([]byte, error) {
	type op struct {
		Operation   string `json:"operation"`
		OperationID string `json:"operationId,omitempty"`
		Line        int    `json:"line,omitempty"`
		Findings    int    `json:"findings"`
		Safety      string `json:"safetyClass"`
		NeedsReview bool   `json:"needsReview"`
	}
	type counts struct {
		Failures int `json:"failures"`
		Warnings int `json:"warnings"`
		Notes    int `json:"notes"`
	}
	doc := struct {
		ReportVersion int                `json:"reportVersion"`
		Baselined     bool               `json:"baselined"`
		Accepted      int                `json:"acceptedByBaseline"`
		ClrsigVersion string             `json:"clrsigVersion"`
		SpecTitle     string             `json:"specTitle"`
		SpecVersion   string             `json:"specVersion"`
		Verdict       string             `json:"verdict"`
		Counts        counts             `json:"counts"`
		Operations    []op               `json:"operations"`
		Findings      []agentJSONFinding `json:"findings"`
	}{
		ReportVersion: r.SchemaVersion,
		Baselined:     r.Baselined,
		Accepted:      r.Accepted,
		ClrsigVersion: clrsigVersion,
		SpecTitle:     r.Title,
		SpecVersion:   r.Version,
		Verdict:       string(r.Verdict),
		Operations:    []op{},
		Findings:      []agentJSONFinding{},
	}
	doc.Counts.Failures, doc.Counts.Warnings, doc.Counts.Notes = r.Counts()
	for _, o := range r.Operations {
		doc.Operations = append(doc.Operations, op{o.Operation, o.OperationID, o.Line, o.Findings, string(o.Safety), o.NeedsReview})
	}
	for _, f := range r.Findings {
		doc.Findings = append(doc.Findings, agentJSONFinding{
			ID: f.ID, Title: f.Title, Dimension: string(f.Dimension), Severity: string(f.Severity),
			Operation: f.Operation, OperationID: f.OperationID, Where: f.Where, Line: f.Line,
			Evidence: redact.Credentials(f.Evidence), Why: f.Why, Fix: f.Fix, Detection: string(f.Detection),
		})
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
