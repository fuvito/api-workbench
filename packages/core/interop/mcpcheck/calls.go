package mcpcheck

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// StepCalls is the name of the steps of the named calls.
const StepCalls = "Calls"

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
	result := interop.CallResult{Tool: interop.Clean(wanted.Tool), Expect: wanted.Expect, Status: interop.Passed, Steps: []interop.Step{}}
	if result.Expect == "" {
		result.Expect = agentfile.ExpectSuccess
	}
	started := time.Now()
	add := func(status interop.Status, id, detail, why, fix string) {
		step := interop.Step{Name: StepCalls, Status: status, CheckID: id, Detail: interop.Clean(redact.Excerpt(r.hide(wanted.Tool+": "+detail), maxReply)), Why: why, Fix: fix}
		result.Steps = append(result.Steps, step)
		r.add(step, started)
		started = time.Now()
		if status == interop.Failed || (status == interop.Warned && result.Status != interop.Failed) {
			result.Status = status
		}
	}
	defer func() { r.report.Calls = append(r.report.Calls, result) }()

	at := slices.IndexFunc(tools, func(t ToolDef) bool { return t.Name == wanted.Tool })
	if complete && at < 0 {
		add(interop.Failed, "CS-CALL-001", "the server lists no such tool", "Nothing was sent.", "Use a name from the list of tools.")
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
	o := r.send(s, wanted.Tool, input)
	if o.content != nil || o.structured != nil {
		result.Reply = r.replyText(o)
	}
	refused := o.status == "tool error" || o.code != 0
	said := o.message
	if said == "" {
		said = o.status
	}
	switch {
	case result.Expect == agentfile.ExpectRefused && refused:
		add(interop.Passed, "", "refused, as expected", "", "")
	case result.Expect == agentfile.ExpectRefused:
		add(interop.Failed, "CS-CALL-001", "expected to be refused, and the answer was "+said, "Something that should not be possible is, or the call did not arrive.", "Refuse it with an error that says why.")
	case o.status != "ok":
		add(interop.Failed, "CS-CALL-001", "expected to succeed, and the answer was "+said, "Another agent does not get what it asked for.", "Read the message; check the input.")
	default:
		if problem, _ := r.holds(tool.OutputSchema, o.structured); problem != "" {
			add(interop.Failed, "CS-CALL-002", problem, "A client that trusts the output schema misreads the result.", "Make the result and the outputSchema agree.")
		}
		if wanted.Contains != "" && !strings.Contains(o.text(), escaped(wanted.Contains)) {
			add(interop.Failed, "CS-CALL-003", fmt.Sprintf("the reply does not contain %q", wanted.Contains), "The tool answered, and not with what you expect.", "Look at the reply.")
		}
		if len(result.Steps) == 0 {
			add(interop.Passed, "", "answered, as expected", "", "")
		}
	}
	if result.Expect == agentfile.ExpectSuccess && o.status != "not sent" {
		r.wrongInput(s, tool, wanted, input, add)
	}
}

// escaped is the text as it appears inside a JSON string.
func escaped(text string) string {
	data, _ := json.Marshal(text)
	return string(data[1 : len(data)-1])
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

func (r *run) wrongInput(s *server, tool ToolDef, wanted agentfile.Call, input map[string]any, add func(interop.Status, string, string, string, string)) {
	var hints struct {
		ReadOnly bool `json:"readOnlyHint"`
	}
	_ = json.Unmarshal(tool.Annotations, &hints)
	skipped := func(why string) {
		add(interop.Passed, "CS-CALL-006", "wrong input was not tried: "+why, "", "")
	}
	if !hints.ReadOnly && !wanted.WrongInput {
		skipped("the server does not mark the tool read-only; tick it on the call if it is safe")
		return
	}
	bad, field, what := spoil(input, tool.InputSchema)
	if bad == nil {
		skipped("the input schema gives nothing to break")
		return
	}
	o := r.send(s, wanted.Tool, bad)
	switch {
	case o.status == "ok":
		add(interop.Failed, "CS-CALL-004", what+" was accepted", "A caller that sends a mistake is not told, and gets an answer to something else.", "Validate the input against the schema and refuse it.")
	case o.status == "timeout" || o.status == "no result" || o.status == "not sent" || o.httpStatus >= http.StatusInternalServerError || o.code == -32603:
		add(interop.Warned, "CS-CALL-005", what+" broke the server: "+o.message, "A caller cannot tell its own mistake from a fault of the server.", "Validate the input and refuse it with a message.")
	case !strings.Contains(strings.ToLower(o.message), strings.ToLower(field)):
		add(interop.Warned, "CS-CALL-005", what+" was refused without naming "+field+": "+o.message, "A caller cannot tell what to correct.", "Say in the error which argument is wrong and why.")
	default:
		add(interop.Passed, "", what+" is refused, and the message names it", "", "")
	}
}
