package openapi

import (
	"fmt"
	"strings"
	"testing"
)

func specWithKeyword(version, place string) []byte {
	schema := `{type: object, properties: {items: {type: array, optional: true, x-note: a, items: {type: string}}}}`
	if place == "component" {
		return []byte(fmt.Sprintf("openapi: %s\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {$ref: \"#/components/schemas/Thing\"}\ncomponents:\n  schemas:\n    Thing: %s\n", version, schema))
	}
	return []byte(fmt.Sprintf("openapi: %s\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: %s\n", version, schema))
}

// B-237: 3.1 allows a keyword the app does not know, so the spec loads and lint names it.
func TestA31SpecWithAnUnknownKeywordLoadsAndSaysSo(t *testing.T) {
	for _, place := range []string{"inline", "component"} {
		data := specWithKeyword("3.1.0", place)
		if _, err := ParseBytes(data, "yaml"); err != nil {
			t.Fatalf("%s: %v", place, err)
		}
		var said []string
		for _, issue := range Inspect(data, "yaml").Issues {
			if issue.Check == "CS-SPEC-012" {
				said = append(said, issue.What)
			}
			if issue.Severity == SpecError {
				t.Errorf("%s: an error: %s", place, issue.What)
			}
		}
		if len(said) != 1 || !strings.Contains(said[0], `"optional"`) {
			t.Errorf("%s: said %q", place, said)
		}
	}
}

func TestA30SpecWithAnUnknownKeywordIsStillRefused(t *testing.T) {
	if _, err := ParseBytes(specWithKeyword("3.0.3", "inline"), "yaml"); err == nil || !strings.Contains(err.Error(), "optional") {
		t.Errorf("got %v", err)
	}
}
