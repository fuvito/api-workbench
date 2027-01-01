package mcpcheck

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// StepCalls is the name of the steps of the named calls.
const StepCalls = interop.StepCalls

// calls makes the calls the user named, and no other.
func (r *run) calls(s *server, tools []ToolDef, complete bool) {
	for _, wanted := range r.opts.Calls {
		if r.ctx.Err() != nil {
			return
		}
		r.one(s, tools, complete, wanted)
	}
}

func (r *run) one(s *server, tools []ToolDef, complete bool, wanted agentfile.Call) {
	c := interop.NewCall(r.report, "mcp", wanted.Tool, wanted.Expect, func(text string) string { return redact.Excerpt(r.hide(text), maxReply) })
	defer c.Done()

	at := slices.IndexFunc(tools, func(t ToolDef) bool { return t.Name == wanted.Tool })
	if complete && at < 0 {
		c.Add(interop.Failed, "CS-CALL-001", "the server lists no such tool", "Nothing was sent.", "Use a name from the list of tools.")
		return
	}
	var tool ToolDef
	if at >= 0 {
		tool = tools[at]
	}
	input := wanted.Input
	if input == nil {
		input = map[string]any{}
	}
	plain := r.headers
	defer func() { r.headers = plain }()
	if wanted.IdempotencyKey {
		r.headers = plain.Clone()
		r.headers.Set(interop.IdempotencyHeader, interop.IdempotencyKey())
	}
	o := r.send(s, wanted.Tool, input)
	if o.content != nil || o.structured != nil {
		c.Result.Reply = r.replyText(o)
	}
	said := o.message
	if said == "" {
		said = o.status
	}
	if c.Refusal((o.status == "tool error" || o.code != 0) && !o.failed(), said) {
		return
	}
	if o.status != "ok" {
		c.Unsuccessful(said)
	} else {
		if problem, _ := r.holds(tool.OutputSchema, o.structured); problem != "" {
			c.Add(interop.Failed, "CS-CALL-002", problem, "A client that trusts the output schema misreads the result.", "Make the result and the outputSchema agree.")
		}
		c.Lacks(o.text(), wanted.Contains)
		if wanted.Again {
			second := r.send(s, wanted.Tool, input)
			said := second.message
			if said == "" {
				said = second.status
			}
			c.Repeated(o.text(), interop.Second{Answered: second.status == "ok", Fault: second.failed(), Said: said, Reply: second.text()}, wanted.Same)
		}
		c.Answered()
	}
	// wrong input is other work than the call, so it does not carry its key
	r.headers = plain
	if o.status != "not sent" {
		r.wrongInput(s, tool, wanted, input, c)
	}
}

// spoil breaks the input in one way: a required field left out, or a value of another type.
func spoil(input map[string]any, schema json.RawMessage) (out map[string]any, field, what string) {
	var s struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Type any `json:"type"`
		} `json:"properties"`
	}
	_ = json.Unmarshal(schema, &s)
	out = maps.Clone(input)
	for _, name := range s.Required {
		if _, ok := out[name]; ok {
			delete(out, name)
			return out, name, "without " + name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
		var wrong any
		switch s.Properties[name].Type {
		case "string":
			wrong = 12345
		case "integer", "number", "boolean":
			wrong = "not-a-" + s.Properties[name].Type.(string)
		case "object", "array":
			wrong = "text"
		default:
			continue
		}
		out[name] = wrong
		return out, name, name + " of the wrong type"
	}
	return nil, "", ""
}

func (r *run) wrongInput(s *server, tool ToolDef, wanted agentfile.Call, input map[string]any, c *interop.CallRecorder) {
	var hints struct {
		ReadOnly bool `json:"readOnlyHint"`
	}
	_ = json.Unmarshal(tool.Annotations, &hints)
	if !hints.ReadOnly && !wanted.WrongInput {
		c.NotTried("the server does not mark the tool read-only; tick it on the call if it is safe")
		return
	}
	bad, field, what := spoil(input, tool.InputSchema)
	if bad == nil {
		c.NotTried("the input schema gives nothing to break")
		return
	}
	o := r.send(s, wanted.Tool, bad)
	c.WrongInput(what, field, o.message, o.status == "ok", o.failed())
}

// failed says that the server failed, rather than refused.
func (o outcome) failed() bool {
	return o.status == "timeout" || o.status == "no result" || o.status == "not sent" || o.httpStatus >= http.StatusInternalServerError || o.code == -32603
}
