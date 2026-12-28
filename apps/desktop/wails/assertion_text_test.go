package main

import (
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

func TestAssertionTextNamesWhatFailed(t *testing.T) {
	for _, c := range []struct {
		name string
		in   domain.AssertionResult
		want string
	}{
		{"a field", domain.AssertionResult{Assertion: domain.Assertion{Type: domain.AssertionJSONPath, Path: "$.total_pages"}, Message: `expected value > "5"; got "1"`}, `$.total_pages: expected value > "5"; got "1"`},
		{"a header", domain.AssertionResult{Assertion: domain.Assertion{Type: domain.AssertionHeader, Path: "X-Count"}, Message: `expected "2"; got ""`}, `header X-Count: expected "2"; got ""`},
		{"the status", domain.AssertionResult{Assertion: domain.Assertion{Type: domain.AssertionStatus}, Message: `expected "200"; got "500"`}, `status: expected "200"; got "500"`},
		{"a message that names it already", domain.AssertionResult{Assertion: domain.Assertion{Type: domain.AssertionJSONPath, Path: "$.id"}, Message: `jsonpath "$.id": not found`}, `jsonpath "$.id": not found`},
		{"a time limit explains itself", domain.AssertionResult{Assertion: domain.Assertion{Type: domain.AssertionDuration}, Message: "the response took 9 ms; expected lt 5 ms"}, "the response took 9 ms; expected lt 5 ms"},
		{"a pass", domain.AssertionResult{Assertion: domain.Assertion{Type: domain.AssertionStatus, Expected: 200}, Passed: true}, "status eq 200"},
	} {
		if got := assertionText(c.in); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
