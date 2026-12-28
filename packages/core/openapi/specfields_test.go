package openapi

import (
	"slices"
	"strings"
	"testing"
)

const fieldsSpec = `openapi: VERSION
info: {title: t, version: "1"}
paths:
  /pets/{id}:
    get:
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                required: [items]
                properties:
                  items:
                    type: array
                    items:
                      $ref: '#/components/schemas/Pet'
                  shape:
                    oneOf:
                      - type: object
                        properties:
                          side: {type: integer}
                      - type: string
                  both:
                    allOf:
                      - $ref: '#/components/schemas/Named'
                      - type: object
                        properties:
                          extra: {type: boolean}
components:
  schemas:
    Named:
      type: object
      required: [name]
      properties:
        name: {type: string}
    Pet:
      type: object
      required: [name]
      properties:
        name: {type: string}
        age:
          type: integer
        friend:
          $ref: '#/components/schemas/Pet'
`

func viewField(t *testing.T, version string, path string, pointer ...string) SourceView {
	t.Helper()
	v, err := ViewSource([]byte(strings.Replace(fieldsSpec, "VERSION", version, 1)),
		Place{Method: "GET", Path: path, Status: 200, Part: "response body", Pointer: pointer})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func markedLine(v SourceView) string { return strings.TrimSpace(v.Lines[v.MarkFrom-v.First]) }

// markedPath lists the names down to each marked field.
func markedPath(fields []Field, above []string) []string {
	var out []string
	for _, f := range fields {
		path := append(slices.Clone(above), f.Name)
		if f.Marked {
			out = append(out, strings.Join(path, "."))
		}
		out = append(out, markedPath(f.Children, path)...)
	}
	return out
}

func openSection(t *testing.T, v SourceView) Section {
	t.Helper()
	for _, s := range v.Sections {
		if s.Open {
			return s
		}
	}
	t.Fatalf("no section is open: %+v", v.Sections)
	return Section{}
}

func TestViewSource_MarksTheFieldOfAFinding(t *testing.T) {
	for _, version := range []string{"3.0.3", "3.1.0"} {
		t.Run(version, func(t *testing.T) {
			// through an array and a reference, into the component
			v := viewField(t, version, "/pets/{id}", "items", "0", "age")
			if markedLine(v) != "age:" || v.Lines[0] != "    Pet:" {
				t.Fatalf("marked %q in %q", markedLine(v), v.Lines[0])
			}
			if got := markedPath(openSection(t, v).Fields, nil); !slices.Equal(got, []string{"items.age"}) {
				t.Errorf("structured mark: %v", got)
			}
			// a schema that holds itself is followed only as far as the pointer goes
			v = viewField(t, version, "/pets/{id}", "items", "1", "friend", "friend", "age")
			if got := markedPath(openSection(t, v).Fields, nil); !slices.Equal(got, []string{"items.friend.friend.age"}) {
				t.Errorf("recursive mark: %v", got)
			}
			// a field declared by one branch of allOf is certain
			v = viewField(t, version, "/pets/{id}", "both", "name")
			if markedLine(v) != "name: {type: string}" || v.Note != "Shown from the part of the spec that this operation refers to." {
				t.Errorf("allOf: %q, %q", markedLine(v), v.Note)
			}
		})
	}
}

func TestViewSource_NeverGuessesAField(t *testing.T) {
	for _, c := range []struct {
		pointer    []string
		line, note string
	}{
		{[]string{"shape", "side"}, "shape:", "one of several shapes (oneOf)"},
		{[]string{"items", "0", "colour"}, "items:", `does not declare "colour"`},
		{[]string{"nothing"}, "schema:", `does not declare "nothing"`},
	} {
		v := viewField(t, "3.0.3", "/pets/{id}", c.pointer...)
		if v.MarkFrom == 0 || !strings.Contains(v.Note, c.note) {
			t.Errorf("%v: line %d, note %q", c.pointer, v.MarkFrom, v.Note)
			continue
		}
		if line := markedLine(v); line != c.line && !strings.HasPrefix(line, "$ref") {
			t.Errorf("%v: marked %q", c.pointer, line)
		}
	}
}

func TestViewSource_APathThatWasSent(t *testing.T) {
	v := viewField(t, "3.0.3", "/v2/pets/42", "items")
	if v.Title != "GET /pets/{id} → 200" || markedLine(v) != "items:" {
		t.Errorf("%q, marked %q", v.Title, markedLine(v))
	}
}

func TestViewSource_Sections(t *testing.T) {
	v := viewField(t, "3.0.3", "/pets/{id}")
	var titles []string
	for _, s := range v.Sections {
		titles = append(titles, s.Title)
	}
	if !slices.Equal(titles, []string{"Parameters", "Response 200 (application/json)"}) {
		t.Fatalf("%v", titles)
	}
	items := v.Sections[1].Fields[0]
	if items.Type != "array of Pet" || !items.Required || items.Ref != "#/components/schemas/Pet" || items.Children != nil {
		t.Fatalf("%+v", items)
	}
	pet := ViewFields([]byte(fieldsSpec), items.Ref)
	if len(pet) != 3 || pet[0].Name != "name" || !pet[0].Required || pet[2].Ref != "#/components/schemas/Pet" {
		t.Fatalf("%+v", pet)
	}
}

func TestViewSource_UnreadableSpecPointsAtTheLine(t *testing.T) {
	v, err := ViewSource([]byte("openapi: 3.0.3\ninfo:\n  title: [\npaths: {}\n"), Place{})
	if err != nil || v.MarkFrom == 0 || !strings.Contains(v.Note, "cannot be read") {
		t.Fatalf("%v: line %d, note %q", err, v.MarkFrom, v.Note)
	}
}

func TestJSONPointerRoundTrip(t *testing.T) {
	steps := []string{"a/b", "c~d", "0"}
	if got := PointerSteps(JSONPointer(steps)); !slices.Equal(got, steps) {
		t.Errorf("%v", got)
	}
}
