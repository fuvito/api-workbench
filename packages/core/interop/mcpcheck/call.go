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

// outcome is what came of sending one tools/call.
type outcome struct {
	// status is ok, tool error, error N, timeout, not sent, no result or input required.
	status string
	// httpStatus and code are of the answer.
	httpStatus, code int
	// message is what the server or the tool said about a failure.
	message    string
	content    []json.RawMessage
	structured json.RawMessage
}

// text is everything the result holds, for looking something up in it.
func (o outcome) text() string {
	data, _ := json.Marshal(struct {
		Content           []json.RawMessage `json:"content,omitempty"`
		StructuredContent json.RawMessage   `json:"structuredContent,omitempty"`
	}{o.content, o.structured})
	return string(data)
}

func (r *run) send(s *server, tool string, arguments map[string]any) outcome {
	params := map[string]any{}
	headers := r.legacyHeaders(s)
	if s.modern {
		params = modernParams(modernVersion)
		headers = r.modernHeaders("tools/call", modernVersion)
		headers.Set("Mcp-Name", tool)
	}
	params["name"], params["arguments"] = tool, arguments

	r.doing("waiting for the tool " + interop.Clean(tool))
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	a, err := r.post(ctx, 200, "tools/call", params, headers)
	switch {
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded):
		return outcome{status: "timeout", message: fmt.Sprintf("no reply within %s", r.opts.Timeout)}
	case err != nil:
		return outcome{status: "not sent", message: err.Error()}
	case a.message != nil && a.message.Error != nil:
		return outcome{status: fmt.Sprintf("error %d", a.message.Error.Code), code: a.message.Error.Code, httpStatus: a.status, message: a.what()}
	}
	var result struct {
		ResultType        string            `json:"resultType"`
		Content           []json.RawMessage `json:"content"`
		StructuredContent json.RawMessage   `json:"structuredContent"`
		IsError           bool              `json:"isError"`
	}
	if a.message == nil || a.message.Result == nil || json.Unmarshal(a.message.Result, &result) != nil {
		return outcome{status: "no result", httpStatus: a.status, message: "tools/call was answered with " + a.what()}
	}
	out := outcome{status: "ok", httpStatus: a.status, content: result.Content, structured: result.StructuredContent}
	switch {
	case result.ResultType == "input_required":
		out.status = "input required"
	case result.IsError:
		var first struct {
			Text string `json:"text"`
		}
		if len(result.Content) > 0 {
			_ = json.Unmarshal(result.Content[0], &first)
		}
		out.status, out.message = "tool error", "the tool answered with an error"
		if first.Text != "" {
			out.message += ": " + first.Text
		}
	}
	return out
}

func (r *run) replyText(o outcome) string {
	return interop.CleanLong(r.hide(redact.Excerpt(o.text(), maxReply)))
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

	r.report.Call = &interop.Call{Method: interop.Clean(wanted.Tool)}
	o := r.send(s, wanted.Tool, arguments)
	if o.content != nil || o.structured != nil {
		if wanted.ShowReply {
			r.report.Call.Reply = r.replyText(o)
		}
	}
	switch {
	case o.status == "timeout":
		r.callFailed("CS-MCP-029", o.status, o.message, "A caller with this deadline gets no result, and cannot tell whether the tool ran.", "Give it longer with --timeout, or look at why the tool is slow.", started)
	case o.status == "not sent":
		r.callFailed("CS-MCP-026", o.status, o.message, "The call could not be made.", "Check that the server is running.", started)
	case o.code != 0:
		r.callFailed("CS-MCP-027", o.status, o.message, "The server refused the request itself; the tool did not run as asked.", "Check the arguments against the tool's input schema, and the server's log.", started)
	case o.status == "no result":
		r.callFailed("CS-MCP-026", o.status, o.message, "A client gets no result.", "Answer with a result or a JSON-RPC error.", started)
	case o.status == "input required":
		r.report.Call.Status = o.status
		r.add(interop.Step{Name: StepCall, Status: interop.Warned, CheckID: "CS-MCP-031", Detail: "the server asks for more input before it answers",
			Why: "This check does not answer such a question, so the result is not known.", Fix: "Call the tool from a client that can answer."}, started)
	case o.status == "tool error":
		r.callFailed("CS-MCP-028", o.status, o.message, "The call did not do what was asked.", "Read the message; check the arguments.", started)
	default:
		r.report.Call.Status = "ok"
		var output json.RawMessage
		if at >= 0 {
			output = tools[at].OutputSchema
		}
		r.fits(output, o.structured, len(o.content), started)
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

// fits holds the result against the output schema the tool declares.
func (r *run) fits(output, structured json.RawMessage, parts int, started time.Time) {
	passed := interop.Step{Name: StepCall, Status: interop.Passed, Detail: fmt.Sprintf("the tool answered with %d part(s) of content", parts)}
	problem, checked := r.holds(output, structured)
	switch {
	case problem != "":
		r.callFailed("CS-MCP-030", "ok", problem, "A client that trusts the output schema misreads the result.", "Make the result and the outputSchema agree.", started)
	case len(output) == 0:
		r.add(passed, started)
	case !checked:
		r.add(passed, started)
		r.add(interop.Step{Name: StepCall, Status: interop.NotChecked, CheckID: "CS-MCP-011", Detail: "whether the result fits the outputSchema: this check cannot read that schema"}, time.Now())
	default:
		passed.Detail += " that fits its outputSchema"
		r.add(passed, started)
	}
}

// holds says how a result breaks the tool's output schema. A schema this check cannot read, such
// as one with references, is said to be not checked rather than guessed about.
func (r *run) holds(output, structured json.RawMessage) (problem string, checked bool) {
	if len(output) == 0 {
		return "", false
	}
	if len(structured) == 0 {
		return "the tool declares an outputSchema and gave no structuredContent", true
	}
	var schema openapi3.Schema
	var value any
	// MCP's schemas are JSON Schema 2020-12
	text := string(output)
	if strings.Contains(text, `"$ref"`) || strings.Contains(text, `"$dynamicRef"`) || schema.UnmarshalJSON(output) != nil ||
		schema.Validate(r.ctx, openapi3.IsOpenAPI31OrLater()) != nil || json.Unmarshal(structured, &value) != nil {
		return "", false
	}
	if err := schema.VisitJSON(value, openapi3.EnableJSONSchema2020()); err != nil {
		return "the result does not fit the outputSchema: " + safeReason(err), true
	}
	return "", true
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
