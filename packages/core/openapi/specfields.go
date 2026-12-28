package openapi

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// The fields a spec declares, read from the text so that each one knows its line.

const (
	// a schema that holds itself through a YAML alias, or a very large one, must still end
	maxFieldDepth = 12
	maxFields     = 2000
)

// Field is one field, parameter or header of the structured view.
type Field struct {
	Name     string
	Type     string
	Required bool
	// Ref is set when the fields below are those of a referenced part, to be asked for when the
	// reader opens it.
	Ref      string
	Marked   bool
	Children []Field
}

// Section is one group of the structured view: the parameters, the request body or one response.
type Section struct {
	Title  string
	Marked bool
	// Open is set on the section the message is about.
	Open   bool
	Fields []Field
}

// JSONPointer writes the steps into a body as one JSON pointer, "" for none.
func JSONPointer(steps []string) string {
	var b strings.Builder
	for _, s := range steps {
		b.WriteString("/" + strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1"))
	}
	return b.String()
}

// PointerSteps reads what JSONPointer writes.
func PointerSteps(pointer string) []string {
	if pointer == "" {
		return nil
	}
	return refKeys("#" + pointer)
}

// located is where the field a pointer names is declared.
type located struct {
	mark, section found
	// certain is how many steps of the pointer led to the mark.
	certain int
	note    string
}

// follow goes through references, keeping the last one as the section the fields are written in.
func (s source) follow(at, section found) (found, found) {
	for range 8 {
		ref, ok := s.child(at, "$ref")
		if !ok || ref.value == nil {
			break
		}
		next, ok := s.walk(refKeys(ref.value.Value)...)
		if !ok {
			break
		}
		at, section = next, next
	}
	return at, section
}

// content picks the JSON media type of a request body or a response, or the only kind there is.
func (s source) content(holder found) (string, found, bool) {
	content, ok := s.child(holder, "content")
	if !ok || content.value.Kind != yaml.MappingNode || len(content.value.Content) < 2 {
		return "", found{}, false
	}
	name := content.value.Content[0].Value
	for i := 0; i+1 < len(content.value.Content); i += 2 {
		ct := content.value.Content[i].Value
		if ct == "application/json" || (strings.Contains(ct, "json") && !strings.Contains(name, "json")) {
			name = ct
		}
	}
	media, _ := s.child(content, name)
	return name, media, true
}

// bodySchema is the schema of the response or request body that was marked.
func (s source) bodySchema(mark found, part string) (found, bool) {
	if part != "response body" && !strings.HasPrefix(part, "request body") && part != "request" {
		return found{}, false
	}
	holder := s.resolve(mark)
	_, media, ok := s.content(holder)
	if !ok {
		return found{}, false
	}
	return s.child(media, "schema")
}

type candidate struct{ at, section found }

// declared finds the property name in a schema and in every schema it combines with allOf.
func (s source) declared(at, section found, name string, depth int) []candidate {
	if props, ok := s.child(at, "properties"); ok {
		if p, ok := s.child(props, name); ok {
			return []candidate{{p, section}}
		}
	}
	var out []candidate
	if all, ok := s.child(at, "allOf"); ok && depth < maxFieldDepth {
		for i := range len(all.value.Content) {
			branch, _ := s.child(all, strconv.Itoa(i))
			b, sec := s.follow(branch, section)
			out = append(out, s.declared(b, sec, name, depth+1)...)
		}
	}
	return out
}

// inShapes says whether one of the oneOf or anyOf shapes declares name.
func (s source) inShapes(at found, name string) string {
	for _, keyword := range []string{"oneOf", "anyOf"} {
		list, ok := s.child(at, keyword)
		if !ok {
			continue
		}
		for i := range len(list.value.Content) {
			branch, _ := s.child(list, strconv.Itoa(i))
			b, sec := s.follow(branch, at)
			if len(s.declared(b, sec, name, 0)) > 0 {
				return keyword
			}
		}
	}
	return ""
}

// fieldAt walks a schema along a pointer into the body. Where the spec does not say for certain
// which declaration applies, the nearest certain parent is marked and the note says why.
func (s source) fieldAt(schema found, pointer []string) located {
	out := located{mark: schema, section: schema}
	at, section := schema, schema
	for i, step := range pointer {
		at, section = s.follow(at, section)
		if _, err := strconv.Atoi(step); err == nil {
			if items, ok := s.child(at, "items"); ok {
				at = items
				out = located{mark: items, section: section, certain: i + 1}
				continue
			}
		}
		matches := s.declared(at, section, step, 0)
		if len(matches) == 1 {
			at, section = matches[0].at, matches[0].section
			out = located{mark: at, section: section, certain: i + 1}
			continue
		}
		if len(matches) > 1 {
			out.note = fmt.Sprintf("%q is declared more than once (allOf), so the nearest certain part is marked.", step)
			return out
		}
		if more, ok := s.child(at, "additionalProperties"); ok && more.value.Kind == yaml.MappingNode {
			at = more
			out = located{mark: more, section: section, certain: i + 1}
			continue
		}
		if keyword := s.inShapes(at, step); keyword != "" {
			out.note = fmt.Sprintf("%q is declared in one of several shapes (%s), so the nearest certain part is marked.", step, keyword)
			return out
		}
		out.note = fmt.Sprintf("The spec does not declare %q here, so the part that would hold it is marked.", step)
		return out
	}
	return out
}

type fieldBuilder struct {
	s     source
	mark  int
	count int
}

func scalar(s source, at found, key string) string {
	if c, ok := s.child(at, key); ok && c.value.Kind == yaml.ScalarNode {
		return c.value.Value
	}
	return ""
}

func (s source) list(at found, key string) []string {
	c, ok := s.child(at, key)
	if !ok || c.value.Kind != yaml.SequenceNode {
		return nil
	}
	out := make([]string, len(c.value.Content))
	for i, n := range c.value.Content {
		out[i] = n.Value
	}
	return out
}

func refName(ref string) string { return ref[strings.LastIndex(ref, "/")+1:] }

// typeOf says in a few words what a schema allows.
func (b *fieldBuilder) typeOf(at found, depth int) string {
	if ref := scalar(b.s, at, "$ref"); ref != "" {
		return refName(ref)
	}
	kind := scalar(b.s, at, "type")
	if several := b.s.list(at, "type"); len(several) > 0 {
		kind = strings.Join(several, " | ")
	}
	if kind == "array" {
		if items, ok := b.s.child(at, "items"); ok && depth < maxFieldDepth {
			return "array of " + b.typeOf(items, depth+1)
		}
	}
	for _, keyword := range []string{"oneOf", "anyOf"} {
		if _, ok := b.s.child(at, keyword); ok {
			return keyword
		}
	}
	if kind == "" {
		if _, ok := b.s.child(at, "properties"); ok {
			kind = "object"
		} else if _, ok := b.s.child(at, "allOf"); ok {
			kind = "object"
		} else {
			kind = "any"
		}
	}
	if format := scalar(b.s, at, "format"); format != "" {
		kind += " (" + format + ")"
	}
	if enum := b.s.list(at, "enum"); len(enum) > 0 {
		if len(enum) > 6 {
			enum = append(enum[:6:6], "…")
		}
		kind += ": " + strings.Join(enum, ", ")
	}
	if scalar(b.s, at, "nullable") == "true" {
		kind += " | null"
	}
	return kind
}

// field describes one schema. want is the rest of the pointer to the marked field, nil away from
// it: a reference is opened only on that way, so a schema that holds itself stays finite.
func (b *fieldBuilder) field(name string, decl, schema found, required bool, want []string, depth int) Field {
	b.count++
	f := Field{Name: name, Required: required, Type: b.typeOf(schema, 0)}
	f.Marked = want != nil && len(want) == 0 && decl.from == b.mark
	if depth >= maxFieldDepth || b.count > maxFields {
		return f
	}
	at := schema
	ref := scalar(b.s, at, "$ref")
	// an array shows the fields of its items
	if ref == "" && scalar(b.s, at, "type") == "array" {
		if items, ok := b.s.child(at, "items"); ok {
			if len(want) > 0 {
				if _, err := strconv.Atoi(want[0]); err == nil {
					want = want[1:]
					if len(want) == 0 && items.from == b.mark {
						f.Marked = true
					}
				}
			}
			at, ref = items, scalar(b.s, items, "$ref")
		}
	} else if ref != "" && len(want) > 0 {
		if target, ok := b.s.walk(refKeys(ref)...); ok && scalar(b.s, target, "type") == "array" {
			if _, err := strconv.Atoi(want[0]); err == nil {
				want = want[1:]
			}
		}
	}
	if ref != "" {
		if len(want) == 0 {
			if target, ok := b.s.walk(refKeys(ref)...); ok && b.hasFields(target) {
				f.Ref = ref
			}
			return f
		}
		at, _ = b.s.follow(at, at)
		if items, ok := b.s.child(at, "items"); ok && scalar(b.s, at, "type") == "array" {
			at, _ = b.s.follow(items, items)
		}
	}
	f.Children = b.fields(at, want, depth+1)
	return f
}

func (b *fieldBuilder) hasFields(at found) bool {
	for _, key := range []string{"properties", "allOf", "oneOf", "anyOf", "items", "additionalProperties"} {
		if c, ok := b.s.child(at, key); ok && c.value.Kind != yaml.ScalarNode {
			return true
		}
	}
	return false
}

// fields lists what a schema declares, the schemas combined with allOf included.
func (b *fieldBuilder) fields(at found, want []string, depth int) []Field {
	if depth >= maxFieldDepth || b.count > maxFields {
		return nil
	}
	required := b.s.list(at, "required")
	var out []Field
	next := func(name string) []string {
		if len(want) > 0 && want[0] == name {
			return want[1:]
		}
		return nil
	}
	if props, ok := b.s.child(at, "properties"); ok && props.value.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(props.value.Content); i += 2 {
			name := props.value.Content[i].Value
			p, ok := b.s.child(props, name)
			if !ok || b.count > maxFields {
				break
			}
			out = append(out, b.field(name, p, p, slices.Contains(required, name), next(name), depth))
		}
	}
	if all, ok := b.s.child(at, "allOf"); ok {
		for i := range len(all.value.Content) {
			branch, _ := b.s.child(all, strconv.Itoa(i))
			target, _ := b.s.follow(branch, branch)
			for _, f := range b.fields(target, want, depth+1) {
				f.Required = f.Required || slices.Contains(required, f.Name)
				out = append(out, f)
			}
		}
		// a branch may only say which fields of another branch are required
		for i := range len(all.value.Content) {
			branch, _ := b.s.child(all, strconv.Itoa(i))
			for _, name := range b.s.list(branch, "required") {
				for j := range out {
					out[j].Required = out[j].Required || out[j].Name == name
				}
			}
		}
	}
	for _, keyword := range []string{"oneOf", "anyOf"} {
		if list, ok := b.s.child(at, keyword); ok {
			for i := range len(list.value.Content) {
				branch, _ := b.s.child(list, strconv.Itoa(i))
				out = append(out, b.field(fmt.Sprintf("shape %d of %s", i+1, keyword), branch, branch, false, nil, depth))
			}
		}
	}
	if more, ok := b.s.child(at, "additionalProperties"); ok && more.value.Kind == yaml.MappingNode {
		var rest []string
		if len(want) > 0 && !slices.ContainsFunc(out, func(f Field) bool { return f.Name == want[0] }) {
			rest = want[1:]
		}
		out = append(out, b.field("(any other name)", more, more, false, rest, depth))
	}
	return out
}

// body is the fields of a whole body: those of an object, or one row for anything else.
func (b *fieldBuilder) body(schema found, want []string) []Field {
	at, _ := b.s.follow(schema, schema)
	if scalar(b.s, at, "type") != "array" {
		if fields := b.fields(at, want, 0); len(fields) > 0 {
			return fields
		}
	}
	return []Field{b.field("(body)", schema, schema, false, want, 0)}
}

func (s source) schemaSections(name string, at found) []Section {
	b := &fieldBuilder{s: s}
	return []Section{{Title: name, Open: true, Fields: b.body(at, nil)}}
}

// operationSections lays out what an operation takes and answers. status is the answer a message is
// about, mark the line pointed out and pointer the way to it through a body.
func (s source) operationSections(item, op found, status string, mark int, pointer []string) []Section {
	b := &fieldBuilder{s: s, mark: mark}
	var out []Section
	onMark := func(at found) bool { return mark > 0 && at.from == mark }

	params := Section{Title: "Parameters"}
	seen := map[string]bool{}
	for _, holder := range []found{op, item} {
		list, ok := s.child(holder, "parameters")
		if !ok {
			continue
		}
		for i := range len(list.value.Content) {
			decl, _ := s.child(list, strconv.Itoa(i))
			p := s.resolve(decl)
			name, in := scalar(s, p, "name"), scalar(s, p, "in")
			if name == "" || seen[in+" "+name] {
				continue
			}
			seen[in+" "+name] = true
			schema, _ := s.child(p, "schema")
			f := b.field(name, decl, schema, scalar(s, p, "required") == "true", nil, 0)
			f.Type = in + " · " + f.Type
			f.Marked = onMark(decl)
			params.Open = params.Open || f.Marked
			params.Fields = append(params.Fields, f)
		}
	}
	if len(params.Fields) > 0 {
		out = append(out, params)
	}

	if decl, ok := s.child(op, "requestBody"); ok {
		section := Section{Title: "Request body", Marked: onMark(decl)}
		if ct, media, ok := s.content(s.resolve(decl)); ok {
			section.Title += " (" + ct + ")"
			if schema, ok := s.child(media, "schema"); ok {
				var want []string
				if status == "" && mark > 0 {
					want = pointer
				}
				section.Fields = b.body(schema, want)
			}
		}
		section.Open = status == "" && mark > 0 && !params.Open
		out = append(out, section)
	}

	responses, ok := s.child(op, "responses")
	if !ok || responses.value.Kind != yaml.MappingNode {
		return out
	}
	about := ""
	if status != "" {
		for _, code := range []string{status, status[:1] + "XX", "default"} {
			if _, ok := s.child(responses, code); ok && about == "" {
				about = code
			}
		}
	}
	for i := 0; i+1 < len(responses.value.Content); i += 2 {
		code := responses.value.Content[i].Value
		decl, _ := s.child(responses, code)
		response := s.resolve(decl)
		section := Section{Title: "Response " + code, Marked: onMark(decl), Open: code == about}
		if headers, ok := s.child(response, "headers"); ok && headers.value.Kind == yaml.MappingNode {
			for j := 0; j+1 < len(headers.value.Content); j += 2 {
				name := headers.value.Content[j].Value
				h, _ := s.child(headers, name)
				target := s.resolve(h)
				schema, _ := s.child(target, "schema")
				f := b.field(name, h, schema, scalar(s, target, "required") == "true", nil, 0)
				f.Type = "header · " + f.Type
				f.Marked = code == about && onMark(h)
				section.Fields = append(section.Fields, f)
			}
		}
		if ct, media, ok := s.content(response); ok {
			section.Title += " (" + ct + ")"
			content, _ := s.child(response, "content")
			section.Marked = section.Marked || (code == about && onMark(content))
			if schema, ok := s.child(media, "schema"); ok {
				var want []string
				if code == about && mark > 0 {
					want = pointer
				}
				section.Fields = append(section.Fields, b.body(schema, want)...)
			}
		}
		out = append(out, section)
	}
	if status != "" && about == "" {
		out = append(out, Section{Title: "Response " + status + ": not declared", Marked: true, Open: true})
	}
	return out
}

// ViewFields gives the fields of a referenced part, for a reference opened in the structured view.
func ViewFields(data []byte, ref string) []Field {
	s := openSource(data)
	keys := refKeys(ref)
	at, ok := s.walk(keys...)
	if len(keys) == 0 || !ok {
		return nil
	}
	b := &fieldBuilder{s: s}
	return b.body(at, nil)
}
