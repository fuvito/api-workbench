package interop

import (
	"fmt"
	"strings"
)

var statusWords = map[Status]string{
	Passed: "passed", Failed: "**failed**", Warned: "**warning**",
	NotChecked: "not checked", NotApplicable: "not applicable",
}

// Markdown is the report for people to read and pass on.
func (r *Report) Markdown() string {
	var b strings.Builder
	cell := func(s string) string { return strings.ReplaceAll(Clean(s), "|", "\\|") }
	fmt.Fprintf(&b, "# %s check: %s\n\n%s\n\n", cell(r.Protocol), cell(r.Target), cell(r.Summary()))
	if r.Scope != "" {
		fmt.Fprintf(&b, "**Scope:** %s\n\n", cell(r.Scope))
	}
	if r.Versions != nil {
		fmt.Fprintf(&b, "**Versions:** %s\n\n", cell(r.Versions.Line()))
	}
	b.WriteString("| Step | Result | What was seen | Check |\n|---|---|---|---|\n")
	for _, s := range r.Steps {
		word := statusWords[s.Status]
		if s.Note() {
			word = "note"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", cell(s.Name), word, cell(s.Detail), s.CheckID)
	}
	first := true
	for _, s := range r.Steps {
		if s.Why == "" {
			continue
		}
		if first {
			b.WriteString("\n## How to fix\n\n")
			first = false
		}
		fmt.Fprintf(&b, "- **%s** (%s): %s Why: %s Fix: %s\n", s.CheckID, cell(s.Name), cell(s.Detail), s.Why, s.Fix)
	}
	if r.Contract != nil {
		fmt.Fprintf(&b, "\n## Services (from %s)\n", r.Contract.Source)
		for _, s := range r.Contract.Services {
			fmt.Fprintf(&b, "\n- `%s`\n", Clean(s.Name))
			for _, m := range s.Methods {
				fmt.Fprintf(&b, "  - `%s`\n", Clean(m.Signature()))
			}
		}
	}
	if len(r.Claims) > 0 {
		b.WriteString("\n## Claims\n\n| Capability | Claimed | Answers |\n|---|---|---|\n")
		for _, c := range r.Claims {
			claimed := "no"
			if c.Claimed {
				claimed = "yes"
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", Clean(c.Capability), claimed, strings.ReplaceAll(c.Answers, "-", " "))
		}
	}
	if r.Offer != nil {
		list := func(title string, items []string) {
			if len(items) == 0 {
				return
			}
			fmt.Fprintf(&b, "\n## %s (%d)\n\n", title, len(items))
			for _, item := range items {
				fmt.Fprintf(&b, "- `%s`\n", strings.ReplaceAll(Clean(item), "`", "'"))
			}
		}
		tools := make([]string, len(r.Offer.Tools))
		for i, t := range r.Offer.Tools {
			tools[i] = t.Line()
		}
		list("Tools", tools)
		list("Resources", r.Offer.Resources)
		list("Prompts", r.Offer.Prompts)
		list("Skills", r.Offer.Skills)
	}
	for _, c := range r.Calls {
		if c.Reply != "" {
			fmt.Fprintf(&b, "\n## Reply of %s\n\n```json\n%s\n```\n", Clean(c.Tool), strings.ReplaceAll(c.Reply, "```", "` ` `"))
		}
	}
	if r.Call != nil && r.Call.Reply != "" {
		fmt.Fprintf(&b, "\n## Reply of %s\n\n```json\n%s\n```\n", Clean(r.Call.Method), strings.ReplaceAll(r.Call.Reply, "```", "` ` `"))
	}
	fmt.Fprintf(&b, "\n## Not covered\n\n%s.\n", strings.Join(r.NotCovered, "; "))
	return b.String()
}
