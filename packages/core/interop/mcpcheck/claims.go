package mcpcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/schemacheck"
)

// StepClaims compares what the server says it has with what answers.
const StepClaims = "Claims"

// StepArguments says which tool arguments another agent cannot fill in.
const StepArguments = "Tool arguments"

func (r *run) claim(capability string, claimed bool, answers, detail string) {
	r.report.Claims = append(r.report.Claims, interop.Claim{Capability: capability, Claimed: claimed, Answers: answers, Detail: detail})
}

// undeclared asks once for a list the server did not say it has. It only reads.
func (r *run) undeclared(s *server, key string) {
	method := key + "/list"
	r.doing("asking for " + key + ", which it does not declare")
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	params, headers := map[string]any{}, r.legacyHeaders(s)
	if s.modern {
		params, headers = modernParams(modernVersion), r.modernHeaders(method, modernVersion)
	}
	a, err := r.post(ctx, 90, method, params, headers)
	if err != nil {
		r.claim(key, false, interop.ClaimUnknown, "")
		return
	}
	var result map[string]json.RawMessage
	var items []json.RawMessage
	if a.message == nil || a.message.Result == nil || json.Unmarshal(a.message.Result, &result) != nil || result[key] == nil || json.Unmarshal(result[key], &items) != nil {
		r.claim(key, false, interop.ClaimFails, "")
		return
	}
	// an empty list is what a polite server without the capability may give
	if len(items) == 0 {
		r.claim(key, false, interop.ClaimFails, "an empty list")
		return
	}
	r.claim(key, false, interop.ClaimHolds, fmt.Sprintf("%d listed although not declared", len(items)))
	r.add(interop.Step{Name: StepClaims, Status: interop.Passed, CheckID: "CS-DISC-002",
		Detail: fmt.Sprintf("it does not declare %s, and %s answers with %d", key, method, len(items))}, time.Now())
}

// schemas checks what the tools take and give.
func (r *run) schemas(tools []ToolDef) {
	var c schemacheck.Checker
	for _, t := range tools {
		var in, out map[string]any
		if json.Unmarshal([]byte(r.hide(string(t.InputSchema))), &in) == nil && in != nil {
			c.Input(t.Name, in, in)
		}
		if json.Unmarshal([]byte(r.hide(string(t.OutputSchema))), &out) == nil && out != nil {
			c.Output(t.Name, out, out)
		}
	}
	r.report.Shapes = c.Shapes()
	for _, step := range c.Steps() {
		r.addLong(step, time.Now())
	}
}

// arguments names the tool arguments that have neither a type nor a description.
func (r *run) arguments(tools []ToolDef) {
	var bare []string
	for _, t := range tools {
		var schema struct {
			Properties map[string]map[string]any `json:"properties"`
		}
		if json.Unmarshal(t.InputSchema, &schema) != nil {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
			p := schema.Properties[name]
			described, _ := p["description"].(string)
			// a reference or a choice of schemas says the type in another place
			typed := p["type"] != nil || p["$ref"] != nil || p["anyOf"] != nil || p["oneOf"] != nil || p["allOf"] != nil || p["enum"] != nil || p["const"] != nil
			if !typed || strings.TrimSpace(described) == "" {
				bare = append(bare, t.Name+"."+name)
			}
		}
	}
	if len(bare) == 0 {
		return
	}
	listed := strings.Join(bare[:min(len(bare), maxFindings)], ", ")
	if rest := len(bare) - maxFindings; rest > 0 {
		listed += fmt.Sprintf(" and %d more", rest)
	}
	r.addLong(interop.Step{Name: StepArguments, Status: interop.Warned, CheckID: "CS-DISC-003",
		Detail: fmt.Sprintf("without a type or a description (%d): %s", len(bare), interop.CleanLong(r.hide(listed))),
		Why:    "Another agent has to guess what to send.", Fix: "Give every argument a type and say what it is."}, time.Now())
}
