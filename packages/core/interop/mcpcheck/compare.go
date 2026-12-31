package mcpcheck

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// ListVersion is the schemaVersion of a saved tool list.
const ListVersion = 1

type toolList struct {
	SchemaVersion int       `json:"schemaVersion"`
	Tools         []ToolDef `json:"tools"`
}

// MarshalList is the saved form of a tool list, in the order of the names so that two files can be
// compared.
func MarshalList(tools []ToolDef) ([]byte, error) {
	sorted := slices.Clone(tools)
	slices.SortStableFunc(sorted, func(a, b ToolDef) int { return strings.Compare(a.Name, b.Name) })
	if sorted == nil {
		sorted = []ToolDef{}
	}
	data, err := json.MarshalIndent(toolList{ListVersion, sorted}, "", "  ")
	return append(data, '\n'), err
}

// ParseList reads a saved list, or the result of tools/list as another tool wrote it.
func ParseList(data []byte) ([]ToolDef, error) {
	var list struct {
		SchemaVersion int        `json:"schemaVersion"`
		Tools         *[]ToolDef `json:"tools"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("the saved tool list is not JSON: %w", err)
	}
	if list.Tools == nil {
		return nil, fmt.Errorf(`the saved tool list has no "tools" array`)
	}
	if list.SchemaVersion > ListVersion {
		return nil, fmt.Errorf("the saved tool list has schemaVersion %d; this version reads %d", list.SchemaVersion, ListVersion)
	}
	return *list.Tools, nil
}

type schema struct {
	Type       any               `json:"type"`
	Properties map[string]schema `json:"properties"`
	Required   []string          `json:"required"`
	Items      *schema           `json:"items"`
	Enum       []any             `json:"enum"`
}

// UnmarshalJSON accepts a boolean schema, which says nothing this check reads.
func (s *schema) UnmarshalJSON(data []byte) error {
	type plain schema
	var p plain
	if len(data) > 0 && data[0] == '{' {
		// a keyword of another shape leaves the rest readable
		_ = json.Unmarshal(data, &p)
	}
	*s = schema(p)
	return nil
}

func (s schema) typeText() string {
	if s.Type == nil {
		return ""
	}
	return fmt.Sprint(s.Type)
}

func parseSchema(raw json.RawMessage) schema {
	var s schema
	_ = json.Unmarshal(raw, &s)
	return s
}

// breaks lists what in now can break a caller that was built for was. An input breaks when it asks
// for more or takes less; an output when it gives less.
func breaks(was, now schema, path string, input bool) (out []string) {
	if was.typeText() != "" && now.typeText() != was.typeText() {
		return []string{fmt.Sprintf("%s was %s and is %s", path, was.typeText(), cmp(now.typeText(), "untyped"))}
	}
	for _, name := range slices.Sorted(maps.Keys(was.Properties)) {
		child := path + "." + name
		next, ok := now.Properties[name]
		if !ok {
			out = append(out, child+" is gone")
			continue
		}
		out = append(out, breaks(was.Properties[name], next, child, input)...)
		if !input && slices.Contains(was.Required, name) && !slices.Contains(now.Required, name) {
			out = append(out, child+" is no longer always there")
		}
	}
	if input {
		for _, name := range now.Required {
			if !slices.Contains(was.Required, name) {
				out = append(out, path+"."+name+" is now required")
			}
		}
		for _, v := range was.Enum {
			if now.Enum != nil && !slices.ContainsFunc(now.Enum, func(n any) bool { return reflect.DeepEqual(n, v) }) {
				out = append(out, fmt.Sprintf("%s no longer accepts %v", path, v))
			}
		}
	}
	if was.Items != nil && now.Items != nil {
		out = append(out, breaks(*was.Items, *now.Items, path+"[]", input)...)
	}
	return out
}

func cmp(s, otherwise string) string {
	if s == "" {
		return otherwise
	}
	return s
}

func same(a, b json.RawMessage) bool {
	var x, y any
	_ = json.Unmarshal(a, &x)
	_ = json.Unmarshal(b, &y)
	return reflect.DeepEqual(x, y)
}

func (r *run) compare(now []ToolDef) {
	r.compared = true
	current := map[string]ToolDef{}
	for _, t := range now {
		current[t.Name] = t
	}
	var f findings
	saved := map[string]bool{}
	for _, was := range r.opts.Expect {
		saved[was.Name] = true
		is, ok := current[was.Name]
		if !ok {
			f.add("CS-MCP-022", was.Name)
			continue
		}
		broken := breaks(parseSchema(was.InputSchema), parseSchema(is.InputSchema), "input", true)
		if len(was.OutputSchema) > 0 {
			if len(is.OutputSchema) == 0 {
				broken = append(broken, "the output schema is gone")
			} else {
				broken = append(broken, breaks(parseSchema(was.OutputSchema), parseSchema(is.OutputSchema), "output", false)...)
			}
		}
		if len(broken) > 0 {
			f.add("CS-MCP-023", was.Name+": "+strings.Join(broken, "; "))
			continue
		}
		var changed []string
		if was.Description != is.Description {
			changed = append(changed, "description")
		}
		if !same(was.InputSchema, is.InputSchema) {
			changed = append(changed, "input schema")
		}
		if !same(was.OutputSchema, is.OutputSchema) {
			changed = append(changed, "output schema")
		}
		if !same(was.Annotations, is.Annotations) {
			changed = append(changed, "annotations")
		}
		if len(changed) > 0 {
			f.add("CS-MCP-024", was.Name+": "+strings.Join(changed, ", "))
		}
	}
	for _, t := range now {
		if !saved[t.Name] {
			f.add("CS-MCP-025", t.Name)
		}
	}
	r.addFindings(StepCompare, f, map[string]interop.Step{
		"CS-MCP-022": {Status: interop.Failed, Detail: "tools that are gone", Why: "An agent that used them fails.", Fix: "Bring them back, or tell those who use them and save a new list."},
		"CS-MCP-023": {Status: interop.Failed, Detail: "changes that can break a caller", Why: "A call that worked can now be refused, or its result misread.", Fix: "Keep what callers send and read, or give the tool a new name."},
		"CS-MCP-024": {Status: interop.Warned, Detail: "tools that changed", Why: "An agent chooses and trusts a tool by what it says about itself, and that changed.", Fix: "Read the change; save a new list when it is meant."},
		"CS-MCP-025": {Status: interop.Passed, Detail: "new tools"},
	})
	if len(f.order) == 0 {
		r.add(interop.Step{Name: StepCompare, Status: interop.Passed, Detail: fmt.Sprintf("the %d tools are as saved", len(r.opts.Expect))}, time.Now())
	}
}
