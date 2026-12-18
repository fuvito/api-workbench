package agentready

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/getkin/kin-openapi/openapi3"
)

type rule func(*op) []Finding

var perOperation = []rule{
	genericOperationID,
	missingSummary,
	weakDescription,
	parametersWithoutDescription,
	pathParametersWithoutDescription,
	parametersWithoutType,
	freeFormInput,
	unboundedPageSize,
	looseIdentifier,
	deepInput,
	noErrorResponse,
	dateWithoutFormat,
	listWithoutPaging,
	changeWithoutSecurity,
	methodMeaning,
	destructiveWithoutEffect,
	addressInput,
	fileTransfer,
	bulkOperation,
	postWithoutIdempotency,
	asyncWithoutStatus,
}

func finding(id string, d Dimension, det Detection) Finding {
	f := Finding{ID: id, Dimension: d, Detection: det, Severity: checks.SeverityOf(id)}
	if c, ok := checks.ByID(id); ok {
		f.Title = c.Title
	}
	return f
}

var genericNames = map[string]bool{
	"process": true, "execute": true, "manage": true, "handle": true, "do": true, "run": true,
	"action": true, "perform": true, "operation": true, "call": true, "request": true, "get": true,
	"post": true, "put": true, "patch": true, "delete": true, "update": true, "create": true,
	"list": true, "send": true, "test": true, "api": true, "endpoint": true, "method": true,
	"main": true, "index": true, "data": true, "service": true, "default": true,
}

var nonLetters = regexp.MustCompile(`[^a-z]+`)

func genericOperationID(o *op) []Finding {
	id := o.o.OperationID
	if id == "" { // CS-SPEC-001 reports a missing operationId
		return nil
	}
	name := nonLetters.ReplaceAllString(strings.ToLower(id), "")
	if !genericNames[name] {
		return nil
	}
	f := finding("CS-AGENT-001", Discoverability, Static)
	f.Where = "operationId"
	f.Evidence = "operationId: " + id
	f.Why = "An agent picks a tool by its name. A name such as \"" + id + "\" says nothing about what it does, so the agent cannot tell this operation from others or choose it for the right task."
	f.Fix = "Name the operation for what it does to what, for example getInvoiceById or cancelSubscription."
	return []Finding{f}
}

func missingSummary(o *op) []Finding {
	if strings.TrimSpace(o.o.Summary) != "" {
		return nil
	}
	f := finding("CS-AGENT-002", Discoverability, Static)
	f.Where = "summary"
	f.Evidence = o.key + " has no summary"
	f.Why = "The summary is the short line an agent reads when it lists the available tools. Without it the agent has only the name and path to go on."
	f.Fix = "Add a one-line summary that says what the operation does."
	return []Finding{f}
}

func weakDescription(o *op) []Finding {
	desc := strings.TrimSpace(o.o.Description)
	summary := strings.TrimSpace(o.o.Summary)
	var evidence string
	switch {
	case desc == "":
		evidence = o.key + " has no description"
	case summary != "" && sameSentence(desc, summary):
		evidence = "description repeats the summary: " + shorten(desc)
	default:
		return nil
	}
	f := finding("CS-AGENT-003", Discoverability, Static)
	f.Where = "description"
	f.Evidence = evidence
	f.Why = "The description is where an agent learns when to use the operation, what it changes and what to expect. A missing description, or one that only repeats the summary, leaves the agent to guess."
	f.Fix = "Describe when to use the operation, what it changes, and anything an agent must know before calling it."
	return []Finding{f}
}

func sameSentence(a, b string) bool {
	norm := func(s string) string { return nonLetters.ReplaceAllString(strings.ToLower(s), "") }
	return norm(a) == norm(b)
}

func shorten(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}

func paramWhere(p *openapi3.Parameter) string { return p.In + " parameter " + p.Name }

func parametersWithoutDescription(o *op) []Finding {
	var out []Finding
	for _, p := range o.params {
		if strings.TrimSpace(p.Description) != "" || p.In == "path" {
			continue
		}
		f := finding("CS-AGENT-004", Input, Static)
		f.Where = paramWhere(p)
		f.Evidence = paramWhere(p) + " has no description"
		f.Why = "An agent fills in each input from its description. Without one it guesses what the value means, its unit and its allowed values."
		f.Fix = "Describe what the parameter means, with its unit or format and an example where that helps."
		out = append(out, f)
	}
	return out
}

// pathParametersWithoutDescription is the same question for a path parameter, as a note: the
// segment before it usually names the thing ("/accounts/{account}"), so it is rarely a mystery.
func pathParametersWithoutDescription(o *op) []Finding {
	var out []Finding
	for _, p := range o.params {
		if p.In != "path" || strings.TrimSpace(p.Description) != "" || namedByPath(o.path, p.Name) {
			continue
		}
		f := finding("CS-AGENT-011", Input, Heuristic)
		f.Where = paramWhere(p)
		f.Evidence = paramWhere(p) + " has no description"
		f.Why = "An agent fills in a path parameter from its description. The path often hints at the meaning, but not at the format, where the value comes from, or what happens when it is wrong."
		f.Fix = "Say what the value identifies and where an agent gets it, for example \"the id returned by createAccount\"."
		out = append(out, f)
	}
	return out
}

// namedByPath says whether the path already names what the parameter is: "/accounts/{account}" and
// "/orders/{orderId}" do, "/things/{id}" and "/x/{thing}/y" do not.
func namedByPath(path, name string) bool {
	segments := strings.Split(path, "/")
	want := strings.TrimSuffix(nonLetters.ReplaceAllString(strings.ToLower(name), ""), "id")
	if want == "" {
		return false
	}
	for i, seg := range segments {
		if seg != "{"+name+"}" || i == 0 {
			continue
		}
		before := nonLetters.ReplaceAllString(strings.ToLower(segments[i-1]), "")
		return before != "" && (strings.HasPrefix(before, want) || strings.HasPrefix(want, strings.TrimSuffix(before, "s")))
	}
	return false
}

func hasType(s *openapi3.Schema) bool {
	return (s.Type != nil && len(*s.Type) > 0) || len(s.OneOf)+len(s.AnyOf)+len(s.AllOf) > 0 || len(s.Enum) > 0 || s.Not != nil
}

func parametersWithoutType(o *op) []Finding {
	var out []Finding
	for _, p := range o.params {
		if len(p.Content) > 0 {
			continue
		}
		if p.Schema != nil && p.Schema.Value != nil && hasType(p.Schema.Value) {
			continue
		}
		f := finding("CS-AGENT-005", Input, Static)
		f.Where = paramWhere(p)
		f.Evidence = paramWhere(p) + " declares no type"
		f.Why = "An agent builds a tool's input schema from the parameter types. A parameter without one can be sent as anything, and the call may fail or do the wrong thing."
		f.Fix = "Give the parameter a schema with a type, and constraints where they apply."
		out = append(out, f)
	}
	return out
}

func isObjectType(s *openapi3.Schema) bool {
	return s.Type != nil && s.Type.Is("object")
}

func freeForm(s *openapi3.Schema) bool {
	if s == nil || len(s.OneOf)+len(s.AnyOf)+len(s.AllOf) > 0 || len(s.Properties) > 0 {
		return false
	}
	if s.AdditionalProperties.Schema != nil {
		return false
	}
	// an object that allows no property at all takes no input; it is not free-form
	if h := s.AdditionalProperties.Has; h != nil && !*h {
		return false
	}
	if s.Type == nil || len(*s.Type) == 0 {
		return len(s.Enum) == 0 && s.Items == nil && s.Not == nil
	}
	return isObjectType(s)
}

func freeFormInput(o *op) []Finding {
	var out []Finding
	add := func(where string) {
		f := finding("CS-AGENT-006", Input, Static)
		f.Where = where
		f.Evidence = where + " is an object with no declared properties"
		f.Why = "An agent can only fill in what the schema names. A free-form object gives it no field names or types, so it must invent them, and the server may refuse or misread what it sends."
		f.Fix = "Declare the properties the operation accepts, with types, and mark the required ones."
		out = append(out, f)
	}
	for _, p := range o.params {
		if p.Schema != nil && p.Schema.Value != nil && isObjectType(p.Schema.Value) && freeForm(p.Schema.Value) {
			add(paramWhere(p))
		}
	}
	if o.o.RequestBody != nil && o.o.RequestBody.Value != nil {
		for _, name := range sortedKeys(o.o.RequestBody.Value.Content) {
			mt := o.o.RequestBody.Value.Content[name]
			if mt != nil && mt.Schema != nil && mt.Schema.Value != nil && freeForm(mt.Schema.Value) {
				add("request body " + name)
			}
		}
	}
	return out
}

func sortedKeys(c openapi3.Content) []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

var pageSizeNames = map[string]bool{
	"limit": true, "size": true, "pagesize": true, "perpage": true, "count": true, "top": true,
	"take": true, "max": true, "maxresults": true, "pagelimit": true,
}

// statesLimit finds a maximum written in a description ("between 1 and 100", "at most 50"). An agent
// reads it, so the finding would only repeat what the spec already says, though not as a constraint.
var statesLimit = regexp.MustCompile(`(?i)\b(max(imum)?|at most|up to|no more than|between \d+ and \d+)\b`)

func unboundedPageSize(o *op) []Finding {
	var out []Finding
	for _, p := range o.params {
		if p.In != "query" || p.Schema == nil || p.Schema.Value == nil {
			continue
		}
		name := nonLetters.ReplaceAllString(strings.ToLower(p.Name), "")
		s := p.Schema.Value
		if !pageSizeNames[name] || s.Type == nil || !(s.Type.Is("integer") || s.Type.Is("number")) || s.Max != nil {
			continue
		}
		if statesLimit.MatchString(p.Description) {
			continue
		}
		f := finding("CS-AGENT-007", Input, Heuristic)
		f.Where = paramWhere(p)
		f.Evidence = paramWhere(p) + " has no maximum"
		f.Why = "An agent may ask for everything at once. Without a maximum, one call can return a result too large to read or to pay for."
		f.Fix = "Set a maximum (and a default) on the parameter."
		out = append(out, f)
	}
	return out
}

var identifierName = regexp.MustCompile(`(?i)(^id$|[_-]id$|[a-z]Id$|^uuid$)`)

func looseIdentifier(o *op) []Finding {
	var out []Finding
	for _, p := range o.params {
		if (p.In != "path" && p.In != "query") || p.Schema == nil || p.Schema.Value == nil || !identifierName.MatchString(p.Name) {
			continue
		}
		s := p.Schema.Value
		if s.Type == nil || !s.Type.Is("string") || s.Format != "" || s.Pattern != "" || len(s.Enum) > 0 || s.MaxLength != nil {
			continue
		}
		f := finding("CS-AGENT-008", Input, Heuristic)
		f.Where = paramWhere(p)
		f.Evidence = paramWhere(p) + " is a string with no format, pattern or length"
		f.Why = "An agent can pass any text as an identifier. A format or pattern tells it what a valid one looks like, so it does not make up values."
		f.Fix = "Add a format (such as uuid), a pattern or a maximum length."
		out = append(out, f)
	}
	return out
}

// maxInputDepth is how many levels of object or array an input may nest before it is flagged: past
// this, a model fills the input in less reliably.
const maxInputDepth = 5

func deepInput(o *op) []Finding {
	if o.o.RequestBody == nil || o.o.RequestBody.Value == nil {
		return nil
	}
	var out []Finding
	for _, name := range sortedKeys(o.o.RequestBody.Value.Content) {
		mt := o.o.RequestBody.Value.Content[name]
		if mt == nil || mt.Schema == nil {
			continue
		}
		if d := depth(mt.Schema.Value, map[*openapi3.Schema]bool{}); d > maxInputDepth {
			f := finding("CS-AGENT-009", Input, Heuristic)
			f.Where = "request body " + name
			f.Evidence = fmt.Sprintf("request body %s nests %d levels (limit %d)", name, d, maxInputDepth)
			f.Why = "A model fills in a deeply nested input less reliably, and a mistake deep inside is hard to see in the error."
			f.Fix = "Flatten the input, or split the operation into smaller ones."
			out = append(out, f)
		}
	}
	return out
}

func depth(s *openapi3.Schema, seen map[*openapi3.Schema]bool) int {
	if s == nil || seen[s] {
		return 0
	}
	seen[s] = true
	defer delete(seen, s)
	deepest := 0
	for _, p := range s.Properties {
		if p != nil {
			deepest = max(deepest, depth(p.Value, seen))
		}
	}
	if s.Items != nil {
		deepest = max(deepest, depth(s.Items.Value, seen))
	}
	for _, list := range [][]*openapi3.SchemaRef{s.AllOf, s.OneOf, s.AnyOf} {
		for _, p := range list {
			if p != nil {
				deepest = max(deepest, depth(p.Value, seen))
			}
		}
	}
	if len(s.Properties) > 0 || s.Items != nil {
		return deepest + 1
	}
	return deepest
}

// similarOperations finds operations of one method whose summary and description are the same, on
// different paths. An agent shown both cannot tell which to call.
func similarOperations(ops []*op) []Finding {
	groups := map[string][]*op{}
	var keys []string
	for _, o := range ops {
		s := nonLetters.ReplaceAllString(strings.ToLower(o.o.Summary), "")
		if s == "" {
			continue
		}
		// a different description tells an agent the operations apart
		k := o.method + " " + s + " " + nonLetters.ReplaceAllString(strings.ToLower(o.o.Description), "")
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], o)
	}
	sort.Strings(keys)
	var out []Finding
	for _, k := range keys {
		g := groups[k]
		if len(g) < 2 {
			continue
		}
		for i, o := range g {
			var others []string
			for j, p := range g {
				if i != j {
					others = append(others, p.key)
				}
			}
			f := finding("CS-AGENT-010", Discoverability, Heuristic)
			f.Operation, f.OperationID, f.Line = o.key, o.o.OperationID, o.line
			f.Where = "summary"
			f.Evidence = "same summary \"" + shorten(o.o.Summary) + "\" as " + strings.Join(others, ", ")
			f.Why = "When two tools are described alike, an agent cannot tell which one to call and may pick the wrong one."
			f.Fix = "Give each operation a summary and description that say how it differs from the others, or merge them."
			out = append(out, f)
		}
	}
	return out
}
