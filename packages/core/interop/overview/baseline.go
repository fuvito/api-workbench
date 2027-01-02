package overview

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
)

// BaselineVersion is the version of the baseline file.
const BaselineVersion = "1"

const (
	accessOpen      = "open"
	accessProtected = "protected"
)

// Baseline is what an agent was found to be, recorded to compare later runs with. It has no times
// and no replies, so the file changes only when the agent does.
type Baseline struct {
	SchemaVersion string  `yaml:"schemaVersion"`
	Protocols     []State `yaml:"protocols"`
}

// State is what one protocol showed.
type State struct {
	Name     string   `yaml:"name"`
	Answers  bool     `yaml:"answers"`
	Versions []string `yaml:"versions,omitempty"`
	Access   string   `yaml:"access,omitempty"`
	// Capabilities are what it claims and did not contradict.
	Capabilities []string `yaml:"capabilities,omitempty"`
	Tools        []Tool   `yaml:"tools,omitempty"`
	Skills       []string `yaml:"skills,omitempty"`
	Methods      []string `yaml:"methods,omitempty"`
	// Inputs are the types of what each tool or operation takes; a required field ends with *.
	Inputs   map[string]map[string]string `yaml:"inputs,omitempty"`
	Findings []string                     `yaml:"findings,omitempty"`
}

// Tool is one tool and what it takes; a required argument ends with *.
type Tool struct {
	Name        string   `yaml:"name"`
	Arguments   []string `yaml:"arguments,omitempty"`
	Description string   `yaml:"description,omitempty"`
}

// Change is one difference from the baseline.
type Change struct {
	Check string `json:"check"`
	// Kind is "failure" when a caller can break, else "note".
	Kind string `json:"kind"`
	ID   string `json:"checkId"`
	Text string `json:"text"`
}

// listUnread are the findings after which a list is not known, so nothing in it is "gone".
var listUnread = []string{"CS-MCP-016"}

func state(c Check) State {
	s := State{Name: c.Name, Answers: c.Result == Answers}
	r := c.Report
	if r == nil || !s.Answers {
		return s
	}
	if r.Versions != nil {
		s.Versions = slices.Clone(r.Versions.Spoken)
		slices.Sort(s.Versions)
	}
	for _, claim := range r.Claims {
		if claim.Claimed && claim.Answers != interop.ClaimFails {
			s.Capabilities = append(s.Capabilities, claim.Capability)
		}
	}
	slices.Sort(s.Capabilities)
	for _, step := range r.Steps {
		if step.Name == "Access" {
			switch step.CheckID {
			case "CS-MCP-012", "CS-A2A-017", "CS-A2A-019":
				s.Access = accessOpen
			default:
				if step.Status != interop.NotChecked && step.Status != interop.NotApplicable {
					s.Access = accessProtected
				}
			}
		}
		if step.Status == interop.Failed || step.Status == interop.Warned {
			s.Findings = append(s.Findings, step.CheckID+" "+step.Name)
		}
	}
	slices.Sort(s.Findings)
	s.Findings = slices.Compact(s.Findings)
	if r.Offer != nil {
		for _, t := range r.Offer.Tools {
			s.Tools = append(s.Tools, Tool{Name: t.Name, Arguments: slices.Sorted(slices.Values(t.Arguments)), Description: t.Description})
		}
		slices.SortFunc(s.Tools, func(a, b Tool) int { return strings.Compare(a.Name, b.Name) })
		s.Skills = slices.Sorted(slices.Values(r.Offer.Skills))
	}
	for _, shape := range r.Shapes {
		if shape.Direction != interop.ShapeInput {
			continue
		}
		fields := map[string]string{}
		for _, f := range shape.Fields {
			name := f.Name
			if f.Required {
				name += "*"
			}
			fields[name] = f.Type
		}
		if s.Inputs == nil {
			s.Inputs = map[string]map[string]string{}
		}
		s.Inputs[shape.Name] = fields
	}
	if r.Contract != nil {
		for _, svc := range r.Contract.Services {
			for _, m := range svc.Methods {
				s.Methods = append(s.Methods, interop.Clean(svc.Name+"/"+m.Signature()))
			}
		}
		slices.Sort(s.Methods)
	}
	return s
}

// Snapshot records what the report found. It fails when there is nothing worth recording.
func Snapshot(r *Report) (*Baseline, error) {
	b := &Baseline{SchemaVersion: BaselineVersion}
	answered := false
	for _, c := range r.Checks {
		switch {
		case c.Report == nil:
			continue
		case c.Result == Refused:
			return nil, fmt.Errorf("%s could not be checked: give the credential, then record the baseline", c.Name)
		}
		s := state(c)
		answered = answered || s.Answers
		b.Protocols = append(b.Protocols, s)
	}
	if !answered {
		return nil, fmt.Errorf("no protocol answered, so there is nothing to record")
	}
	return b, nil
}

// LoadBaseline reads a baseline file. A file that is not there gives nil and no error.
func LoadBaseline(path string) (*Baseline, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var b Baseline
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&b); err != nil {
		return nil, fmt.Errorf("reading the baseline: %w", err)
	}
	if b.SchemaVersion != BaselineVersion {
		return nil, fmt.Errorf("baseline schemaVersion %q is not supported: record it again", b.SchemaVersion)
	}
	return &b, nil
}

// SaveBaseline writes the file whole or not at all.
func SaveBaseline(path string, b *Baseline) error { return agentfile.Write(path, b) }

// Compare adds to the report what differs from the baseline, and judges it again.
func Compare(b *Baseline, r *Report) {
	r.Compared = true
	r.Changes = []Change{}
	note := func(check, id, format string, args ...any) {
		r.Changes = append(r.Changes, Change{Check: check, Kind: "note", ID: id, Text: fmt.Sprintf(format, args...)})
	}
	breaks := func(check, id, format string, args ...any) {
		text := fmt.Sprintf(format, args...)
		r.Changes = append(r.Changes, Change{Check: check, Kind: "failure", ID: id, Text: text})
		r.Findings = append(r.Findings, Finding{Check: check, CheckID: id, Status: string(interop.Failed), Detail: "changed: " + text,
			Fix: "If the change is meant, tell the callers and record the baseline again."})
	}
	for _, c := range r.Checks {
		if c.Report == nil {
			continue
		}
		i := slices.IndexFunc(b.Protocols, func(s State) bool { return s.Name == c.Name })
		now := state(c)
		if i < 0 || !b.Protocols[i].Answers {
			if now.Answers {
				note(c.Name, "CS-INTEROP-008", "%s answers now", c.Name)
			}
			continue
		}
		old := b.Protocols[i]
		if c.Result == Refused {
			note(c.Name, "CS-INTEROP-009", "not compared: access was refused")
			continue
		}
		if !now.Answers {
			breaks(c.Name, "CS-INTEROP-003", "%s stopped answering", c.Name)
			continue
		}
		added, gone := differ(old.Versions, now.Versions)
		for _, v := range gone {
			breaks(c.Name, "CS-INTEROP-004", "version %s is not spoken any more", v)
		}
		for _, v := range added {
			note(c.Name, "CS-INTEROP-008", "version %s is new", v)
		}
		if old.Access == accessProtected && now.Access == accessOpen {
			breaks(c.Name, "CS-INTEROP-007", "it answers without a credential now")
		} else if old.Access == accessOpen && now.Access == accessProtected {
			note(c.Name, "CS-INTEROP-008", "it asks for a credential now")
		}
		if !slices.ContainsFunc(c.Report.Steps, func(s interop.Step) bool { return slices.Contains(listUnread, s.CheckID) }) {
			compareTools(c.Name, old.Tools, now.Tools, breaks, note)
			named(c.Name, "skill", names(old.Skills), names(now.Skills), old.Skills, now.Skills, breaks, note)
		}
		if c.Report.Contract != nil {
			named(c.Name, "method", methodNames(old.Methods), methodNames(now.Methods), old.Methods, now.Methods, breaks, note)
		}
		// a tool that is gone or asks for more is said by the tool list; operations have no such list
		compareInputs(c.Name, old.Inputs, now.Inputs, len(now.Tools) == 0, breaks, note)
		more, less := differ(old.Capabilities, now.Capabilities)
		for _, v := range less {
			breaks(c.Name, "CS-INTEROP-005", "capability %s is gone or not true any more", v)
		}
		for _, v := range more {
			note(c.Name, "CS-INTEROP-008", "capability %s is new", v)
		}
		fresh, fixed := differ(old.Findings, now.Findings)
		for _, f := range fresh {
			note(c.Name, strings.Fields(f)[0], "new finding in %q", strings.Join(strings.Fields(f)[1:], " "))
		}
		for _, f := range fixed {
			note(c.Name, "CS-INTEROP-009", "no longer found: %s", f)
		}
	}
	verdict(r)
}

// differ gives what is only in now and only in old.
func differ(old, now []string) (added, gone []string) {
	for _, v := range now {
		if !slices.Contains(old, v) {
			added = append(added, v)
		}
	}
	for _, v := range old {
		if !slices.Contains(now, v) {
			gone = append(gone, v)
		}
	}
	return added, gone
}

type say func(check, id, format string, args ...any)

func compareTools(check string, old, now []Tool, breaks, note say) {
	find := func(list []Tool, name string) int {
		return slices.IndexFunc(list, func(t Tool) bool { return t.Name == name })
	}
	for _, t := range old {
		i := find(now, t.Name)
		if i < 0 {
			breaks(check, "CS-INTEROP-005", "tool %s is gone", t.Name)
			continue
		}
		n := now[i]
		var problems []string
		for _, a := range n.Arguments {
			if strings.HasSuffix(a, "*") && !slices.Contains(t.Arguments, a) {
				problems = append(problems, "now requires "+strings.TrimSuffix(a, "*"))
			}
		}
		for _, a := range t.Arguments {
			name := strings.TrimSuffix(a, "*")
			if !slices.Contains(n.Arguments, name) && !slices.Contains(n.Arguments, name+"*") {
				problems = append(problems, "no longer takes "+name)
			}
		}
		switch {
		case len(problems) > 0:
			breaks(check, "CS-INTEROP-006", "tool %s %s", t.Name, strings.Join(problems, ", "))
		case !slices.Equal(t.Arguments, n.Arguments):
			note(check, "CS-INTEROP-008", "tool %s takes different arguments, none newly required", t.Name)
		case t.Description != n.Description:
			note(check, "CS-INTEROP-008", "tool %s describes itself differently", t.Name)
		}
	}
	for _, t := range now {
		if find(old, t.Name) < 0 {
			note(check, "CS-INTEROP-008", "tool %s is new", t.Name)
		}
	}
}

// names are the parts of skills that identify them: what stands before the description.
func names(skills []string) (out []string) {
	for _, s := range skills {
		name, _, _ := strings.Cut(s, " — ")
		out = append(out, name)
	}
	return out
}

func methodNames(methods []string) (out []string) {
	for _, m := range methods {
		name, _, _ := strings.Cut(m, "(")
		out = append(out, name)
	}
	return out
}

// named compares things with a name and a full text: gone and new by name, changed by text. A
// method's text is its signature, so a change breaks a caller; a skill's is its description.
func named(check, kind string, oldNames, newNames, oldFull, newFull []string, breaks, note say) {
	for i, name := range oldNames {
		j := slices.Index(newNames, name)
		switch {
		case j < 0:
			breaks(check, "CS-INTEROP-005", "%s %s is gone", kind, name)
		case oldFull[i] == newFull[j]:
		case kind == "method":
			breaks(check, "CS-INTEROP-006", "method %s has another signature: %s", name, newFull[j])
		default:
			note(check, "CS-INTEROP-008", "%s %s describes itself differently", kind, name)
		}
	}
	for _, name := range newNames {
		if !slices.Contains(oldNames, name) {
			note(check, "CS-INTEROP-008", "%s %s is new", kind, name)
		}
	}
}

// compareInputs finds the types that changed under a caller's feet. operations says that there is
// no tool list, so what is gone or newly required is said here too.
func compareInputs(check string, old, now map[string]map[string]string, operations bool, breaks, note say) {
	// nothing read now says nothing about what was there
	if len(now) == 0 {
		return
	}
	field := func(fields map[string]string, name string) (string, bool, bool) {
		if t, ok := fields[name]; ok {
			return t, false, true
		}
		t, ok := fields[name+"*"]
		return t, true, ok
	}
	for _, shape := range slices.Sorted(maps.Keys(old)) {
		fields, ok := now[shape]
		if !ok {
			if operations {
				breaks(check, "CS-INTEROP-005", "operation %s is gone", shape)
			}
			continue
		}
		for _, key := range slices.Sorted(maps.Keys(fields)) {
			name := strings.TrimSuffix(key, "*")
			was, required, existed := field(old[shape], name)
			switch {
			case strings.HasSuffix(key, "*") && operations && (!existed || !required):
				breaks(check, "CS-INTEROP-006", "%s now requires %s", shape, name)
			}
			if !existed || was == fields[key] {
				continue
			}
			before, beforeValues := split(was)
			after, afterValues := split(fields[key])
			_, lost := differ(beforeValues, afterValues)
			switch {
			case before != after:
				breaks(check, "CS-INTEROP-006", "%s: %s is now %q (was %q)", shape, name, fields[key], was)
			case len(lost) > 0:
				breaks(check, "CS-INTEROP-006", "%s: %s does not take %s any more", shape, name, strings.Join(lost, ", "))
			default:
				note(check, "CS-INTEROP-008", "%s: %s takes more values", shape, name)
			}
		}
	}
}

// split separates a type from the values of its enum.
func split(text string) (string, []string) {
	before, values, ok := strings.Cut(text, "enum(")
	if !ok {
		return text, nil
	}
	return strings.TrimSpace(before), strings.Split(strings.TrimSuffix(values, ")"), "|")
}

// NoBaseline says in the report that nothing was compared, so that silence is not read as
// "nothing changed".
func NoBaseline(r *Report) {
	r.NotCovered = append(r.NotCovered, "changes since a baseline: none is recorded for this saved agent")
}
