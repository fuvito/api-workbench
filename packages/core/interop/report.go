// Package interop is Agent Interoperability: it tests how one agent communicates and says what
// passed, what failed and what was not checked. Each protocol has its own package below this one.
// The rest of the product does not depend on it, so it can become its own application.
package interop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/fuvito/api-workbench/packages/core/checks"
)

// SchemaVersion is the version of the report's JSON shape.
const SchemaVersion = 1

// Status is the outcome of one step.
type Status string

const (
	Passed     Status = "passed"
	Failed     Status = "failed"
	Warned     Status = "warning"
	NotChecked Status = "not-checked"
	// NotApplicable is a step this target does not have, such as DNS for an IP address.
	NotApplicable Status = "not-applicable"
)

// Step is one layer of a check, in the order they run.
type Step struct {
	Name   string `json:"name"`
	Status Status `json:"status"`
	// Detail says what was seen.
	Detail     string `json:"detail"`
	CheckID    string `json:"checkId,omitempty"`
	Why        string `json:"why,omitempty"`
	Fix        string `json:"fix,omitempty"`
	DurationMS int64  `json:"durationMs"`
}

// Note says that a step passed with something worth knowing, which is not that all is well. A
// caller without a credential being refused carries an ID and is simply good. The app applies the
// same rule (lib/interopSteps.ts).
func (s Step) Note() bool {
	return s.Status == Passed && s.CheckID != "" && s.CheckID != "CS-REST-008" && s.CheckID != "CS-WS-008"
}

// Report is what was found out about one target with one protocol.
type Report struct {
	SchemaVersion int    `json:"schemaVersion"`
	Target        string `json:"target"`
	Protocol      string `json:"protocol"`
	Encrypted     bool   `json:"encrypted"`
	Verdict       string `json:"verdict"`
	// Words is the verdict as a sentence.
	Words string `json:"verdictText"`
	// Scope says under what conditions the check was made.
	Scope string `json:"scope,omitempty"`
	Steps []Step `json:"steps"`
	// Versions are the protocol versions found, for protocols that have them.
	Versions *Versions `json:"versions,omitempty"`
	// Calls are the calls the user named, with what came of them.
	Calls []CallResult `json:"calls,omitempty"`
	// Shapes are the data its tools or operations take and give, as their schemas say.
	Shapes []Shape `json:"shapes,omitempty"`
	// Claims are what the target says it can do, against what answers.
	Claims []Claim `json:"claims,omitempty"`
	// Contract is what the target offers, as far as it could be read.
	Contract *Contract `json:"contract,omitempty"`
	// Offer is what the target says it can do, for protocols with tools.
	Offer *Offer `json:"offer,omitempty"`
	// Call is the one method that was called, when one was asked for and sent.
	Call *Call `json:"call,omitempty"`
	// CouldNotCheck says that the target could not be spoken to, so finding nothing proves nothing.
	CouldNotCheck bool `json:"couldNotCheck,omitempty"`
	// NotCovered names what this check never looks at, so a clean report is not read as more
	// than it is.
	NotCovered []string `json:"notCovered"`
}

// Contract lists the services of a target and where that list comes from.
type Contract struct {
	// Source is "files", "descriptor set" or "reflection".
	Source string `json:"source"`
	// Compared says that what the server describes was compared with what the user supplied.
	Compared bool      `json:"compared"`
	Services []Service `json:"services"`
}

// Service is a group of methods.
type Service struct {
	Name    string   `json:"name"`
	Methods []Method `json:"methods"`
}

// Method is one operation that can be called.
type Method struct {
	Name          string `json:"name"`
	Request       string `json:"request"`
	Response      string `json:"response"`
	ClientStreams bool   `json:"clientStreams,omitempty"`
	ServerStreams bool   `json:"serverStreams,omitempty"`
}

// Call is what one call gave back.
type Call struct {
	Method string `json:"method"`
	// Status is the gRPC status name, such as OK or NOT_FOUND.
	Status string `json:"status"`
	// Reply is the reply as JSON with credentials masked, only when it was asked for.
	Reply string `json:"reply,omitempty"`
	// Full is the whole reply, to judge what was expected of it. It is never written out.
	Full string `json:"-"`
}

// Summary is the verdict as a sentence.
func (r *Report) Summary() string { return r.Words }

// Signature is the method as a line of a contract.
func (m Method) Signature() string {
	stream := func(on bool) string {
		if on {
			return "stream "
		}
		return ""
	}
	return fmt.Sprintf("%s(%s%s) returns %s%s", m.Name, stream(m.ClientStreams), m.Request, stream(m.ServerStreams), m.Response)
}

// Fails says whether the report fails a run with the given --fail-on level.
func (r *Report) Fails(failOn checks.Severity) bool {
	if r.CouldNotCheck {
		return true
	}
	for _, s := range r.Steps {
		if s.Status == Failed || (s.Status == Warned && failOn == checks.Warning) {
			return true
		}
	}
	return false
}

// Plain writes JSON one way, however the target spaced or escaped it, so that text is found in it.
// What is not JSON is given as it is.
func Plain(data []byte) string {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return string(data)
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if encoder.Encode(value) != nil {
		return string(data)
	}
	return strings.TrimSpace(out.String())
}

// maxText is the longest piece of the target's own text a report quotes.
const maxText = 300

// Clean makes text that came from the target safe to print: what an agent says about itself is
// untrusted, and a terminal obeys control characters.
func Clean(s string) string {
	s = CleanLong(s)
	if r := []rune(s); len(r) > maxText {
		return string(r[:maxText]) + "…"
	}
	return s
}

// CleanLong is Clean without the shortening, for text that is already limited.
func CleanLong(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
}
