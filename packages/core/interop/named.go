package interop

import "encoding/json"

// Named turns a name=value argument into JSON of the kind the target declares, so that a request
// can be written without the quoting that differs from shell to shell. A value declared as text,
// or not declared at all, stays text.
func Named(value string, text bool) any {
	if !text && json.Valid([]byte(value)) {
		return json.RawMessage(value)
	}
	return value
}
