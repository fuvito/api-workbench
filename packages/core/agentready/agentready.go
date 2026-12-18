// Package agentready reads an OpenAPI spec and says how ready its operations are to be offered to
// AI agents as tools: whether an agent can tell them apart, build valid inputs and understand the
// results. It reads only the spec: it sends no request and uses no language model, so the same
// spec always gives the same report.
//
// A spec shows how well an API is described. It cannot show that the server behaves or that an
// adapter built from it is correct, so the verdict says "as far as a spec can show".
package agentready

import (
	"fmt"
	"sort"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/getkin/kin-openapi/openapi3"
)

// SchemaVersion is the version of the report's JSON shape.
const SchemaVersion = 1

// Dimension is the question a finding belongs to.
type Dimension string

const (
	Discoverability Dimension = "discoverability"
	Input           Dimension = "input"
	Output          Dimension = "output"
	Safety          Dimension = "safety"
)

// Detection says how sure a finding is.
type Detection string

const (
	// Static findings follow plainly from the spec.
	Static Detection = "static"
	// Heuristic findings are a judgement from names and shapes; they may be wrong and are notes.
	Heuristic Detection = "heuristic"
)

// Verdict is the outcome for the whole spec.
type Verdict string

const (
	NotReady  Verdict = "not-ready"
	NeedsWork Verdict = "needs-work"
	Ready     Verdict = "ready"
)

// Finding is one thing worth knowing about one operation.
type Finding struct {
	ID          string
	Title       string
	Dimension   Dimension
	Severity    checks.Severity
	Operation   string // "METHOD /path"
	OperationID string
	// Where is the part of the operation: a parameter, the request body, the summary.
	Where string
	// Line is where the operation starts in the document, 0 when not known.
	Line      int
	Evidence  string
	Why       string
	Fix       string
	Detection Detection
	// same names a thing the finding is about (a schema shared by many operations); a finding with
	// the same key as an earlier one is not repeated, only counted in the first.
	same string
}

// Operation is one operation of the spec and the number of findings it has.
type Operation struct {
	Operation   string
	OperationID string
	Line        int
	Findings    int
	// Safety is what calling the operation can do; NeedsReview asks a person to confirm it.
	Safety      SafetyClass
	NeedsReview bool
}

// Report is the result for one spec.
type Report struct {
	SchemaVersion int
	Title         string
	Version       string
	Operations    []Operation
	Findings      []Finding
	Verdict       Verdict
	// Baselined is set when a baseline was applied: Findings are then only the new ones, Accepted
	// counts those the baseline accepts, and the verdict is for the new ones.
	Baselined bool
	Accepted  int
}

// Counts returns the findings by severity.
func (r *Report) Counts() (failures, warnings, notes int) {
	for _, f := range r.Findings {
		switch f.Severity {
		case checks.Failure:
			failures++
		case checks.Warning:
			warnings++
		default:
			notes++
		}
	}
	return failures, warnings, notes
}

// Analyze runs every rule on every operation of spec. data is the text the spec was read from; it
// is used only to find the line of each operation, and may be nil.
func Analyze(spec *openapi.Spec, data []byte) *Report {
	doc := spec.Document()
	r := &Report{SchemaVersion: SchemaVersion}
	r.Title, r.Version = spec.Info()

	var lines map[string]int
	if data != nil {
		lines = openapi.OperationLines(data)
	}

	var ops []*op
	paths := doc.Paths.Map()
	pathKeys := make([]string, 0, len(paths))
	for p := range paths {
		pathKeys = append(pathKeys, p)
	}
	sort.Strings(pathKeys)
	for _, path := range pathKeys {
		item := paths[path]
		methods := make([]string, 0)
		for m := range item.Operations() {
			methods = append(methods, m)
		}
		sort.Strings(methods)
		for _, m := range methods {
			o := item.Operations()[m]
			key := openapi.OperationKey(m, path)
			ops = append(ops, &op{
				key: key, method: strings.ToUpper(m), path: path, o: o,
				params: mergedParameters(item, o), line: lines[key], globalSecurity: len(doc.Security) > 0,
			})
		}
	}

	byOp := map[string]int{}
	firstOf, repeats := map[string]int{}, map[int]int{}
	for _, o := range ops {
		for _, rule := range perOperation {
			for _, f := range rule(o) {
				f.Operation, f.OperationID, f.Line = o.key, o.o.OperationID, o.line
				if f.same != "" {
					k := f.ID + " " + f.same
					if i, ok := firstOf[k]; ok {
						repeats[i]++
						continue
					}
					firstOf[k] = len(r.Findings)
				}
				r.Findings = append(r.Findings, f)
				byOp[o.key]++
			}
		}
	}
	for i, n := range repeats {
		r.Findings[i].Evidence += fmt.Sprintf(" (the same property is in %d other operation(s))", n)
	}
	for _, f := range similarOperations(ops) {
		r.Findings = append(r.Findings, f)
		byOp[f.Operation]++
	}

	for _, o := range ops {
		c := classify(o)
		r.Operations = append(r.Operations, Operation{Operation: o.key, OperationID: o.o.OperationID, Line: o.line, Findings: byOp[o.key], Safety: c, NeedsReview: c.NeedsReview()})
	}
	order := map[string]int{}
	for i, o := range ops {
		order[o.key] = i
	}
	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if order[a.Operation] != order[b.Operation] {
			return order[a.Operation] < order[b.Operation]
		}
		return a.ID < b.ID
	})

	r.Verdict = verdictOf(r)
	return r
}

func verdictOf(r *Report) Verdict {
	failures, warnings, _ := r.Counts()
	switch {
	case failures > 0:
		return NotReady
	case warnings > 0:
		return NeedsWork
	}
	return Ready
}

type op struct {
	key, method, path string
	o                 *openapi3.Operation
	params            []*openapi3.Parameter
	line              int
	globalSecurity    bool
}

// mergedParameters is the parameters the operation has: those of its path item, unless the
// operation declares one of the same name and place.
func mergedParameters(item *openapi3.PathItem, o *openapi3.Operation) []*openapi3.Parameter {
	var out []*openapi3.Parameter
	seen := map[string]bool{}
	for _, list := range []openapi3.Parameters{o.Parameters, item.Parameters} {
		for _, ref := range list {
			if ref == nil || ref.Value == nil {
				continue
			}
			k := ref.Value.In + ":" + ref.Value.Name
			if seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, ref.Value)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].In != out[j].In {
			return out[i].In < out[j].In
		}
		return out[i].Name < out[j].Name
	})
	return out
}
