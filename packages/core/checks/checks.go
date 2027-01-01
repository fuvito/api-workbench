// Package checks is the list of checks Clear Signal runs, as data: each has a stable ID, a title and
// a default severity. The IDs are the ones in the catalog of what is checked (Help, What We Check,
// apps/desktop/wails/help/what-we-check.md); tests keep the code, this list and that document
// in agreement.
package checks

import (
	"fmt"
	"sort"
	"sync"
)

// Severity says what a finding does to the run.
type Severity string

const (
	// Failure changes the exit code.
	Failure Severity = "failure"
	// Warning is reported and counted but does not change the exit code unless asked.
	Warning Severity = "warning"
	// Note is information: something was not checked, or is worth knowing.
	Note Severity = "note"
)

// Areas group checks by what they look at.
const (
	AreaResponse   = "response"
	AreaRequest    = "request"
	AreaRun        = "run"
	AreaProbe      = "probe"
	AreaNotChecked = "not-checked"
	AreaSpec       = "spec"
	AreaAgent      = "agent"
	AreaInterop    = "interop"
)

// Check is one thing Clear Signal can report.
type Check struct {
	ID       string
	Title    string
	Severity Severity
	Area     string
}

var all = []Check{
	{"CS-RESP-001", "Undeclared response status", Failure, AreaResponse},
	{"CS-RESP-002", "Wrong response Content-Type", Failure, AreaResponse},
	{"CS-RESP-003", "Required response header not sent", Failure, AreaResponse},
	{"CS-RESP-004", "Response header of the wrong type", Failure, AreaResponse},
	{"CS-RESP-005", "Required body field missing", Failure, AreaResponse},
	{"CS-RESP-006", "Body field of the wrong type", Failure, AreaResponse},
	{"CS-RESP-007", "Value outside the declared constraints", Failure, AreaResponse},
	{"CS-RESP-008", "Body is not valid JSON, or is empty", Failure, AreaResponse},
	{"CS-RESP-009", "Body matches no oneOf / anyOf branch", Failure, AreaResponse},
	{"CS-RESP-010", "Undeclared extra property", Failure, AreaResponse},
	{"CS-RESP-011", "writeOnly property in a response", Failure, AreaResponse},
	{"CS-RESP-012", "Body media type that cannot be read", Note, AreaNotChecked},
	{"CS-RESP-013", "Response longer than the read limit", Failure, AreaResponse},
	{"CS-RESP-014", "Response slower than the limit", Failure, AreaResponse},
	{"CS-RESP-015", "Number beyond a 64-bit float", Failure, AreaResponse},

	{"CS-REQ-001", "Request parameter does not fit", Failure, AreaRequest},
	{"CS-REQ-002", "Request body does not fit", Failure, AreaRequest},

	{"CS-RUN-001", "Not sent: no value for a placeholder", Failure, AreaRun},
	{"CS-RUN-002", "Not sent: a dynamic value failed", Failure, AreaRun},
	{"CS-RUN-003", "No response", Failure, AreaRun},
	{"CS-RUN-057", "Not checked: the server does not have the spec's example", Failure, AreaRun},

	{"CS-PROBE-001", "Missing required field accepted", Failure, AreaProbe},
	{"CS-PROBE-002", "Wrong field type accepted", Failure, AreaProbe},
	{"CS-PROBE-003", "Missing required query parameter or header accepted", Failure, AreaProbe},
	{"CS-PROBE-004", "Missing credentials accepted", Failure, AreaProbe},
	{"CS-PROBE-006", "A probe got no answer", Failure, AreaProbe},
	{"CS-PROBE-007", "A probe refused, maybe for another reason", Warning, AreaProbe},
	{"CS-PROBE-008", "A probe not checked: rate limited", Warning, AreaProbe},

	{"CS-SPEC-001", "Operation without an operationId", Warning, AreaSpec},
	{"CS-SPEC-002", "Required property that is not declared", Failure, AreaSpec},
	{"CS-SPEC-003", "Example or default that does not fit its schema", Warning, AreaSpec},
	{"CS-SPEC-005", "Paths that differ only in a parameter name", Warning, AreaSpec},
	{"CS-SPEC-006", "Document that breaks the OpenAPI rules", Failure, AreaSpec},
	{"CS-SPEC-007", "Component nothing refers to", Note, AreaSpec},
	{"CS-SPEC-008", "Success response without a schema", Note, AreaSpec},
	{"CS-SPEC-009", "Secured operation without a 401 or 403", Note, AreaSpec},
	{"CS-SPEC-011", "Pattern that cannot be checked", Warning, AreaSpec},
	{"CS-SPEC-012", "Schema keyword that is not read", Warning, AreaSpec},

	{"CS-AGENT-001", "Generic operationId", Warning, AreaAgent},
	{"CS-AGENT-002", "Operation without a summary", Warning, AreaAgent},
	{"CS-AGENT-003", "Operation without a useful description", Warning, AreaAgent},
	{"CS-AGENT-004", "Parameter without a description", Warning, AreaAgent},
	{"CS-AGENT-005", "Parameter without a type", Warning, AreaAgent},
	{"CS-AGENT-006", "Free-form object input", Warning, AreaAgent},
	{"CS-AGENT-007", "Page size or limit without a maximum", Note, AreaAgent},
	{"CS-AGENT-008", "Identifier without a format or pattern", Note, AreaAgent},
	{"CS-AGENT-009", "Deeply nested input", Note, AreaAgent},
	{"CS-AGENT-010", "Operations that look alike", Note, AreaAgent},
	{"CS-AGENT-011", "Path parameter without a description", Note, AreaAgent},
	{"CS-AGENT-012", "No error response documented", Warning, AreaAgent},
	{"CS-AGENT-013", "Date or time without a format", Note, AreaAgent},
	{"CS-AGENT-014", "List without a limit or page parameter", Note, AreaAgent},
	{"CS-AGENT-015", "Data change without security", Failure, AreaAgent},
	{"CS-AGENT-016", "Method and body or status contradict each other", Failure, AreaAgent},
	{"CS-AGENT-017", "Destructive operation without its effect described", Note, AreaAgent},
	{"CS-AGENT-018", "Input that takes an address", Warning, AreaAgent},
	{"CS-AGENT-019", "File upload or download", Note, AreaAgent},
	{"CS-AGENT-020", "Bulk operation", Note, AreaAgent},
	{"CS-AGENT-021", "POST without idempotency information", Note, AreaAgent},
	{"CS-AGENT-022", "Accepted (202) without a way to see the outcome", Note, AreaAgent},

	{"CS-INTEROP-001", "An expected protocol did not answer", Failure, AreaInterop},
	{"CS-INTEROP-002", "No protocol answered", Failure, AreaInterop},
	{"CS-INTEROP-003", "A protocol stopped answering", Failure, AreaInterop},
	{"CS-INTEROP-004", "A protocol version is gone", Failure, AreaInterop},
	{"CS-INTEROP-005", "A tool, skill or method is gone", Failure, AreaInterop},
	{"CS-INTEROP-006", "A tool or method changed so that a caller can break", Failure, AreaInterop},
	{"CS-INTEROP-007", "Access became open", Failure, AreaInterop},
	{"CS-INTEROP-008", "Something was added or changed", Note, AreaInterop},
	{"CS-INTEROP-009", "Fixed since the baseline, or not compared", Note, AreaInterop},
	{"CS-GRPC-001", "Host name not resolved", Failure, AreaInterop},
	{"CS-GRPC-002", "No TCP connection", Failure, AreaInterop},
	{"CS-GRPC-003", "TLS handshake failed", Failure, AreaInterop},
	{"CS-GRPC-004", "HTTP/2 not offered", Failure, AreaInterop},
	{"CS-GRPC-005", "Does not answer as gRPC", Failure, AreaInterop},
	{"CS-GRPC-006", "Certificate that expires within 30 days", Warning, AreaInterop},
	{"CS-GRPC-007", "Connection not encrypted", Warning, AreaInterop},
	{"CS-GRPC-008", "Not checked: an earlier step gave nothing to go on", Note, AreaInterop},
	{"CS-GRPC-009", "Not checked: no server reflection", Note, AreaInterop},
	{"CS-GRPC-010", "Not checked: no contract", Note, AreaInterop},
	{"CS-GRPC-011", "Service or method of the contract not on the server", Failure, AreaInterop},
	{"CS-GRPC-012", "Method or message differs from the contract", Failure, AreaInterop},
	{"CS-GRPC-013", "Field with another name", Warning, AreaInterop},
	{"CS-GRPC-014", "Server offers more than the contract", Note, AreaInterop},
	{"CS-GRPC-015", "The call could not be made", Failure, AreaInterop},
	{"CS-GRPC-016", "Call ended with an error status", Failure, AreaInterop},
	{"CS-GRPC-017", "No reply before the deadline", Failure, AreaInterop},
	{"CS-GRPC-018", "Reply does not fit the contract", Failure, AreaInterop},
	{"CS-GRPC-019", "Reply carries data the contract does not describe", Warning, AreaInterop},
	{"CS-GRPC-020", "Server says it is not serving", Warning, AreaInterop},
	{"CS-GRPC-021", "Health service listed and not answering", Warning, AreaInterop},
	{"CS-GRPC-022", "Field type differs and still reads on the wire", Warning, AreaInterop},
	{"CS-MCP-001", "Host name not resolved", Failure, AreaInterop},
	{"CS-MCP-002", "No TCP connection", Failure, AreaInterop},
	{"CS-MCP-003", "TLS handshake failed", Failure, AreaInterop},
	{"CS-MCP-004", "Does not answer as MCP", Failure, AreaInterop},
	{"CS-MCP-005", "Old HTTP+SSE transport", Failure, AreaInterop},
	{"CS-MCP-006", "Certificate that expires within 30 days", Warning, AreaInterop},
	{"CS-MCP-007", "Connection not encrypted", Warning, AreaInterop},
	{"CS-MCP-008", "The newest version is refused", Failure, AreaInterop},
	{"CS-MCP-009", "Unknown protocol version", Warning, AreaInterop},
	{"CS-MCP-010", "Missing method not refused as such", Warning, AreaInterop},
	{"CS-MCP-011", "Not checked: an earlier step gave nothing to go on", Note, AreaInterop},
	{"CS-MCP-012", "Answers without a credential", Note, AreaInterop},
	{"CS-MCP-013", "Does not say where to sign in", Warning, AreaInterop},
	{"CS-MCP-014", "Access refused", Failure, AreaInterop},
	{"CS-MCP-015", "Foreign web origin accepted", Warning, AreaInterop},
	{"CS-MCP-016", "A list cannot be read", Failure, AreaInterop},
	{"CS-MCP-017", "Tools cannot be told apart by name", Failure, AreaInterop},
	{"CS-MCP-018", "Tool without an input schema", Failure, AreaInterop},
	{"CS-MCP-019", "Tool schema not quite right", Warning, AreaInterop},
	{"CS-MCP-020", "Tool without a description", Warning, AreaInterop},
	{"CS-MCP-021", "No safety hint on a tool", Note, AreaInterop},
	{"CS-MCP-022", "Tool of the saved list is gone", Failure, AreaInterop},
	{"CS-MCP-023", "Tool changed so that a caller can break", Failure, AreaInterop},
	{"CS-MCP-024", "Tool changed", Warning, AreaInterop},
	{"CS-MCP-025", "New tool", Note, AreaInterop},
	{"CS-MCP-026", "The tool call could not be made", Failure, AreaInterop},
	{"CS-MCP-027", "Tool call refused with an error", Failure, AreaInterop},
	{"CS-MCP-028", "Tool answered with an error", Failure, AreaInterop},
	{"CS-MCP-029", "No tool reply before the deadline", Failure, AreaInterop},
	{"CS-MCP-030", "Result does not fit the output schema", Failure, AreaInterop},
	{"CS-MCP-031", "Tool asks for more input", Warning, AreaInterop},

	{"CS-A2A-001", "Host name not resolved", Failure, AreaInterop},
	{"CS-A2A-002", "No TCP connection", Failure, AreaInterop},
	{"CS-A2A-003", "TLS handshake failed", Failure, AreaInterop},
	{"CS-A2A-004", "No agent card", Failure, AreaInterop},
	{"CS-A2A-005", "Agent card cannot be read", Failure, AreaInterop},
	{"CS-A2A-006", "Certificate that expires within 30 days", Warning, AreaInterop},
	{"CS-A2A-007", "Connection not encrypted", Warning, AreaInterop},
	{"CS-A2A-008", "Required card fields missing", Failure, AreaInterop},
	{"CS-A2A-009", "Card only at the old path", Warning, AreaInterop},
	{"CS-A2A-010", "Skills missing or undescribed", Warning, AreaInterop},
	{"CS-A2A-011", "Interface on another host", Warning, AreaInterop},
	{"CS-A2A-012", "Interface not encrypted", Warning, AreaInterop},
	{"CS-A2A-013", "No interface this check speaks", Note, AreaInterop},
	{"CS-A2A-014", "Does not answer as A2A", Failure, AreaInterop},
	{"CS-A2A-015", "Missing task not reported as such", Warning, AreaInterop},
	{"CS-A2A-016", "Access refused", Failure, AreaInterop},
	{"CS-A2A-017", "Open although the card asks callers to sign in", Warning, AreaInterop},
	{"CS-A2A-018", "Does not say how to sign in", Warning, AreaInterop},
	{"CS-A2A-019", "Answers without a credential", Note, AreaInterop},
	{"CS-A2A-020", "Agent card not signed", Note, AreaInterop},
	{"CS-A2A-021", "Not checked: an earlier step gave nothing to go on", Note, AreaInterop},
	{"CS-A2A-022", "The message was not sent", Failure, AreaInterop},
	{"CS-A2A-023", "Message refused or reply unreadable", Failure, AreaInterop},
	{"CS-A2A-024", "Task ended without success", Failure, AreaInterop},
	{"CS-A2A-025", "No reply before the deadline", Failure, AreaInterop},
	{"CS-A2A-026", "Task not finished", Warning, AreaInterop},
	{"CS-A2A-027", "Extended agent card given without a credential", Warning, AreaInterop},

	{"CS-DISC-001", "A claimed capability is not there", Failure, AreaInterop},
	{"CS-DISC-002", "Answers to what it does not declare", Note, AreaInterop},
	{"CS-DISC-003", "Tool argument without type or description", Warning, AreaInterop},
	{"CS-DISC-004", "Skill without examples or tags", Note, AreaInterop},
	{"CS-DISC-005", "No input type a caller can send", Warning, AreaInterop},

	{"CS-REST-001", "Host name not found", Failure, AreaInterop},
	{"CS-REST-002", "Connection failed", Failure, AreaInterop},
	{"CS-REST-003", "TLS failed", Failure, AreaInterop},
	{"CS-REST-004", "No HTTP answer", Failure, AreaInterop},
	{"CS-REST-006", "Certificate expires soon", Warning, AreaInterop},
	{"CS-REST-007", "Connection not encrypted", Warning, AreaInterop},
	{"CS-REST-008", "Refuses a caller without a credential", Note, AreaInterop},
	{"CS-REST-009", "Answers without a credential", Note, AreaInterop},
	{"CS-REST-010", "401 without WWW-Authenticate", Warning, AreaInterop},
	{"CS-REST-011", "Refused although headers were given", Failure, AreaInterop},
	{"CS-REST-012", "A missing path is answered as if it existed", Warning, AreaInterop},
	{"CS-REST-013", "An error has no readable body", Warning, AreaInterop},
	{"CS-REST-014", "Says how it is built", Warning, AreaInterop},
	{"CS-REST-015", "No OpenAPI spec found", Note, AreaInterop},
	{"CS-REST-016", "Not checked", Note, AreaInterop},
	{"CS-REST-017", "Answers with a redirect", Note, AreaInterop},
	{"CS-REST-018", "Answers with a server error", Warning, AreaInterop},
	{"CS-WS-001", "Host name not found", Failure, AreaInterop},
	{"CS-WS-002", "Connection failed", Failure, AreaInterop},
	{"CS-WS-003", "TLS failed", Failure, AreaInterop},
	{"CS-WS-004", "Did not switch to WebSocket", Failure, AreaInterop},
	{"CS-WS-005", "Opening handshake answered wrongly", Failure, AreaInterop},
	{"CS-WS-006", "Certificate expires soon", Warning, AreaInterop},
	{"CS-WS-007", "Connection not encrypted", Warning, AreaInterop},
	{"CS-WS-008", "Refuses a caller without a credential", Note, AreaInterop},
	{"CS-WS-009", "Opens without a credential", Note, AreaInterop},
	{"CS-WS-010", "A foreign web page is accepted", Warning, AreaInterop},
	{"CS-WS-011", "Access refused", Failure, AreaInterop},
	{"CS-WS-012", "A ping is not answered", Warning, AreaInterop},
	{"CS-WS-013", "A close is not answered", Warning, AreaInterop},
	{"CS-WS-014", "Subprotocol not agreed", Failure, AreaInterop},
	{"CS-WS-015", "No reply to the message", Warning, AreaInterop},
	{"CS-WS-016", "Not checked", Note, AreaInterop},

	{"CS-SCHEMA-001", "A schema contradicts itself", Failure, AreaInterop},
	{"CS-SCHEMA-002", "A reference leads nowhere", Failure, AreaInterop},
	{"CS-SCHEMA-003", "A reference to another document", Warning, AreaInterop},
	{"CS-SCHEMA-004", "An input with several shapes", Warning, AreaInterop},
	{"CS-SCHEMA-005", "A date or time that can be read two ways", Warning, AreaInterop},
	{"CS-SCHEMA-006", "A whole number as identifier", Note, AreaInterop},
	{"CS-SCHEMA-007", "Neither plain text nor JSON", Note, AreaInterop},
	{"CS-SCHEMA-008", "Schema not read to its end", Note, AreaInterop},

	{"CS-SEC-001", "A made-up token is accepted", Failure, AreaInterop},
	{"CS-SEC-002", "The sign-in information cannot be used", Warning, AreaInterop},
	{"CS-SEC-003", "No PKCE with S256", Warning, AreaInterop},
	{"CS-SEC-004", "A scheme the card does not define", Warning, AreaInterop},
	{"CS-SEC-005", "Your token is not signed", Failure, AreaInterop},
	{"CS-SEC-006", "Your token has expired", Failure, AreaInterop},
	{"CS-SEC-007", "Your token is weak", Note, AreaInterop},
	{"CS-SEC-008", "Identity not checked", Note, AreaInterop},
	{"CS-SEC-009", "Open without a credential (gRPC)", Note, AreaInterop},

	{"CS-CALL-001", "A call did not end as expected", Failure, AreaInterop},
	{"CS-CALL-002", "The reply does not fit its schema", Failure, AreaInterop},
	{"CS-CALL-003", "The reply lacks the expected text", Failure, AreaInterop},
	{"CS-CALL-004", "Wrong input is accepted", Failure, AreaInterop},
	{"CS-CALL-005", "Wrong input is refused badly", Warning, AreaInterop},
	{"CS-CALL-006", "Wrong input was not tried", Note, AreaInterop},
	{"CS-CALL-007", "A task is still running", Warning, AreaInterop},
	{"CS-LIFE-001", "A made-up session ID is served", Failure, AreaInterop},
	{"CS-LIFE-002", "A closed session is still served", Failure, AreaInterop},
	{"CS-LIFE-003", "Cancelling a missing task is not refused as such", Warning, AreaInterop},
	{"CS-LIFE-004", "A broken message is not clearly refused", Warning, AreaInterop},
	{"CS-LIFE-005", "No answer after a broken message", Failure, AreaInterop},
	{"CS-LIFE-006", "Lifecycle not checked", Note, AreaInterop},
	{"CS-LIFE-007", "A repeated call fails", Failure, AreaInterop},
	{"CS-LIFE-008", "A repeated call is done twice", Failure, AreaInterop},
	{"CS-LIFE-009", "A repeated call was not compared", Note, AreaInterop},
	{"CS-LIFE-010", "A running task cannot be cancelled, without saying why", Warning, AreaInterop},
	{"CS-LIFE-011", "A cancelled task completes after all", Failure, AreaInterop},
	{"CS-LIFE-012", "A finished task is cancelled without an error", Warning, AreaInterop},
	{"CS-LIFE-013", "Cancel not tried on a running task", Note, AreaInterop},
	{"CS-LIFE-014", "A rate limit answer does not say when to try again", Warning, AreaInterop},

	{"CS-NC-001", "Path not in the spec", Note, AreaNotChecked},
	{"CS-NC-002", "No response content declared", Note, AreaNotChecked},
	{"CS-NC-003", "Binary or schema-less media type", Note, AreaNotChecked},
	{"CS-NC-004", "Spec validation turned off for the step", Note, AreaNotChecked},
	{"CS-NC-005", "Scenario has no spec", Note, AreaNotChecked},
	{"CS-NC-006", "The step did not complete", Note, AreaNotChecked},
	{"CS-NC-007", "Operation skipped by a filter or read-only", Note, AreaNotChecked},
	{"CS-NC-008", "Response without a Content-Type", Note, AreaNotChecked},
	{"CS-NC-009", "Declared media type without a decoder", Note, AreaNotChecked},
	{"CS-NC-010", "Pattern that cannot be read", Note, AreaNotChecked},
}

var (
	mu   sync.RWMutex
	byID = index()
)

func index() map[string]Check {
	m := make(map[string]Check, len(all))
	for _, c := range all {
		m[c.ID] = c
	}
	return m
}

// All returns every check, sorted by ID. The result is a copy.
func All() []Check {
	out := append([]Check(nil), all...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ByID finds a check by its ID.
func ByID(id string) (Check, bool) {
	mu.RLock()
	defer mu.RUnlock()
	c, ok := byID[id]
	return c, ok
}

// SeverityOf is the default severity of a check. An ID that is not in the list (a violation that
// is not recognised has none) is a failure, so nothing that failed before can pass by accident.
func SeverityOf(id string) Severity {
	mu.RLock()
	defer mu.RUnlock()
	if c, ok := byID[id]; ok {
		return c.Severity
	}
	return Failure
}

// WithSeverity changes the severity of one check until the returned function is called. It is for
// tests and for a later per-project setting; the severities in the list are the defaults. An
// unknown ID is ignored.
func WithSeverity(id string, s Severity) (restore func()) {
	mu.Lock()
	defer mu.Unlock()
	old, ok := byID[id]
	if !ok {
		return func() {}
	}
	c := old
	c.Severity = s
	byID[id] = c
	return func() {
		mu.Lock()
		defer mu.Unlock()
		byID[id] = old
	}
}

// ParseFailOn reads the value of a --fail-on option for conformance runs: failure (the default
// when empty) or warning. A note never fails a run, so it is not accepted.
func ParseFailOn(s string) (Severity, error) {
	switch s {
	case "", string(Failure):
		return Failure, nil
	case string(Warning):
		return Warning, nil
	}
	return "", fmt.Errorf("--fail-on %q is not valid for conform: use failure (the default) or warning", s)
}
