// Package schemacheck looks at the schemas an agent publishes and finds what would stop another
// agent from building data it accepts, or leaves a value open to two readings.
package schemacheck

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// StepSchemas is the name of the steps.
const StepSchemas = "Schemas"

const (
	maxDepth    = 12
	maxNodes    = 20000
	maxShapes   = 100
	maxFields   = 50
	maxFindings = 50
)

// Checker gathers the shapes and findings of the schemas it is given.
type Checker struct {
	shapes []interop.Shape
	found  map[string][]string
	count  int
	nodes  int
}

var (
	// a name that says the value is a day or a moment
	dateName = regexp.MustCompile(`(?i:^(date|time|timestamp|datetime)$|_(at|date|time)$)|[a-z](Date|Time|At|Timestamp)$`)
	// a description that says how to read one
	zoned  = regexp.MustCompile(`(?i)utc|time ?zone|offset|iso.?8601|rfc.?3339|yyyy-mm-dd|epoch|unix`)
	idName = regexp.MustCompile(`(?i:^id$|_id$)|[a-z]Id$`)
)

// Input checks what a tool or operation takes. root holds what the schema's references point into.
func (c *Checker) Input(name string, schema, root map[string]any) {
	c.shape(name, interop.ShapeInput, schema, root)
}

// Output checks what it gives back.
func (c *Checker) Output(name string, schema, root map[string]any) {
	c.shape(name, interop.ShapeOutput, schema, root)
}

func (c *Checker) shape(name, direction string, schema, root map[string]any) {
	c.count++
	where := name
	if direction == interop.ShapeOutput {
		where += " (output)"
	} else if _, ok := schema["anyOf"]; ok {
		c.add("CS-SCHEMA-004", name)
	} else if _, ok := schema["oneOf"]; ok {
		c.add("CS-SCHEMA-004", name)
	}
	c.walk(where, "", schema, root, 0, map[string]bool{})
	if len(c.shapes) >= maxShapes {
		return
	}
	out := interop.Shape{Name: interop.Clean(name), Direction: direction, Fields: []interop.Field{}}
	fields, required := properties(schema, root, 0)
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		if len(out.Fields) >= maxFields {
			break
		}
		s := follow(fields[field], root)
		format, _ := s["format"].(string)
		out.Fields = append(out.Fields, interop.Field{Name: interop.Clean(field), Type: interop.Clean(typeText(s, root)), Format: interop.Clean(format), Required: required[field]})
	}
	c.shapes = append(c.shapes, out)
}

// properties are those of an object, with those of its allOf parts.
func properties(schema, root map[string]any, depth int) (map[string]map[string]any, map[string]bool) {
	fields, required := map[string]map[string]any{}, map[string]bool{}
	s := follow(schema, root)
	if depth > maxDepth {
		return fields, required
	}
	for _, part := range list(s["allOf"]) {
		f, r := properties(object(part), root, depth+1)
		maps.Copy(fields, f)
		maps.Copy(required, r)
	}
	for name, p := range object(s["properties"]) {
		fields[name] = object(p)
	}
	for _, name := range list(s["required"]) {
		required[fmt.Sprint(name)] = true
	}
	return fields, required
}

func object(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

// follow resolves a chain of local references; it gives the schema itself when it cannot.
func follow(schema, root map[string]any) map[string]any {
	for range maxDepth {
		ref, ok := schema["$ref"].(string)
		if !ok {
			break
		}
		target, ok := resolve(ref, root)
		if !ok {
			break
		}
		schema = target
	}
	return schema
}

// resolve follows a JSON pointer within the document.
func resolve(ref string, root map[string]any) (map[string]any, bool) {
	rest, ok := strings.CutPrefix(ref, "#")
	if !ok {
		return nil, false
	}
	var at any = root
	for _, part := range strings.Split(rest, "/") {
		if part == "" {
			continue
		}
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		m, ok := at.(map[string]any)
		if !ok {
			return nil, false
		}
		if at, ok = m[part]; !ok {
			return nil, false
		}
	}
	m, ok := at.(map[string]any)
	return m, ok
}

func types(s map[string]any) []string {
	switch t := s["type"].(type) {
	case string:
		return []string{t}
	case []any:
		var out []string
		for _, v := range t {
			out = append(out, fmt.Sprint(v))
		}
		return out
	}
	return nil
}

// typeText is the type as one word or two, with the values of an enum.
func typeText(s, root map[string]any) string {
	text := strings.Join(types(s), " or ")
	if items := object(s["items"]); text == "array" && items != nil {
		if of := strings.Join(types(follow(items, root)), " or "); of != "" {
			text = "array of " + of
		}
	}
	if values := list(s["enum"]); len(values) > 0 {
		var words []string
		for _, v := range values[:min(len(values), 20)] {
			words = append(words, fmt.Sprint(v))
		}
		text = strings.TrimSpace(text + " enum(" + strings.Join(words, "|") + ")")
	}
	return text
}

func fits(value any, s map[string]any) bool {
	allowed := types(s)
	if len(allowed) == 0 {
		return true
	}
	if value == nil {
		nullable, _ := s["nullable"].(bool)
		return nullable || slices.Contains(allowed, "null")
	}
	return slices.ContainsFunc(allowed, func(t string) bool {
		switch v := value.(type) {
		case string, time.Time:
			return t == "string"
		case bool:
			return t == "boolean"
		case int, int64, uint64:
			return t == "integer" || t == "number"
		case float64:
			return t == "number" || (t == "integer" && v == math.Trunc(v))
		case []any:
			return t == "array"
		case map[string]any:
			return t == "object"
		}
		return false
	})
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

func (c *Checker) walk(where, field string, s, root map[string]any, depth int, seen map[string]bool) {
	if s == nil {
		return
	}
	c.nodes++
	if depth > maxDepth || c.nodes > maxNodes {
		c.add("CS-SCHEMA-008", where)
		return
	}
	at := where
	if field != "" {
		at += "." + field
	}
	if ref, ok := s["$ref"].(string); ok {
		if !strings.HasPrefix(ref, "#") {
			c.add("CS-SCHEMA-003", at)
			return
		}
		target, ok := resolve(ref, root)
		if !ok {
			c.add("CS-SCHEMA-002", at+" → "+ref)
			return
		}
		// a schema that holds itself is fine, and is looked at once
		if !seen[ref] {
			seen[ref] = true
			c.walk(where, field, target, root, depth+1, seen)
			delete(seen, ref)
		}
		return
	}
	c.values(at, s)
	c.reading(at, field, s)
	for name, p := range object(s["properties"]) {
		c.walk(where, strings.TrimPrefix(field+"."+name, "."), object(p), root, depth+1, seen)
	}
	c.walk(where, field, object(s["items"]), root, depth+1, seen)
	c.walk(where, field, object(s["additionalProperties"]), root, depth+1, seen)
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		for _, part := range list(s[key]) {
			c.walk(where, field, object(part), root, depth+1, seen)
		}
	}
}

// values finds a schema that contradicts itself.
func (c *Checker) values(at string, s map[string]any) {
	if v, ok := s["enum"]; ok {
		if len(list(v)) == 0 {
			c.add("CS-SCHEMA-001", at+" (empty enum)")
		} else if slices.ContainsFunc(list(v), func(e any) bool { return !fits(e, s) }) {
			c.add("CS-SCHEMA-001", at+" (an enum value of another type)")
		}
	}
	if v, ok := s["default"]; ok && !fits(v, s) {
		c.add("CS-SCHEMA-001", at+" (the default is of another type)")
	}
	examples := list(s["examples"])
	if v, ok := s["example"]; ok {
		examples = append(examples, v)
	}
	if slices.ContainsFunc(examples, func(e any) bool { return !fits(e, s) }) {
		c.add("CS-SCHEMA-001", at+" (an example of another type)")
	}
	for _, pair := range [][2]string{{"minimum", "maximum"}, {"minLength", "maxLength"}, {"minItems", "maxItems"}} {
		low, okLow := number(s[pair[0]])
		high, okHigh := number(s[pair[1]])
		if okLow && okHigh && low > high {
			c.add("CS-SCHEMA-001", at+" ("+pair[0]+" above "+pair[1]+")")
		}
	}
}

// reading finds a value that two sides may read differently.
func (c *Checker) reading(at, field string, s map[string]any) {
	name := field[strings.LastIndex(field, ".")+1:]
	format, _ := s["format"].(string)
	description, _ := s["description"].(string)
	switch t := types(s); {
	case slices.Contains(t, "string") && dateName.MatchString(name) && format == "" && s["pattern"] == nil && !zoned.MatchString(description):
		c.add("CS-SCHEMA-005", at)
	case slices.Contains(t, "integer") && idName.MatchString(name) && format != "int32" && s["maximum"] == nil:
		c.add("CS-SCHEMA-006", at)
	}
}

func (c *Checker) add(id, what string) {
	if c.found == nil {
		c.found = map[string][]string{}
	}
	what = interop.Clean(what)
	if !slices.Contains(c.found[id], what) {
		c.found[id] = append(c.found[id], what)
	}
}

// Shapes are the shapes that were checked, by name.
func (c *Checker) Shapes() []interop.Shape { return c.shapes }

var explain = map[string]interop.Step{
	"CS-SCHEMA-001": {Status: interop.Failed, Detail: "a schema contradicts itself", Why: "Another agent cannot build a value that satisfies it, or is misled.", Fix: "Make the default, examples, enum and limits agree with the type."},
	"CS-SCHEMA-002": {Status: interop.Failed, Detail: "a reference leads nowhere", Why: "A client cannot read the schema.", Fix: "Point $ref at a definition that is in the document."},
	"CS-SCHEMA-003": {Status: interop.Warned, Detail: "a reference to another document", Why: "A client may not fetch it.", Fix: "Put the definition in the same document."},
	"CS-SCHEMA-004": {Status: interop.Warned, Detail: "the input can have several shapes (anyOf or oneOf at the top)", Why: "Many clients cannot build such an input.", Fix: "Offer one object, or one tool for each shape."},
	"CS-SCHEMA-005": {Status: interop.Warned, Detail: "a date or time with no format or time zone (judged from the name)", Why: "Two agents may read it differently.", Fix: `Give "format": "date" or "date-time", or say the zone in the description.`},
	"CS-SCHEMA-006": {Status: interop.Passed, Detail: "a whole number as identifier, which some languages round when it is very large", Fix: ""},
	"CS-SCHEMA-008": {Status: interop.NotChecked, Detail: "too deep or too large to read to the end"},
}

// Steps sums up what was found; none when no schema was given.
func (c *Checker) Steps() []interop.Step {
	if c.count == 0 {
		return nil
	}
	var out []interop.Step
	for _, id := range slices.Sorted(maps.Keys(c.found)) {
		s := explain[id]
		s.Name, s.CheckID = StepSchemas, id
		what := slices.Sorted(slices.Values(c.found[id]))
		listed := strings.Join(what[:min(len(what), maxFindings)], ", ")
		if rest := len(what) - maxFindings; rest > 0 {
			listed += fmt.Sprintf(" and %d more", rest)
		}
		s.Detail = fmt.Sprintf("%s (%d): %s", s.Detail, len(what), listed)
		out = append(out, s)
	}
	if len(out) == 0 {
		out = []interop.Step{{Name: StepSchemas, Status: interop.Passed, Detail: fmt.Sprintf("%d schemas read, nothing that stands in the way", c.count)}}
	}
	return out
}
