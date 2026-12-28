package openapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const (
	// maxExcerptLines bounds the part of a spec shown for one place. A whole spec is not cut.
	maxExcerptLines = 2000
	// maxLineBytes bounds one line: a spec written on one line would otherwise be one enormous row.
	maxLineBytes = 2000
)

// Place names what a message is about. The zero Place is the whole spec.
type Place struct {
	// Method and Path name an operation, Path as the spec writes it. Path alone names a path item.
	Method string
	Path   string
	// Status is the status code an answer had. The declared response that covers it is marked.
	Status int
	// Part and Where are those of a conformance finding: "response header" with a header name,
	// "response status", "response body", or "request" with a parameter name.
	Part  string
	Where string
	// Component is a place such as "components.schemas.Pet", as the Spec Report writes it.
	Component string
	// Ref is a reference inside the document, such as "#/components/schemas/Pet".
	Ref string
	// Pointer is the field of a body that a finding is about.
	Pointer []string
}

func (p Place) whole() bool {
	return p.Method == "" && p.Path == "" && p.Status == 0 && p.Part == "" && p.Where == "" && p.Component == "" && p.Ref == ""
}

// SourceRef is a reference written on one of the lines shown.
type SourceRef struct {
	Line   int
	Ref    string
	Target int
}

// SourceOperation is where an operation starts in the text.
type SourceOperation struct {
	Method string
	Path   string
	Line   int
}

// SourceView is the text of a spec, or the lines of one part of it.
type SourceView struct {
	Title string
	Lines []string
	// First is the number of Lines[0] in the file.
	First int
	// MarkFrom and MarkTo are the lines to point out, 0 when none is.
	MarkFrom int
	MarkTo   int
	// Note says what could not be found or was left out.
	Note string
	// Reformatted is set when a spec written on very long lines is shown indented, so the line
	// numbers are not those of the file.
	Reformatted bool
	Refs        []SourceRef
	// Operations lists the operations of a whole spec.
	Operations []SourceOperation
	// Sections are the fields of an operation or a schema, for the structured view.
	Sections []Section
}

type source struct {
	lines       []string
	root        *yaml.Node
	reformatted bool
	problem     error
}

type found struct {
	key, value *yaml.Node
	from, to   int
}

func openSource(data []byte) source {
	s := source{}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if t := bytes.TrimSpace(data); len(t) > 0 && t[0] == '{' && longestLine(data) > maxLineBytes {
		var out bytes.Buffer
		if json.Indent(&out, t, "", "  ") == nil {
			data, s.reformatted = out.Bytes(), true
		}
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	s.lines = strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	var doc yaml.Node
	if s.problem = yaml.Unmarshal(data, &doc); s.problem == nil && len(doc.Content) > 0 {
		s.root = doc.Content[0]
	}
	return s
}

func longestLine(data []byte) int {
	longest := 0
	for len(data) > 0 {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			i = len(data) - 1
		}
		longest = max(longest, i+1)
		data = data[i+1:]
	}
	return longest
}

func (s source) all() found { return found{value: s.root, from: 1, to: len(s.lines)} }

// child finds key in the mapping of parent, with the lines it takes: up to the next key, or to
// the end of the parent for the last one.
func (s source) child(parent found, key string) (found, bool) {
	n := parent.value
	if n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n == nil {
		return found{}, false
	}
	if n.Kind == yaml.SequenceNode {
		var at int
		if _, err := fmt.Sscan(key, &at); err != nil || at < 0 || at >= len(n.Content) {
			return found{}, false
		}
		to := parent.to
		if at+1 < len(n.Content) {
			to = n.Content[at+1].Line - 1
		}
		item := n.Content[at]
		return found{value: item, from: item.Line, to: s.trim(item.Line, to)}, true
	}
	if n.Kind != yaml.MappingNode {
		return found{}, false
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value != key {
			continue
		}
		k := n.Content[i]
		to := parent.to
		if i+2 < len(n.Content) {
			to = n.Content[i+2].Line - 1
		}
		return found{key: k, value: n.Content[i+1], from: k.Line, to: s.trim(k.Line, to)}, true
	}
	return found{}, false
}

// trim drops what follows a part but belongs to what comes after it or around it: blank lines,
// comments, and in JSON the closing brackets of the parents.
func (s source) trim(from, to int) int {
	to = min(to, len(s.lines))
	indent := indentOf(s.lines[from-1])
	for to > from {
		line := s.lines[to-1]
		t := strings.TrimSpace(line)
		closer := (strings.HasPrefix(t, "}") || strings.HasPrefix(t, "]")) && indentOf(line) < indent
		comment := strings.HasPrefix(t, "#") && indentOf(line) <= indent
		if t != "" && !closer && !comment {
			break
		}
		to--
	}
	return max(to, from)
}

func indentOf(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }

func (s source) walk(keys ...string) (found, bool) {
	at := s.all()
	for _, k := range keys {
		next, ok := s.child(at, k)
		if !ok {
			return found{}, false
		}
		at = next
	}
	return at, true
}

func refKeys(ref string) []string {
	rest, ok := strings.CutPrefix(ref, "#/")
	if !ok {
		return nil
	}
	keys := strings.Split(rest, "/")
	for i := range keys {
		keys[i] = strings.ReplaceAll(strings.ReplaceAll(keys[i], "~1", "/"), "~0", "~")
	}
	return keys
}

// resolve follows a $ref of a part, a few steps at most, so a mark can be put inside what is referred to.
func (s source) resolve(at found) found {
	for range 8 {
		ref, ok := s.child(at, "$ref")
		if !ok || ref.value == nil {
			break
		}
		next, ok := s.walk(refKeys(ref.value.Value)...)
		if !ok {
			break
		}
		at = next
	}
	return at
}

// ViewSource gives the text for a place. A place that is not in the spec gives an error; a mark
// that cannot be placed leaves the part unmarked and says so.
func ViewSource(data []byte, place Place) (SourceView, error) {
	s := openSource(data)
	if place.whole() {
		v := s.view(s.all(), 0)
		v.Operations = s.operations()
		s.markUnreadable(&v)
		return v, nil
	}
	if s.root == nil {
		return SourceView{}, fmt.Errorf("the spec cannot be read as a document, so the place cannot be found in it")
	}
	switch {
	case place.Ref != "":
		keys := refKeys(place.Ref)
		at, ok := s.walk(keys...)
		if len(keys) == 0 || !ok {
			return SourceView{}, fmt.Errorf("%s is not in this spec", place.Ref)
		}
		v := s.view(at, maxExcerptLines)
		v.Title = strings.TrimPrefix(place.Ref, "#/")
		return v, nil
	case place.Component != "":
		return s.viewComponent(place.Component)
	}
	return s.viewOperation(place)
}

func (s source) viewComponent(where string) (SourceView, error) {
	var keys []string
	if parts := strings.SplitN(where, ".", 4); parts[0] == "components" && len(parts) >= 3 {
		name, _, _ := strings.Cut(parts[2], "[")
		keys = []string{"components", parts[1], name}
	} else {
		keys = []string{where}
	}
	at, ok := s.walk(keys...)
	if !ok {
		return SourceView{}, fmt.Errorf("%s is not in this spec", where)
	}
	v := s.view(at, maxExcerptLines)
	v.Title = strings.Join(keys, ".")
	if len(keys) == 3 && keys[1] == "schemas" {
		v.Sections = s.schemaSections(keys[2], at)
	}
	return v, nil
}

var reErrorLine = regexp.MustCompile(`\bline (\d+)`)

// markUnreadable points out the line the parser stopped at, when the text cannot be read.
func (s source) markUnreadable(v *SourceView) {
	if s.problem == nil {
		return
	}
	if m := reErrorLine.FindStringSubmatch(s.problem.Error()); m != nil {
		line, _ := strconv.Atoi(m[1])
		v.MarkFrom = min(max(line, 1), len(s.lines))
		v.MarkTo = v.MarkFrom
	}
	v.Note = joinNotes(v.Note, "The spec cannot be read: "+strings.TrimPrefix(s.problem.Error(), "yaml: "))
}

// pathItem finds the path item for a path as the spec writes it, or for the path of a request that
// was sent: values in place of {names}, perhaps behind a server's base path.
func (s source) pathItem(path string) (found, string, bool) {
	if at, ok := s.walk("paths", path); ok {
		return at, path, true
	}
	paths, ok := s.walk("paths")
	if !ok || paths.value.Kind != yaml.MappingNode {
		return found{}, "", false
	}
	sent := pointerParts(path)
	best, bestScore := "", 0
	for i := 0; i+1 < len(paths.value.Content); i += 2 {
		key := paths.value.Content[i].Value
		parts := pointerParts(key)
		if len(parts) == 0 || len(parts) > len(sent) {
			continue
		}
		literal, match := 0, true
		for j, p := range parts {
			switch got := sent[len(sent)-len(parts)+j]; {
			case strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}"):
			case p == got:
				literal++
			default:
				match = false
			}
		}
		// the longer path wins, then the one with more of its segments written out
		if score := len(parts)*100 + literal + 1; match && score > bestScore {
			best, bestScore = key, score
		}
	}
	if best == "" {
		return found{}, "", false
	}
	at, ok := s.walk("paths", best)
	return at, best, ok
}

func (s source) viewOperation(place Place) (SourceView, error) {
	item, path, ok := s.pathItem(place.Path)
	if ok {
		place.Path = path
	}
	if !ok {
		return SourceView{}, fmt.Errorf("the path %s is not in this spec", place.Path)
	}
	if place.Method == "" {
		v := s.view(item, maxExcerptLines)
		v.Title = place.Path
		return v, nil
	}
	op, ok := s.child(item, strings.ToLower(place.Method))
	if !ok {
		return SourceView{}, fmt.Errorf("%s %s is not in this spec", strings.ToUpper(place.Method), place.Path)
	}
	mark, note, status := s.mark(item, op, place)
	section, certain := mark, 0
	if mark.from > 0 && len(place.Pointer) > 0 {
		if schema, ok := s.bodySchema(mark, place.Part); ok {
			at := s.fieldAt(schema, place.Pointer)
			mark, section, certain = at.mark, at.section, at.certain
			note = joinNotes(note, at.note)
		}
	}
	v := s.view(op, maxExcerptLines)
	v.Title = strings.ToUpper(place.Method) + " " + place.Path
	if status != "" {
		v.Title += " → " + status
	}
	v.Note = joinNotes(note, v.Note)
	if mark.from > 0 {
		// a mark outside the operation is in a component it refers to: show that instead
		if mark.from < op.from || mark.from > op.to {
			title := v.Title
			v = s.view(section, maxExcerptLines)
			v.Title, v.Note = title, joinNotes(note, "Shown from the part of the spec that this operation refers to.")
		}
		v.MarkFrom, v.MarkTo = mark.from, mark.to
	}
	v.Sections = s.operationSections(item, op, status, mark.from, place.Pointer[:certain])
	return v, nil
}

// mark finds the part of an operation that a finding is about.
func (s source) mark(item, op found, place Place) (mark found, note, status string) {
	if place.Part == "request" {
		for _, holder := range []found{op, item} {
			list, ok := s.child(holder, "parameters")
			if !ok {
				continue
			}
			for i := range len(list.value.Content) {
				p, _ := s.child(list, fmt.Sprint(i))
				if name, ok := s.child(s.resolve(p), "name"); ok && strings.EqualFold(name.value.Value, place.Where) {
					return p, "", ""
				}
			}
		}
		if body, ok := s.child(op, "requestBody"); ok {
			return body, "", ""
		}
		return found{}, "", ""
	}
	if place.Status == 0 {
		return found{}, "", ""
	}
	responses, ok := s.child(op, "responses")
	if !ok {
		return found{}, "This operation declares no responses.", ""
	}
	status = fmt.Sprint(place.Status)
	response, ok := s.child(responses, status)
	if !ok {
		response, ok = s.child(responses, status[:1]+"XX")
	}
	if !ok {
		response, ok = s.child(responses, "default")
	}
	if !ok || place.Part == "response status" {
		if !ok {
			return responses, "No response is declared for status " + status + ".", status
		}
		return response, "", status
	}
	if place.Part != "response header" {
		return response, "", status
	}
	inner := s.resolve(response)
	if strings.EqualFold(place.Where, "Content-Type") {
		if content, ok := s.child(inner, "content"); ok {
			return content, "", status
		}
		return response, "", status
	}
	if headers, ok := s.child(inner, "headers"); ok {
		for i := 0; i+1 < len(headers.value.Content); i += 2 {
			if name := headers.value.Content[i].Value; strings.EqualFold(name, place.Where) {
				h, _ := s.child(headers, name)
				return h, "", status
			}
		}
		return headers, "", status
	}
	return response, "", status
}

func joinNotes(a, b string) string { return strings.TrimSpace(a + " " + b) }

// view cuts out the lines of a part; limit 0 takes them all.
func (s source) view(at found, limit int) SourceView {
	v := SourceView{First: at.from, Reformatted: s.reformatted}
	to := at.to
	if limit > 0 && to-at.from+1 > limit {
		to = at.from + limit - 1
		v.Note = fmt.Sprintf("Only the first %d lines are shown; %d more are left out.", limit, at.to-to)
	}
	cut := false
	v.Lines = make([]string, 0, to-at.from+1)
	for _, line := range s.lines[at.from-1 : to] {
		if len(line) > maxLineBytes {
			end := maxLineBytes
			for !utf8.RuneStart(line[end]) {
				end--
			}
			line, cut = line[:end]+" …", true
		}
		v.Lines = append(v.Lines, line)
	}
	if cut {
		v.Note = joinNotes(v.Note, "Very long lines are cut off.")
	}
	v.Refs = s.refs(at.from, to)
	return v
}

func (s source) refs(from, to int) []SourceRef {
	var out []SourceRef
	targets := map[string]int{}
	var visit func(n *yaml.Node)
	visit = func(n *yaml.Node) {
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				k, val := n.Content[i], n.Content[i+1]
				if k.Value == "$ref" && val.Line >= from && val.Line <= to {
					target, seen := targets[val.Value]
					if !seen {
						if at, ok := s.walk(refKeys(val.Value)...); ok && at.key != nil {
							target = at.from
						}
						targets[val.Value] = target
					}
					if target > 0 {
						out = append(out, SourceRef{Line: val.Line, Ref: val.Value, Target: target})
					}
				}
				visit(val)
			}
			return
		}
		for _, c := range n.Content {
			visit(c)
		}
	}
	if s.root != nil {
		visit(s.root)
	}
	return out
}

func (s source) operations() []SourceOperation {
	out := []SourceOperation{}
	paths, ok := s.walk("paths")
	if !ok || paths.value.Kind != yaml.MappingNode {
		return out
	}
	for i := 0; i+1 < len(paths.value.Content); i += 2 {
		path, item := paths.value.Content[i].Value, paths.value.Content[i+1]
		if item.Kind != yaml.MappingNode {
			continue
		}
		for j := 0; j+1 < len(item.Content); j += 2 {
			switch method := strings.ToLower(item.Content[j].Value); method {
			case "get", "put", "post", "delete", "options", "head", "patch", "trace":
				out = append(out, SourceOperation{Method: strings.ToUpper(method), Path: path, Line: item.Content[j].Line})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}
