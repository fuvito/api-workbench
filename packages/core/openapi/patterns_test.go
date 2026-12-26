package openapi

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

const lookbehindSpec = `openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /a:
    get:
      operationId: a
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {$ref: "#/components/schemas/Thing"}
components:
  schemas:
    Thing:
      type: object
      properties:
        name: {type: string, pattern: '(?<![\s\S])[a-z]+'}
        code: {type: string, pattern: '^[0-9]+$'}
`

// B-229: one unreadable pattern must not refuse the whole spec, and must not look checked.
func TestAPatternGoCannotReadIsSkippedAndSaid(t *testing.T) {
	spec, err := ParseBytes([]byte(lookbehindSpec), "yaml")
	if err != nil {
		t.Fatalf("the spec must load: %v", err)
	}
	got := spec.UncheckedPatterns()
	if len(got) != 1 || got[0].Where != "components.schemas.Thing" || got[0].Pattern != `(?<![\s\S])[a-z]+` {
		t.Fatalf("%+v", got)
	}
	resp := func(body string) *domain.Response {
		return &domain.Response{StatusCode: 200, Headers: []domain.Header{{Name: "Content-Type", Value: "application/json"}}, Body: []byte(body)}
	}
	if errs := ValidateResponse(spec, "a", resp(`{"name":"ANY THING","code":"12"}`)); len(errs) != 0 {
		t.Errorf("a skipped pattern compares nothing: %v", errs)
	}
	if errs := ValidateResponse(spec, "a", resp(`{"code":"x"}`)); len(errs) == 0 {
		t.Error("readable patterns are still checked")
	}

	report := Inspect([]byte(lookbehindSpec), "yaml")
	if !report.Loads {
		t.Fatalf("%v", report.LoadError)
	}
	var found []SpecIssue
	for _, i := range report.Issues {
		if i.Check == "CS-SPEC-011" {
			found = append(found, i)
		}
	}
	if len(found) != 1 || found[0].Severity != SpecWarning || !strings.Contains(found[0].What, "is not checked") || found[0].Line == 0 {
		t.Errorf("%+v", found)
	}
}
