package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/spf13/cobra"
)

func agentReadinessCmd() *cobra.Command {
	var format, outputFile, failOnFlag, baselineFile, writeBaseline string

	cmd := &cobra.Command{
		Use:   "agent-readiness <spec-file-or-url>",
		Short: "Say how ready an OpenAPI spec is to be offered to AI agents as tools (experimental)",
		Long: `Agent Readiness reads an OpenAPI spec and says whether its operations are described well enough
to be offered to AI agents as tools, for MCP and other tool-calling: whether an agent can tell
the operations apart, build valid inputs, understand the results, and which of them change or
destroy data. It reads only the spec: no request is sent and no language model is used, so the
same spec always gives the same report.

A spec shows how well an API is described. It does not show that the server behaves as described
or that an adapter built from the spec is correct, so the best verdict is "ready as far as a spec
can show". Findings marked heuristic are judgements from names and shapes and are notes only.

Formats: text (the default), json, markdown, html, junit, github (workflow commands, so findings
appear on the pull request) and sarif (for code scanning).

With --baseline, findings already recorded in the baseline file are accepted and only new ones
count: they are left out of the report and the verdict is for the new ones. --write-baseline
records the current findings and exits 0. A finding is named by its check, operation and the part
of the operation, so editing the spec does not bring an accepted finding back as new.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  the spec could not be read or parsed, or the command was wrong`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := checks.ParseFailOn(failOnFlag)
			if err != nil {
				return fmt.Errorf("--fail-on %q is not valid for agent-readiness: use failure (the default) or warning", failOnFlag)
			}
			f := strings.ToLower(format)
			switch f {
			case "text", "json", "markdown", "html", "junit", "github", "sarif":
			default:
				return fmt.Errorf("--format %q is not valid for agent-readiness: use text, json, markdown, html, junit, github or sarif", format)
			}
			if baselineFile != "" && writeBaseline != "" {
				return fmt.Errorf("use --baseline or --write-baseline, not both")
			}

			data, specFormat, err := fetchSpec(args[0])
			if err != nil {
				return err
			}
			spec, err := openapi.ParseBytes(data, specFormat)
			if err != nil {
				return fmt.Errorf("parsing spec: %w", err)
			}
			full := agentready.Analyze(spec, data)
			report := full

			if baselineFile != "" {
				baseData, err := readNamedFile("baseline file", baselineFile)
				if err != nil {
					return fmt.Errorf("%w (record one with --write-baseline %s)", err, baselineFile)
				}
				base, err := agentready.ParseBaseline(baseData, baselineFile)
				if err != nil {
					return err
				}
				var fixed []agentready.BaselineEntry
				report, fixed = base.Apply(full)
				if len(fixed) > 0 {
					fmt.Fprintf(cmd.ErrOrStderr(), "%d accepted finding%s in %s no longer appear%s: record the baseline again to drop %s.\n",
						len(fixed), plural(len(fixed)), baselineFile, map[bool]string{true: "s", false: ""}[len(fixed) == 1], map[bool]string{true: "it", false: "them"}[len(fixed) == 1])
				}
			}

			out, err := renderAgentReadiness(f, args[0], data, report)
			if err != nil {
				return err
			}
			if err := writeReport(cmd, outputFile, out); err != nil {
				return err
			}

			if writeBaseline != "" {
				rec := agentready.NewBaseline(full)
				if err := rec.WriteFile(writeBaseline); err != nil {
					return fmt.Errorf("writing baseline: %w", err)
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Baseline written: %d finding%s recorded in %s\n", len(rec.Findings), plural(len(rec.Findings)), writeBaseline)
				return nil
			}

			failures, warnings, _ := report.Counts()
			if failures > 0 || (failOn == checks.Warning && warnings > 0) {
				return &exitError{1}
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "text", "Output format: text, json, markdown, html, junit, github or sarif")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "Write the report to this file instead of the screen; folders are created")
	cmd.Flags().StringVar(&failOnFlag, "fail-on", "failure", "Fail on findings of this level or worse: failure (the default) or warning")
	cmd.Flags().StringVar(&baselineFile, "baseline", "", "Accept the findings recorded in this baseline file; only new findings count")
	cmd.Flags().StringVar(&writeBaseline, "write-baseline", "", "Record the current findings in this file (YAML or JSON by extension) and exit 0")
	return cmd
}

func renderAgentReadiness(format, src string, data []byte, report *agentready.Report) ([]byte, error) {
	switch format {
	case "json":
		return agentReadinessJSON(report)
	case "markdown":
		return reporting.AgentMarkdown(src, report), nil
	case "html":
		return reporting.AgentHTML(src, report)
	case "junit":
		return reporting.AgentJUnit(report)
	case "github":
		return []byte(reporting.AgentGitHub(report, repoFile(src))), nil
	case "sarif":
		return reporting.AgentSARIF(report, repoFile(src), version)
	}
	var sb strings.Builder
	writeAgentReadinessText(&sb, report)
	return []byte(sb.String()), nil
}

func severityMark(s checks.Severity) string {
	switch s {
	case checks.Failure:
		return "FAIL"
	case checks.Warning:
		return "WARN"
	}
	return "NOTE"
}

func writeAgentReadinessText(w io.Writer, r *agentready.Report) {
	failures, warnings, notes := r.Counts()
	title := r.Title
	if r.Version != "" {
		title += " " + r.Version
	}
	fmt.Fprintf(w, "Agent Readiness: %s\n", strings.TrimSpace(title))
	fmt.Fprintf(w, "Verdict: %s\n", reporting.AgentVerdictLine(r))
	fmt.Fprintf(w, "%d operation(s), %d failure(s), %d warning(s), %d note(s). The spec was read; nothing was sent.\n", len(r.Operations), failures, warnings, notes)
	if r.Baselined {
		fmt.Fprintf(w, "Baseline: %d finding(s) accepted and not shown; the verdict is for the new ones.\n", r.Accepted)
	}
	writeSafetyClasses(w, r)
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "\nNo findings. A spec shows how well an API is described; it does not show that the server or an adapter is correct.")
		return
	}

	for _, dim := range []agentready.Dimension{agentready.Discoverability, agentready.Input, agentready.Output, agentready.Safety} {
		var ids []string
		byID := map[string][]agentready.Finding{}
		for _, f := range r.Findings {
			if f.Dimension != dim {
				continue
			}
			if _, ok := byID[f.ID]; !ok {
				ids = append(ids, f.ID)
			}
			byID[f.ID] = append(byID[f.ID], f)
		}
		if len(ids) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n%s\n", strings.ToUpper(string(dim[:1]))+string(dim[1:]))
		sort.Strings(ids)
		for _, id := range ids {
			group := byID[id]
			first := group[0]
			mark := severityMark(first.Severity)
			heuristic := ""
			if first.Detection == agentready.Heuristic {
				heuristic = ", heuristic"
			}
			fmt.Fprintf(w, "  [%s] %s  %s (%d%s)\n", mark, id, first.Title, len(group), heuristic)
			fmt.Fprintf(w, "         Why: %s\n         Fix: %s\n", first.Why, first.Fix)
			for _, f := range group {
				at := f.Operation
				if f.Line > 0 {
					at += fmt.Sprintf(" (line %d)", f.Line)
				}
				fmt.Fprintf(w, "         - %s: %s\n", at, redact.Credentials(f.Evidence))
			}
		}
	}
}

func safetyText(c agentready.SafetyClass) string {
	switch c {
	case agentready.ReadOnly:
		return "read-only"
	case agentready.ChangesData:
		return "changes data"
	case agentready.Destructive:
		return "destructive"
	}
	return "cannot tell"
}

func writeSafetyClasses(w io.Writer, r *agentready.Report) {
	counts := map[agentready.SafetyClass]int{}
	for _, o := range r.Operations {
		counts[o.Safety]++
	}
	var parts []string
	for _, c := range []agentready.SafetyClass{agentready.ReadOnly, agentready.ChangesData, agentready.Destructive, agentready.CannotTell} {
		if counts[c] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[c], safetyText(c)))
		}
	}
	if len(parts) == 0 {
		return
	}
	fmt.Fprintf(w, "Safety: %s (from the method and the words of the path; it is not a judgement of the application).\n", strings.Join(parts, ", "))
	var review []string
	for _, o := range r.Operations {
		if o.NeedsReview {
			review = append(review, fmt.Sprintf("%s (%s)", o.Operation, safetyText(o.Safety)))
		}
	}
	if len(review) > 0 {
		fmt.Fprintf(w, "A person should confirm before an agent may call: %s\n", strings.Join(review, ", "))
	}
}

type agentReadinessJSONFinding struct {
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

func agentReadinessJSON(r *agentready.Report) ([]byte, error) {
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
		ReportVersion int                         `json:"reportVersion"`
		Baselined     bool                        `json:"baselined"`
		Accepted      int                         `json:"acceptedByBaseline"`
		ClrsigVersion string                      `json:"clrsigVersion"`
		SpecTitle     string                      `json:"specTitle"`
		SpecVersion   string                      `json:"specVersion"`
		Verdict       string                      `json:"verdict"`
		Counts        counts                      `json:"counts"`
		Operations    []op                        `json:"operations"`
		Findings      []agentReadinessJSONFinding `json:"findings"`
	}{
		ReportVersion: r.SchemaVersion,
		Baselined:     r.Baselined,
		Accepted:      r.Accepted,
		ClrsigVersion: version,
		SpecTitle:     r.Title,
		SpecVersion:   r.Version,
		Verdict:       string(r.Verdict),
		Operations:    []op{},
		Findings:      []agentReadinessJSONFinding{},
	}
	doc.Counts.Failures, doc.Counts.Warnings, doc.Counts.Notes = r.Counts()
	for _, o := range r.Operations {
		doc.Operations = append(doc.Operations, op{o.Operation, o.OperationID, o.Line, o.Findings, string(o.Safety), o.NeedsReview})
	}
	for _, f := range r.Findings {
		doc.Findings = append(doc.Findings, agentReadinessJSONFinding{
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
