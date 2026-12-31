package mcpcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// StepCall is the call of the one tool the user named.
const StepCall = "Call"

// maxReply is how much of a reply a report quotes.
const maxReply = 4000

// CallRequest is the one tool the user chose. Nothing is called without it: what a server says
// about a tool is not proof of what it does.
type CallRequest struct {
	Tool string
	// Arguments is a JSON object; an empty one when nil.
	Arguments []byte
	// Named are arguments as name=value, in place of Arguments. The tool's input schema says
	// whether a value is text.
	Named map[string]string
	// ShowReply puts the reply in the report, with credentials masked. A reply may hold data that
	// must not be kept.
	ShowReply bool
}

// Arguments reads the arguments of a call, which must be a JSON object.
func Arguments(data []byte) (map[string]any, error) {
	out := map[string]any{}
	if len(bytes.TrimSpace(data)) == 0 {
		return out, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&out); err != nil || out == nil || decoder.More() {
		return nil, fmt.Errorf(`the arguments are not a JSON object, such as {"id": "1"}`)
	}
	return out, nil
}

func (r *run) callFailed(id, status, detail, why, fix string, started time.Time) {
	if r.report.Call != nil {
		r.report.Call.Status = status
	}
	r.add(interop.Step{Name: StepCall, Status: interop.Failed, CheckID: id, Detail: redact.Excerpt(r.hide(detail), maxReply), Why: why, Fix: fix}, started)
}

// call calls the chosen tool. tools is the server's list; complete says it was read to its end.
func (r *run) call(s *server, tools []ToolDef, complete bool) {
	started := time.Now()
	wanted := r.opts.Call
	arguments, _ := Arguments(wanted.Arguments)
	at := slices.IndexFunc(tools, func(t ToolDef) bool { return t.Name == wanted.Tool })
	if len(wanted.Named) > 0 {
		var input json.RawMessage
		if at >= 0 {
			input = tools[at].InputSchema
		}
		arguments = named(wanted.Named, input)
	}
	if complete && at < 0 {
		r.callFailed("CS-MCP-026", "", "the server lists no tool "+wanted.Tool, "Nothing was sent, so nothing is known about the tool.", "Use a name from the list of tools.", started)
		return
	}

	params := map[string]any{}
	headers := r.legacyHeaders(s)
	if s.modern {
		params = modernParams(modernVersion)
		headers = r.modernHeaders("tools/call", modernVersion)
		headers.Set("Mcp-Name", wanted.Tool)
	}
	params["name"], params["arguments"] = wanted.Tool, arguments

	r.report.Call = &interop.Call{Method: interop.Clean(wanted.Tool)}
	r.doing("waiting for the tool " + interop.Clean(wanted.Tool))
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	a, err := r.post(ctx, 200, "tools/call", params, headers)
	switch {
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded):
		r.callFailed("CS-MCP-029", "timeout", fmt.Sprintf("no reply within %s", r.opts.Timeout),
			"A caller with this deadline gets no result, and cannot tell whether the tool ran.", "Give it longer with --timeout, or look at why the tool is slow.", started)
		return
	case err != nil:
		r.callFailed("CS-MCP-026", "not sent", err.Error(), "The call could not be made.", "Check that the server is running.", started)
		return
	case a.message != nil && a.message.Error != nil:
		r.callFailed("CS-MCP-027", fmt.Sprintf("error %d", a.message.Error.Code), a.what(),
			"The server refused the request itself; the tool did not run as asked.", "Check the arguments against the tool's input schema, and the server's log.", started)
		return
	}

	var result struct {
		ResultType        string            `json:"resultType"`
		Content           []json.RawMessage `json:"content"`
		StructuredContent json.RawMessage   `json:"structuredContent"`
		IsError           bool              `json:"isError"`
	}
	if a.message == nil || a.message.Result == nil || json.Unmarshal(a.message.Result, &result) != nil {
		r.callFailed("CS-MCP-026", "no result", "tools/call was answered with "+a.what(), "A client gets no result.", "Answer with a result or a JSON-RPC error.", started)
		return
	}
	if r.opts.Call.ShowReply {
		shown, _ := json.Marshal(struct {
			Content           []json.RawMessage `json:"content,omitempty"`
			StructuredContent json.RawMessage   `json:"structuredContent,omitempty"`
		}{result.Content, result.StructuredContent})
		r.report.Call.Reply = interop.CleanLong(r.hide(redact.Excerpt(string(shown), maxReply)))
	}

	switch {
	case result.ResultType == "input_required":
		r.report.Call.Status = "input required"
		r.add(interop.Step{Name: StepCall, Status: interop.Warned, CheckID: "CS-MCP-031", Detail: "the server asks for more input before it answers",
			Why: "This check does not answer such a question, so the result is not known.", Fix: "Call the tool from a client that can answer."}, started)
	case result.IsError:
		var first struct {
			Text string `json:"text"`
		}
		if len(result.Content) > 0 {
			_ = json.Unmarshal(result.Content[0], &first)
		}
		detail := "the tool answered with an error"
		if first.Text != "" {
			detail += ": " + first.Text
		}
		r.callFailed("CS-MCP-028", "tool error", detail, "The call did not do what was asked.", "Read the message; check the arguments.", started)
	default:
		r.report.Call.Status = "ok"
		var output json.RawMessage
		if at >= 0 {
			output = tools[at].OutputSchema
		}
		r.fits(output, result.StructuredContent, len(result.Content), started)
	}
}

// named types each value by what the input schema declares for it.
func named(values map[string]string, input json.RawMessage) map[string]any {
	var schema struct {
		Properties map[string]struct {
			Type any `json:"type"`
		} `json:"properties"`
	}
	_ = json.Unmarshal(input, &schema)
	out := map[string]any{}
	for name, value := range values {
		kind := schema.Properties[name].Type
		// with a choice of types, text wins: it is what was typed
		list, _ := kind.([]any)
		out[name] = interop.Named(value, kind == nil || kind == "string" || slices.Contains(list, any("string")))
	}
	return out
}

// fits holds the result against the output schema the tool declares. A schema this check cannot
// read, such as one with references, is said to be not checked rather than guessed about.
func (r *run) fits(output, structured json.RawMessage, parts int, started time.Time) {
	passed := interop.Step{Name: StepCall, Status: interop.Passed, Detail: fmt.Sprintf("the tool answered with %d part(s) of content", parts)}
	if len(output) == 0 {
		r.add(passed, started)
		return
	}
	broken := func(detail string) {
		r.callFailed("CS-MCP-030", "ok", detail, "A client that trusts the output schema misreads the result.", "Make the result and the outputSchema agree.", started)
	}
	if len(structured) == 0 {
		broken("the tool declares an outputSchema and gave no structuredContent")
		return
	}
	var schema openapi3.Schema
	var value any
	// MCP's schemas are JSON Schema 2020-12
	text := string(output)
	if strings.Contains(text, `"$ref"`) || strings.Contains(text, `"$dynamicRef"`) || schema.UnmarshalJSON(output) != nil ||
		schema.Validate(r.ctx, openapi3.IsOpenAPI31OrLater()) != nil || json.Unmarshal(structured, &value) != nil {
		r.add(passed, started)
		r.add(interop.Step{Name: StepCall, Status: interop.NotChecked, CheckID: "CS-MCP-011", Detail: "whether the result fits the outputSchema: this check cannot read that schema"}, time.Now())
		return
	}
	if err := schema.VisitJSON(value, openapi3.EnableJSONSchema2020()); err != nil {
		message := safeReason(err)
		broken("the result does not fit the outputSchema: " + message)
		return
	}
	passed.Detail += " that fits its outputSchema"
	r.add(passed, started)
}

var reSchemaReason = regexp.MustCompile(`at '([^']*)': (got \w+, want [\w ]+|missing propert[^\n]*)`)

// safeReason says where and why from the validator's text, keeping only reasons that quote no value:
// the result may hold anything, and the report did not ask for it.
func safeReason(err error) string {
	var out []string
	for _, m := range reSchemaReason.FindAllStringSubmatch(err.Error(), 5) {
		at := m[1]
		if at == "" {
			at = "the result"
		}
		if reason := at + ": " + m[2]; !slices.Contains(out, reason) {
			out = append(out, reason)
		}
	}
	if len(out) == 0 {
		return "a rule of the schema is broken (--show-reply shows the result)"
	}
	return strings.Join(out, "; ")
}
