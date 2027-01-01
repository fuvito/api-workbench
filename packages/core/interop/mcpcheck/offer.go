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
)

// The names of the steps about what the server offers.
const (
	StepTools       = "Tools"
	StepResources   = "Resources"
	StepPrompts     = "Prompts"
	StepDefinitions = "Tool definitions"
	// StepCompare compares the tools with a saved list; there is one step for each difference.
	StepCompare = "Tools vs saved list"
)

const (
	maxPages = 100
	maxItems = 2000
	// maxFindings is how many findings of one kind are listed one by one.
	maxFindings = 50
)

// ToolDef is a tool as the server describes it, the form a saved list keeps.
type ToolDef struct {
	Name         string          `json:"name"`
	Description  string          `json:"description,omitempty"`
	InputSchema  json.RawMessage `json:"inputSchema,omitempty"`
	OutputSchema json.RawMessage `json:"outputSchema,omitempty"`
	Annotations  json.RawMessage `json:"annotations,omitempty"`
}

// offer asks for everything the server says it has.
func (r *run) offer(s *server) {
	r.report.Offer = &interop.Offer{Tools: []interop.Tool{}, Resources: []string{}, Prompts: []string{}}

	var tools []ToolDef
	raw, ok := r.list(s, StepTools, "tools")
	if ok {
		tools = make([]ToolDef, len(raw))
		for i, item := range raw {
			_ = json.Unmarshal(item, &tools[i])
		}
		r.definitions(tools)
		r.arguments(tools)
		r.schemas(tools)
		for _, t := range tools {
			r.report.Offer.Tools = append(r.report.Offer.Tools, r.shown(t))
		}
		if r.opts.Listed != nil {
			r.opts.Listed(r.masked(tools))
		}
		if r.opts.Expect != nil {
			r.compare(tools)
		}
	}
	if r.opts.Call != nil {
		r.call(s, tools, ok)
	}
	r.calls(s, tools, ok)
	for _, kind := range []struct {
		step, key string
		into      *[]string
	}{{StepResources, "resources", &r.report.Offer.Resources}, {StepPrompts, "prompts", &r.report.Offer.Prompts}} {
		items, ok := r.list(s, kind.step, kind.key)
		if !ok {
			continue
		}
		for _, item := range items {
			var named struct {
				Name string `json:"name"`
				URI  string `json:"uri"`
			}
			_ = json.Unmarshal(item, &named)
			line := named.Name
			if named.URI != "" {
				line = strings.TrimSpace(named.Name + " " + named.URI)
			}
			*kind.into = append(*kind.into, interop.Clean(r.hide(line)))
		}
	}
}

// masked is the list without the credentials a server may repeat in it, as it is safe to keep.
func (r *run) masked(tools []ToolDef) []ToolDef {
	data, err := json.Marshal(tools)
	out := []ToolDef{}
	if err != nil || json.Unmarshal([]byte(r.hide(string(data))), &out) != nil {
		return []ToolDef{}
	}
	return out
}

// list reads every page of one of the three lists. key is the capability, the method's first part
// and the field of the result. ok is false when the list is not there or not complete.
func (r *run) list(s *server, step, key string) (items []json.RawMessage, ok bool) {
	started := time.Now()
	if _, declared := s.capabilities[key]; !declared {
		r.add(interop.Step{Name: step, Status: interop.NotApplicable, Detail: "the server says it has no " + key}, started)
		r.undeclared(s, key)
		return nil, false
	}
	answers := interop.ClaimFails
	defer func() { r.claim(key, true, answers, "") }()
	failed := func(detail string) ([]json.RawMessage, bool) {
		r.add(interop.Step{
			Name: step, Status: interop.Failed, CheckID: "CS-MCP-016", Detail: detail,
			Why: "The server says it has " + key + ", and a client cannot read the list.",
			Fix: "Answer " + key + "/list with a " + key + " array, and end the pages with no nextCursor.",
		}, started)
		return nil, false
	}
	method := key + "/list"
	seen := map[string]bool{}
	var cursor *string
	for page := 0; ; page++ {
		if page == 0 {
			r.doing("listing " + key)
		} else {
			r.doing(fmt.Sprintf("listing %s, page %d", key, page+1))
		}
		ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
		var a answer
		var err error
		params := map[string]any{}
		headers := r.legacyHeaders
		if s.modern {
			params = modernParams(modernVersion)
			headers = func(*server) httpHeader { return r.modernHeaders(method, modernVersion) }
		}
		if cursor != nil {
			params["cursor"] = *cursor
		}
		a, err = r.post(ctx, 100+page, method, params, headers(s))
		cancel()
		if err != nil {
			return failed(err.Error())
		}
		var result map[string]json.RawMessage
		if a.message == nil || a.message.Result == nil || json.Unmarshal(a.message.Result, &result) != nil {
			return failed(method + " was answered with " + a.what())
		}
		var batch []json.RawMessage
		if json.Unmarshal(result[key], &batch) != nil || result[key] == nil {
			return failed(method + " gave no " + key + " array")
		}
		items = append(items, batch...)
		var next *string
		_ = json.Unmarshal(result["nextCursor"], &next)
		if next == nil {
			break
		}
		// an empty cursor is a valid one; the same cursor twice would never end
		if seen[*next] {
			return failed("the pages do not end: the same nextCursor came twice")
		}
		seen[*next] = true
		if page+1 >= maxPages || len(items) > maxItems {
			r.add(interop.Step{Name: step, Status: interop.NotChecked, CheckID: "CS-MCP-011", Detail: fmt.Sprintf("more than %d %s: the list was not read to its end", len(items), key)}, started)
			answers = interop.ClaimUnknown
			return nil, false
		}
		cursor = next
	}
	r.add(interop.Step{Name: step, Status: interop.Passed, Detail: fmt.Sprintf("%d listed", len(items))}, started)
	answers = interop.ClaimHolds
	return items, true
}

func (r *run) shown(t ToolDef) interop.Tool {
	out := interop.Tool{Name: interop.Clean(r.hide(t.Name)), Description: interop.Clean(r.hide(t.Description))}
	schema := parseSchema(t.InputSchema)
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		if slices.Contains(schema.Required, name) {
			name += "*"
		}
		out.Arguments = append(out.Arguments, interop.Clean(r.hide(name)))
	}
	var hints struct {
		ReadOnly *bool `json:"readOnlyHint"`
	}
	_ = json.Unmarshal(t.Annotations, &hints)
	out.ReadOnly = hints.ReadOnly
	return out
}

// findings collects the findings of one step and lists each with the tools concerned.
type findings struct {
	order []string
	by    map[string][]string
}

func (f *findings) add(id, what string) {
	if f.by == nil {
		f.by = map[string][]string{}
	}
	if _, ok := f.by[id]; !ok {
		f.order = append(f.order, id)
	}
	f.by[id] = append(f.by[id], what)
}

func isObject(raw json.RawMessage) bool {
	var m map[string]any
	return json.Unmarshal(raw, &m) == nil && m != nil
}

func (r *run) definitions(tools []ToolDef) {
	var f findings
	names := map[string]bool{}
	for i, t := range tools {
		name := t.Name
		switch {
		case name == "":
			name = fmt.Sprintf("tool %d", i+1)
			f.add("CS-MCP-017", name+" has no name")
		case names[name]:
			f.add("CS-MCP-017", name+" is listed twice")
		}
		names[t.Name] = true
		if !isObject(t.InputSchema) {
			f.add("CS-MCP-018", name)
		} else {
			schema := parseSchema(t.InputSchema)
			missing := slices.ContainsFunc(schema.Required, func(p string) bool { _, ok := schema.Properties[p]; return !ok })
			if schema.typeText() != "object" || missing {
				f.add("CS-MCP-019", name)
			}
		}
		if len(t.OutputSchema) > 0 && !isObject(t.OutputSchema) {
			f.add("CS-MCP-019", name+" (output)")
		}
		if strings.TrimSpace(t.Description) == "" {
			f.add("CS-MCP-020", name)
		}
		var hints map[string]any
		_ = json.Unmarshal(t.Annotations, &hints)
		if hints["readOnlyHint"] == nil && hints["destructiveHint"] == nil {
			f.add("CS-MCP-021", name)
		}
	}
	explain := map[string]interop.Step{
		"CS-MCP-017": {Status: interop.Failed, Detail: "names that cannot be told apart", Why: "A client calls a tool by its name.", Fix: "Give every tool its own name."},
		"CS-MCP-018": {Status: interop.Failed, Detail: "no inputSchema object", Why: "A client cannot know what to send.", Fix: `Give an inputSchema, {"type":"object"} when there are no arguments.`},
		"CS-MCP-019": {Status: interop.Warned, Detail: "schema that is not quite right (type is not object, or a required name has no property)", Why: "A client may build a request the tool cannot read.", Fix: `Use "type":"object" and describe every required property.`},
		"CS-MCP-020": {Status: interop.Warned, Detail: "no description", Why: "An agent chooses a tool by what its description says.", Fix: "Say what the tool does and when to use it."},
		"CS-MCP-021": {Status: interop.Passed, Detail: "no hint whether it only reads or can destroy", Why: "A client cannot tell which calls a person should confirm.", Fix: "Set annotations.readOnlyHint, and destructiveHint for tools that write."},
	}
	r.addFindings(StepDefinitions, f, explain)
	if len(f.order) == 0 {
		r.add(interop.Step{Name: StepDefinitions, Status: interop.Passed, Detail: "every tool has its own name, a description, an input schema and a safety hint"}, time.Now())
	}
}

// addFindings makes one step of each kind of finding. A step that only informs is Passed with an ID.
func (r *run) addFindings(step string, f findings, explain map[string]interop.Step) {
	slices.Sort(f.order)
	for _, id := range f.order {
		s := explain[id]
		s.Name, s.CheckID = step, id
		what := f.by[id]
		listed := strings.Join(what[:min(len(what), maxFindings)], ", ")
		if rest := len(what) - maxFindings; rest > 0 {
			listed += fmt.Sprintf(" and %d more", rest)
		}
		s.Detail = fmt.Sprintf("%s (%d): %s", s.Detail, len(what), listed)
		if s.Status == interop.Passed {
			s.Why, s.Fix = "", ""
		}
		r.addLong(s, time.Now())
	}
}
