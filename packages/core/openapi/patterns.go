package openapi

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// UncheckedPattern is a "pattern" of a spec that Go's regular expressions cannot read (a lookbehind, a
// backreference). It is valid for the spec's authors, so the spec still loads; values there are not compared
// with it, and every report of a run or check says so.
type UncheckedPattern struct {
	// Where is the component or operation that holds it, as spec findings name places.
	Where     string
	Operation string
	Pattern   string
}

// as the OpenAPI library rewrites a pattern before compiling it
var codepointEscape = regexp.MustCompile(`\\u([0-9A-F]{4})`)

// dropUnreadablePatterns removes from the loaded document each pattern that cannot be compiled, and lists
// them. Left in place, one of them fails the whole document.
func dropUnreadablePatterns(doc *openapi3.T) (dropped []UncheckedPattern) {
	_ = doc.WalkSchemas(func(pointer string, ref *openapi3.SchemaRef) error {
		pattern := ref.Value.Pattern
		if pattern == "" {
			return nil
		}
		if _, err := regexp.Compile(codepointEscape.ReplaceAllString(pattern, `\x{$1}`)); err != nil {
			where, operation := placeOfPointer(pointer)
			dropped = append(dropped, UncheckedPattern{Where: where, Operation: operation, Pattern: pattern})
			ref.Value.Pattern = ""
		}
		return nil
	})
	return dropped
}

func placeOfPointer(pointer string) (where, operation string) {
	unescape := strings.NewReplacer("~1", "/", "~0", "~")
	parts := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	for i := range parts {
		parts[i] = unescape.Replace(parts[i])
	}
	switch {
	case len(parts) >= 3 && parts[0] == "components":
		return "components." + parts[1] + "." + parts[2], ""
	case len(parts) >= 3 && parts[0] == "paths":
		switch parts[2] {
		case "get", "put", "post", "delete", "options", "head", "patch", "trace":
			op := OperationKey(parts[2], parts[1])
			return op, op
		}
		return parts[1], ""
	}
	return "the document", ""
}

// UncheckedPatternsLine is what a report of a run or check says about n patterns that were skipped; empty
// when there are none.
func UncheckedPatternsLine(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return "Spec: 1 pattern cannot be read and is not checked (CS-SPEC-011); the Spec Report names it"
	}
	return fmt.Sprintf("Spec: %d patterns cannot be read and are not checked (CS-SPEC-011); the Spec Report names them", n)
}

// UncheckedPatterns lists the patterns of the spec that no value is compared with.
func (s *Spec) UncheckedPatterns() []UncheckedPattern { return s.uncheckedPatterns }
