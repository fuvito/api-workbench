// Package overview runs every check of Agent Interoperability that applies to one address and puts
// the reports together under one verdict. It calls no tool and no method.
package overview

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
	"github.com/fuvito/api-workbench/packages/core/interop/restcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
	"github.com/fuvito/api-workbench/packages/core/interop/wscheck"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/reporting"
)

// SchemaVersion of Report.
const SchemaVersion = 1

// The protocols that can be expected.
const (
	REST      = "rest"
	MCP       = "mcp"
	WebSocket = "websocket"
	GRPC      = "grpc"
	A2A       = "a2a"
)

// Verdicts.
const (
	Problems      = "problems"
	CouldNotCheck = "could-not-check"
	Attention     = "needs-attention"
	NoProblem     = "no-problem-found"
)

var verdictWords = map[string]string{
	Problems: "Problems found", CouldNotCheck: "Could not check", Attention: "Needs attention", NoProblem: "No problem found",
}

// What became of one check.
const (
	Answers     = "answers"
	NotFound    = "not-found"
	Missing     = "missing"
	Refused     = "could-not-check"
	Unreachable = "unreachable"
	Read        = "read"
	// Unspoken is an agent that says how to reach it in ways this check does not speak.
	Unspoken = "not-spoken"
)

var resultWords = map[string]string{
	Answers: "answers", NotFound: "not found (not expected, so not counted)", Missing: "expected, and did not answer",
	Refused: "could not check: access was refused", Unreachable: "could not be reached", Read: "spec read",
	Unspoken: "could not check: it offers no interface this check speaks",
}

// Options says what to check.
type Options struct {
	// Address is the URL of an endpoint, or host:port.
	Address string
	// Headers go to MCP and A2A, and to gRPC when gRPC is expected or is the only protocol that can be
	// tried: another service may answer the second probe of a host. Their values are never written.
	Headers map[string]string
	// Expect names the protocols that must answer.
	Expect  []string
	TLS     executor.TLSFiles
	Timeout time.Duration
	// Spec is an OpenAPI document for Agent readiness; nil does not run it.
	Spec       []byte
	SpecFormat string
	SpecName   string
	// Contract and Tools are what the agent is compared with: a .proto contract and a saved tool list.
	Contract *grpccheck.Contract
	Tools    []mcpcheck.ToolDef
	// ClrsigVersion is written into the Agent readiness report.
	ClrsigVersion string
	// Doing is told what is being waited for.
	Doing func(string)
}

// Check is one line of the summary and, when something ran, its full report.
type Check struct {
	Name   string `json:"name"`
	Result string `json:"result"`
	// ResultText is Result in words.
	ResultText string `json:"resultText"`
	Failures   int    `json:"failures"`
	Warnings   int    `json:"warnings"`
	// Report is the report of a protocol's check, as its own command gives it.
	Report *interop.Report `json:"report,omitempty"`
	// Readiness is the report of Agent readiness, as its own command gives it in JSON.
	Readiness json.RawMessage `json:"readiness,omitempty"`
	// Analysis is Readiness for the writers of text and Markdown.
	Analysis *agentready.Report `json:"-"`
	// SpecName is where the spec came from.
	SpecName string `json:"spec,omitempty"`
}

// Finding is one failure or warning that counts.
type Finding struct {
	Check   string `json:"check"`
	CheckID string `json:"checkId"`
	Status  string `json:"status"`
	Detail  string `json:"detail"`
	Fix     string `json:"fix,omitempty"`
}

// Report puts the checks of one address together.
type Report struct {
	SchemaVersion int       `json:"schemaVersion"`
	Target        string    `json:"target"`
	Time          string    `json:"time"`
	Verdict       string    `json:"verdict"`
	Words         string    `json:"verdictText"`
	Scope         string    `json:"scope,omitempty"`
	Checks        []Check   `json:"checks"`
	Findings      []Finding `json:"findings"`
	// Compared says that the run was compared with a baseline; Changes are what differs.
	Compared   bool     `json:"compared,omitempty"`
	Changes    []Change `json:"changes,omitempty"`
	NotCovered []string `json:"notCovered"`
}

// Fails says whether the report has a finding at or above failOn. An address that could not be
// checked fails: a pipeline must not pass on it.
func (r *Report) Fails(failOn checks.Severity) bool {
	return r.Verdict == Problems || r.Verdict == CouldNotCheck || (r.Verdict == Attention && failOn == checks.Warning)
}

type target struct {
	url       string // the http form of the address; empty when the address is no URL
	ws        string // the address for WebSocket
	grpc      string
	plaintext bool
}

func parse(address string) (target, error) {
	if !strings.Contains(address, "://") {
		return target{grpc: address}, nil
	}
	u, err := url.Parse(address)
	schemes := map[string]string{"http": "http", "https": "https", "ws": "http", "wss": "https"}
	if err != nil || schemes[u.Scheme] == "" || u.Hostname() == "" || u.User != nil {
		return target{}, fmt.Errorf("give https://host/path or host:port, with no credential in the address")
	}
	ws := address
	u.Scheme = schemes[u.Scheme]
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return target{url: u.String(), ws: ws, grpc: net.JoinHostPort(u.Hostname(), port), plaintext: u.Scheme == "http"}, nil
}

func scope(at time.Time, checks []Check, opts Options) string {
	var tried, answered []string
	for _, c := range checks {
		if c.Report == nil {
			continue
		}
		tried = append(tried, c.Name)
		switch c.Result {
		case Answers:
			answered = append(answered, strings.TrimSpace(c.Name+" "+c.Report.Versions.VersionScope()))
		case Refused:
			answered = append(answered, c.Name+" (access refused)")
		case Unspoken:
			answered = append(answered, c.Name+" (no interface this check speaks)")
		}
	}
	spoke := "none answered"
	if len(answered) > 0 {
		spoke = "answered " + strings.Join(answered, " and ")
	}
	return interop.ScopeLine(at, slices.Collect(maps.Keys(opts.Headers)), opts.TLS.ClientCertFile != "", "tried "+strings.Join(tried, ", "), spoke)
}

// plainAdvice replaces the advice of a TLS step that failed for host:port. The command's
// --plaintext does not exist here, and a server that never answers has no certificate to check.
func plainAdvice(sub *interop.Report, address string) {
	for i, s := range sub.Steps {
		if s.CheckID == "CS-GRPC-003" && s.Status == interop.Failed {
			sub.Steps[i].Fix = "If the server does not use TLS, give the address as http://" + address + ". If it does, check the certificate. If nothing answers, check the port and the server."
		}
	}
}

// Run checks the address. An error means nothing could be tried.
func Run(ctx context.Context, opts Options) (*Report, error) {
	started := time.Now()
	t, err := parse(opts.Address)
	if err != nil {
		return nil, err
	}
	for _, p := range opts.Expect {
		if p != REST && p != MCP && p != WebSocket && p != GRPC && p != A2A {
			return nil, fmt.Errorf("%q is not a protocol: use rest, mcp, websocket, grpc or a2a", interop.Clean(p))
		}
		if p != GRPC && t.url == "" {
			return nil, fmt.Errorf("%s cannot be expected of host:port: it needs a URL, such as https://host/path", p)
		}
	}
	var analysis *Check
	if opts.Spec != nil {
		if analysis, err = readiness(opts); err != nil {
			return nil, err
		}
	}

	report := &Report{SchemaVersion: SchemaVersion, Target: opts.Address, Time: time.Now().UTC().Format(time.RFC3339),
		Findings: []Finding{}, NotCovered: []string{"calling a tool, a method or an operation", "protocols other than REST, MCP, WebSocket, gRPC and A2A"}}
	doing := func(check string) func(string) {
		return func(what string) {
			if opts.Doing != nil {
				opts.Doing(check + ": " + what)
			}
		}
	}

	unreachable := false
	if t.url != "" {
		sub, err := mcpcheck.Run(ctx, mcpcheck.Options{URL: t.url, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Expect: opts.Tools, Doing: doing("MCP")})
		if err != nil {
			return nil, err
		}
		report.Target = sub.Target
		check := judge("MCP", sub, sub.Verdict == mcpcheck.Answers || has(sub, "CS-MCP-005"), slices.Contains(opts.Expect, MCP), has(sub, "CS-MCP-014"))
		unreachable = check.Result == Unreachable
		report.Checks = append(report.Checks, check)
	}
	if t.url != "" && !unreachable {
		sub, err := a2acheck.Run(ctx, a2acheck.Options{Address: t.url, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Doing: doing("A2A")})
		if err != nil {
			return nil, err
		}
		expected := slices.Contains(opts.Expect, A2A)
		card := slices.ContainsFunc(sub.Steps, func(s interop.Step) bool {
			return s.Name == a2acheck.StepCard && (s.Status == interop.Passed || s.Status == interop.Warned)
		})
		// a host that refuses a path no one announced is not thereby an A2A agent
		report.Checks = append(report.Checks, judge("A2A", sub, sub.Verdict == a2acheck.Answers || card, expected, has(sub, "CS-A2A-016") && (card || expected)))
	}
	// a host that cannot be reached is said once
	if !unreachable {
		var metadata map[string]string
		if t.url == "" || slices.Contains(opts.Expect, GRPC) {
			metadata = map[string]string{}
			for name, value := range opts.Headers {
				metadata[strings.ToLower(name)] = value
			}
		}
		sub, err := grpccheck.Run(ctx, grpccheck.Options{Address: t.grpc, Plaintext: t.plaintext, TLS: opts.TLS, Timeout: opts.Timeout, Metadata: metadata, Contract: opts.Contract, Doing: doing("gRPC")})
		if err != nil {
			return nil, err
		}
		if t.url == "" {
			plainAdvice(sub, t.grpc)
		}
		report.Checks = append(report.Checks, judge("gRPC", sub, sub.Verdict == grpccheck.Answers, slices.Contains(opts.Expect, GRPC), false))
	}
	// HTTP and WebSocket endpoints are often the same address as the others, so they come after
	if t.url != "" && !unreachable {
		common := httpcheck.Options{Address: t.url, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Doing: doing("REST")}
		sub, err := restcheck.Run(ctx, common)
		if err != nil {
			return nil, err
		}
		expected := slices.Contains(opts.Expect, REST)
		// any web server answers HTTP: without a spec, JSON is taken for REST only when nothing else spoke
		others := slices.ContainsFunc(report.Checks, func(c Check) bool { return c.Result == Answers || c.Result == Refused || c.Result == Unspoken })
		isREST := restcheck.HasSpec(sub) || (sub.Verdict == restcheck.AnswersREST && !others)
		rest := judge("REST", sub, isREST && (!restcheck.Refused(sub) || restcheck.HasSpec(sub)), expected, restcheck.Refused(sub) && (isREST || expected))

		common.Address, common.Doing = t.ws, doing("WebSocket")
		sub, err = wscheck.Run(ctx, wscheck.Options{Options: common})
		if err != nil {
			return nil, err
		}
		// a ws address is shown as it was given
		if strings.HasPrefix(t.ws, "ws") {
			report.Target = sub.Target
		}
		expected = slices.Contains(opts.Expect, WebSocket)
		socket := judge("WebSocket", sub, sub.Verdict == wscheck.Answers, expected, has(sub, "CS-WS-011") && expected)
		report.Checks = append(report.Checks, rest, socket)
	}
	order(report.Checks)
	if analysis != nil {
		report.Checks = append(report.Checks, *analysis)
	} else {
		report.NotCovered = append(report.NotCovered, "Agent readiness (no OpenAPI spec was given)")
	}
	conclude(report)
	report.Scope = scope(started, report.Checks, opts)
	return report, ctx.Err()
}

// order puts the protocols from the most to the least common, however they were tried.
func order(checks []Check) {
	place := []string{"REST", "MCP", "WebSocket", "gRPC", "A2A"}
	slices.SortStableFunc(checks, func(a, b Check) int { return slices.Index(place, a.Name) - slices.Index(place, b.Name) })
}

func has(r *interop.Report, id string) bool {
	return slices.ContainsFunc(r.Steps, func(s interop.Step) bool { return s.CheckID == id })
}

// unreached looks at the steps before a protocol is spoken: their failure is the host's, not the
// protocol's.
func unreached(r *interop.Report) bool {
	return slices.ContainsFunc(r.Steps, func(s interop.Step) bool {
		return s.Status == interop.Failed && (s.Name == reach.StepDNS || s.Name == reach.StepTCP || s.Name == reach.StepTLS)
	})
}

func judge(name string, sub *interop.Report, answers, expected, refused bool) Check {
	c := Check{Name: name, Report: sub}
	switch {
	case unreached(sub):
		c.Result = Unreachable
	case refused:
		c.Result = Refused
	case sub.CouldNotCheck:
		c.Result = Unspoken
	case answers:
		c.Result = Answers
	case expected:
		c.Result = Missing
	default:
		c.Result = NotFound
	}
	for _, s := range sub.Steps {
		if !counts(c.Result, s) {
			continue
		}
		switch s.Status {
		case interop.Failed:
			c.Failures++
		case interop.Warned:
			c.Warnings++
		}
	}
	return c
}

// counts says whether a step of a check is part of the summary. A protocol that refused access says
// only what was seen about who gets in and that the way there can be read; the refusal itself is the
// result.
func counts(result string, s interop.Step) bool {
	switch result {
	case NotFound:
		return false
	case Refused:
		return s.Name == seccheck.StepIdentity || (s.Name == reach.StepTLS && s.Status == interop.Warned)
	}
	return true
}

func readiness(opts Options) (*Check, error) {
	spec, err := openapi.ParseBytes(opts.Spec, opts.SpecFormat)
	if err != nil {
		return nil, fmt.Errorf("parsing spec: %w", err)
	}
	analysis := agentready.Analyze(spec, opts.Spec)
	data, err := reporting.AgentJSON(analysis, opts.ClrsigVersion)
	if err != nil {
		return nil, err
	}
	failures, warnings, _ := analysis.Counts()
	return &Check{SpecName: opts.SpecName, Name: "Agent readiness", Result: Read, Failures: failures, Warnings: warnings, Readiness: data, Analysis: analysis}, nil
}

// conclude gathers the findings that count and the verdict.
func conclude(r *Report) {
	add := func(check, id string, status interop.Status, detail, fix string) {
		r.Findings = append(r.Findings, Finding{Check: check, CheckID: id, Status: string(status), Detail: detail, Fix: fix})
	}
	answered, refused, unreachable := false, false, false
	for i, c := range r.Checks {
		r.Checks[i].ResultText = c.ResultWords()
		switch c.Result {
		case Answers:
			answered = true
		case Refused, Unspoken:
			refused = true
		case Unreachable:
			unreachable = true
		case Missing:
			add(c.Name, "CS-INTEROP-001", interop.Failed, c.Name+" was expected and did not answer", "Check the address and that the server offers "+c.Name+"; its report below says what was seen.")
		}
		if c.Report != nil {
			for _, s := range c.Report.Steps {
				if counts(c.Result, s) && (s.Status == interop.Failed || s.Status == interop.Warned) {
					add(c.Name, s.CheckID, s.Status, s.Detail, s.Fix)
				}
			}
		}
		if c.Analysis != nil {
			// one line for each check, however many operations it is about
			seen := map[string]bool{}
			for _, f := range c.Analysis.Findings {
				if f.Severity == checks.Note || seen[f.ID] {
					continue
				}
				seen[f.ID] = true
				status := interop.Failed
				if f.Severity == checks.Warning {
					status = interop.Warned
				}
				add(c.Name, f.ID, status, redact.Credentials(f.Title+", such as "+f.Operation), f.Fix)
			}
		}
	}
	if !answered && !refused && !unreachable && !slices.ContainsFunc(r.Checks, func(c Check) bool { return c.Result == Missing }) {
		add("Address", "CS-INTEROP-002", interop.Failed, "no protocol answered: REST, MCP, WebSocket, gRPC and A2A were tried as far as the address allows", "Check the address: an MCP endpoint is often /mcp, and gRPC is host:port.")
	}

	verdict(r)
}

// verdict sums up the findings; a check that could not be made stands before warnings.
func verdict(r *Report) {
	refused := slices.ContainsFunc(r.Checks, func(c Check) bool { return c.Result == Refused || c.Result == Unspoken })
	switch {
	case slices.ContainsFunc(r.Findings, func(f Finding) bool { return f.Status == string(interop.Failed) }):
		r.Verdict = Problems
	case refused:
		r.Verdict = CouldNotCheck
	case len(r.Findings) > 0:
		r.Verdict = Attention
	default:
		r.Verdict = NoProblem
	}
	r.Words = verdictWords[r.Verdict]
}

// ResultWords says what became of a check.
func (c Check) ResultWords() string { return resultWords[c.Result] }

// Markdown is the report for people to read and pass on.
func (r *Report) Markdown() string {
	var b strings.Builder
	cell := func(s string) string { return strings.ReplaceAll(interop.Clean(s), "|", "\\|") }
	fmt.Fprintf(&b, "# Agent Interoperability: %s\n\n**%s** (%s)\n\n| Check | Result | Failures | Warnings |\n|---|---|---|---|\n", cell(r.Target), r.Words, r.Time)
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "| %s | %s | %d | %d |\n", c.Name, c.ResultWords(), c.Failures, c.Warnings)
	}
	if r.Scope != "" {
		fmt.Fprintf(&b, "\n**Scope:** %s\n", cell(r.Scope))
	}
	if r.Compared {
		b.WriteString("\n## Changes since the baseline\n\n")
		if len(r.Changes) == 0 {
			b.WriteString("None.\n")
		}
		for _, c := range r.Changes {
			fmt.Fprintf(&b, "- **%s** %s (%s): %s\n", c.Kind, c.ID, c.Check, cell(c.Text))
		}
	}
	if len(r.Findings) > 0 {
		b.WriteString("\n## Findings\n\n")
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "- **%s** %s (%s): %s Fix: %s\n", f.Status, f.CheckID, f.Check, cell(f.Detail), f.Fix)
		}
	}
	fmt.Fprintf(&b, "\n## Not covered\n\n%s.\n", strings.Join(r.NotCovered, "; "))
	for _, c := range r.Checks {
		var sub string
		switch {
		case c.Report != nil:
			sub = c.Report.Markdown()
		case c.Analysis != nil:
			sub = string(reporting.AgentMarkdown(c.SpecName, c.Analysis))
		}
		// each report sits one level below this one
		b.WriteString("\n---\n\n" + strings.ReplaceAll("\n"+sub, "\n#", "\n##")[1:])
	}
	return b.String()
}

// Endpoints gives what each protocol is spoken to for an address: the URL, empty when the address
// is none, and host:port for gRPC.
func Endpoints(address string) (web, grpc string, plaintext bool, err error) {
	t, err := parse(address)
	return t.url, t.grpc, t.plaintext, err
}
