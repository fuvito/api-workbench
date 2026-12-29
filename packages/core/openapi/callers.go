package openapi

// What a spec finding means for someone who calls the API and cannot change its spec. A sentence
// claims no more than the finding shows.
var callerNotes = map[string]string{
	"CS-SPEC-001": "Generated client code names this method from the path, and the name may change if the provider adds an id. Keep calls to generated names in one place.",
	"CS-SPEC-002": "The spec does not say what this field holds. Look at a real response before you rely on it, and assert it in a scenario.",
	"CS-SPEC-003": "Do not copy this example into your code or test data. Follow the schema, and check against a real response.",
	"CS-SPEC-005": "Generated client code may mix up the two paths. Check which address each generated method calls.",
	"CS-SPEC-006": "Tools may refuse this spec, so you may not be able to generate code or check against it. Test what you use with scenarios; they need no spec.",
	"CS-SPEC-007": "No operation uses this. Do not build on it unless a real response shows it.",
	"CS-SPEC-008": "The spec promises nothing about this body. Assert the fields you use in a scenario, so a change shows.",
	"CS-SPEC-009": "Still handle a refused or expired credential. The spec does not say what that answer looks like.",
	"CS-SPEC-011": "Clear Signal does not compare values with this pattern. If your code depends on the format, check it yourself.",
	"CS-SPEC-012": "Do not rely on the rule this seems to state: nothing checks it.",
}

// CallerNote returns the sentence for a spec check, or "" when there is none.
func CallerNote(check string) string { return callerNotes[check] }
