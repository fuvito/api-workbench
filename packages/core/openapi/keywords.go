package openapi

import (
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// UnknownKeyword is a keyword of a 3.1 schema that the app does not read. JSON Schema allows it, so the
// spec loads, but nothing is compared with it, and a misspelt keyword looks the same: lint names each one.
type UnknownKeyword struct {
	// Where is the component or operation that holds it, as spec findings name places.
	Where     string
	Operation string
	Keyword   string
}

// setAsideUnknownKeywords takes the unknown keywords out of the schemas of a 3.1 document while it is
// validated, and lists them; left in place, one of them fails the whole document. In 3.0 they break the
// OpenAPI rules, so nothing is taken out there.
func setAsideUnknownKeywords(doc *openapi3.T) (found []UnknownKeyword, restore func()) {
	var undo []func()
	restore = func() {
		for _, f := range undo {
			f()
		}
	}
	if !doc.IsOpenAPI31OrLater() {
		return nil, restore
	}
	_ = doc.WalkSchemas(func(pointer string, ref *openapi3.SchemaRef) error {
		schema := ref.Value
		var unknown []string
		for key := range schema.Extensions {
			if !strings.HasPrefix(key, "x-") {
				unknown = append(unknown, key)
			}
		}
		if len(unknown) == 0 {
			return nil
		}
		slices.Sort(unknown)
		all := schema.Extensions
		kept := map[string]any{}
		for key, value := range all {
			if strings.HasPrefix(key, "x-") {
				kept[key] = value
			}
		}
		schema.Extensions = kept
		undo = append(undo, func() { schema.Extensions = all })
		where, operation := placeOfPointer(pointer)
		for _, key := range unknown {
			found = append(found, UnknownKeyword{Where: where, Operation: operation, Keyword: key})
		}
		return nil
	})
	slices.SortStableFunc(found, func(a, b UnknownKeyword) int { return strings.Compare(a.Where, b.Where) })
	return found, restore
}
