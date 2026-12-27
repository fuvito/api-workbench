package openapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const viewYAML = `openapi: 3.0.3
info:
  title: Pets
  version: "1"
paths:
  /pets/{id}:
    parameters:
      - name: id
        in: path
        required: true
        schema:
          type: string
    get:
      responses:
        "200":
          description: ok
          headers:
            X-Total-Count:
              schema:
                type: integer
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Pet'
        "404":
          $ref: '#/components/responses/Missing'

    delete:
      responses:
        default:
          description: gone
components:
  responses:
    Missing:
      description: not found
      headers:
        X-Reason:
          schema:
            type: string
  schemas:
    Pet:
      type: object
      properties:
        parent:
          $ref: '#/components/schemas/Pet'
`

func view(t *testing.T, data string, place Place) SourceView {
	t.Helper()
	v, err := ViewSource([]byte(data), place)
	if err != nil {
		t.Fatalf("ViewSource(%+v): %v", place, err)
	}
	return v
}

func marked(v SourceView) string {
	if v.MarkFrom == 0 {
		return ""
	}
	return strings.TrimSpace(strings.Join(v.Lines[v.MarkFrom-v.First:v.MarkTo-v.First+1], "\n"))
}

func TestViewSourceWholeSpecListsOperations(t *testing.T) {
	v := view(t, viewYAML, Place{})
	if v.First != 1 || len(v.Lines) != strings.Count(viewYAML, "\n") {
		t.Fatalf("first %d, %d lines", v.First, len(v.Lines))
	}
	got := ""
	for _, o := range v.Operations {
		got += fmt.Sprintf("%s %s %s;", o.Method, o.Path, strings.TrimSpace(v.Lines[o.Line-1]))
	}
	if got != "GET /pets/{id} get:;DELETE /pets/{id} delete:;" {
		t.Errorf("operations: %s", got)
	}
	if len(v.Refs) != 3 || strings.TrimSpace(v.Lines[v.Refs[0].Target-1]) != "Pet:" {
		t.Errorf("refs: %+v", v.Refs)
	}
}

func TestViewSourceOperation(t *testing.T) {
	cases := []struct {
		name       string
		place      Place
		title      string
		markStarts string
		note       string
	}{
		{"response", Place{Method: "GET", Path: "/pets/{id}", Status: 200, Part: "response body"}, "GET /pets/{id} → 200", `"200":`, ""},
		{"header", Place{Method: "GET", Path: "/pets/{id}", Status: 200, Part: "response header", Where: "x-total-count"}, "GET /pets/{id} → 200", "X-Total-Count:", ""},
		{"content type", Place{Method: "GET", Path: "/pets/{id}", Status: 200, Part: "response header", Where: "Content-Type"}, "GET /pets/{id} → 200", "content:", ""},
		{"header of a referred response", Place{Method: "GET", Path: "/pets/{id}", Status: 404, Part: "response header", Where: "X-Reason"}, "GET /pets/{id} → 404", "X-Reason:", "refers to"},
		{"undeclared status", Place{Method: "GET", Path: "/pets/{id}", Status: 503, Part: "response status"}, "GET /pets/{id} → 503", "responses:", "No response is declared for status 503"},
		{"default", Place{Method: "delete", Path: "/pets/{id}", Status: 204}, "DELETE /pets/{id} → 204", "default:", ""},
		{"parameter of the path", Place{Method: "GET", Path: "/pets/{id}", Part: "request", Where: "id"}, "GET /pets/{id}", "- name: id", "refers to"},
		{"operation alone", Place{Method: "GET", Path: "/pets/{id}"}, "GET /pets/{id}", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := view(t, viewYAML, c.place)
			if v.Title != c.title {
				t.Errorf("title %q, want %q", v.Title, c.title)
			}
			if got := marked(v); !strings.HasPrefix(got, c.markStarts) || (c.markStarts == "") != (got == "") {
				t.Errorf("marked %q, want it to start with %q", got, c.markStarts)
			}
			if (c.note == "") != (v.Note == "") || !strings.Contains(v.Note, c.note) {
				t.Errorf("note %q, want %q", v.Note, c.note)
			}
		})
	}
}

func TestViewSourcePartEndsBeforeTheNextOne(t *testing.T) {
	v := view(t, viewYAML, Place{Method: "GET", Path: "/pets/{id}"})
	last := v.Lines[len(v.Lines)-1]
	if strings.TrimSpace(v.Lines[0]) != "get:" || !strings.Contains(last, "Missing") {
		t.Errorf("first %q, last %q", v.Lines[0], last)
	}
}

func TestViewSourceRefAndComponent(t *testing.T) {
	for _, p := range []Place{{Ref: "#/components/schemas/Pet"}, {Component: "components.schemas.Pet.properties.parent"}} {
		v := view(t, viewYAML, p)
		if strings.TrimSpace(v.Lines[0]) != "Pet:" || len(v.Refs) != 1 {
			t.Errorf("%+v: %q, refs %v", p, v.Lines[0], v.Refs)
		}
	}
}

func TestViewSourcePlaceThatIsNotThere(t *testing.T) {
	for _, p := range []Place{{Method: "PUT", Path: "/pets/{id}"}, {Path: "/none"}, {Ref: "#/components/schemas/None"}, {Ref: "other.yaml#/A"}, {Component: "components.schemas.None"}} {
		if _, err := ViewSource([]byte(viewYAML), p); err == nil {
			t.Errorf("%+v: no error", p)
		}
	}
}

func TestViewSourceJSONLeavesTheParentsBracketsOut(t *testing.T) {
	const spec = `{
  "openapi": "3.1.0",
  "paths": {
    "/a": {
      "get": {
        "responses": {
          "200": {
            "description": "ok"
          }
        }
      }
    }
  }
}`
	v := view(t, spec, Place{Method: "GET", Path: "/a", Status: 200})
	if got := v.Lines[len(v.Lines)-1]; got != "      }" {
		t.Errorf("last line of the operation %q", got)
	}
	if got := marked(v); got != "\"200\": {\n            \"description\": \"ok\"\n          }" {
		t.Errorf("marked %q", got)
	}
}

func TestViewSourceIndentsASpecWrittenOnOneLine(t *testing.T) {
	doc := map[string]any{"openapi": "3.0.3", "paths": map[string]any{"/a": map[string]any{"get": map[string]any{"summary": strings.Repeat("x", 3000)}}}}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	v := view(t, string(data), Place{})
	if !v.Reformatted || len(v.Lines) < 5 || !strings.Contains(v.Note, "long lines") {
		t.Errorf("reformatted %v, %d lines, note %q", v.Reformatted, len(v.Lines), v.Note)
	}
}

func TestViewSourceTextThatIsNotADocument(t *testing.T) {
	if v := view(t, "a: [\n", Place{}); len(v.Lines) != 1 {
		t.Errorf("lines: %v", v.Lines)
	}
}

func TestViewSourceCutsAVeryLongPart(t *testing.T) {
	spec := "components:\n  schemas:\n    Big:\n" + strings.Repeat("      a: 1\n", maxExcerptLines+10)
	v := view(t, spec, Place{Ref: "#/components/schemas/Big"})
	if len(v.Lines) != maxExcerptLines || !strings.Contains(v.Note, "11 more") {
		t.Errorf("%d lines, note %q", len(v.Lines), v.Note)
	}
}
