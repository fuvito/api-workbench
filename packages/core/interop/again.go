package interop

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// IdempotencyHeader says that two requests are one piece of work.
const IdempotencyHeader = "Idempotency-Key"

// IdempotencyKey is a new value for IdempotencyHeader.
func IdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "clrsig-" + hex.EncodeToString(b)
}

// Second is what came of sending a call a second time.
type Second struct {
	// Answered says it succeeded again; Fault that the agent failed, rather than refused.
	Answered, Fault bool
	Said, Reply     string
}

// Repeated judges the second send of a call that succeeded. first is the first reply as JSON;
// same names the field that must not change. The values are not written: a reply may hold anything.
func (c *CallRecorder) Repeated(first string, second Second, same string) {
	switch {
	case second.Fault:
		c.Add(Failed, "CS-LIFE-007", "sent again, and the answer was "+second.Said, "A client that retries after a lost reply gets a failure, and cannot tell whether the work was done.", "Answer a repeated request with the first result, or refuse it as already done.")
	case !second.Answered:
		c.Add(Passed, "", "sent again, and refused: "+second.Said, "", "")
	case same == "":
		c.Add(Passed, "CS-LIFE-009", "sent again, and answered again; no field was named, so the two replies were not compared", "", "")
	default:
		before, ok := findField(first, same)
		if !ok {
			c.Add(NotChecked, "CS-LIFE-009", `sent again, and the first reply has no field "`+same+`" to compare`, "", "")
			return
		}
		if after, ok := findField(second.Reply, same); !ok || after != before {
			c.Add(Failed, "CS-LIFE-008", `sent again, and "`+same+`" is not the same in the second reply`, "The work looks to have been done twice.", "Recognize a repeated request, by an Idempotency-Key or by what it asks for, and answer with the first result.")
			return
		}
		c.Add(Passed, "", `sent again, and "`+same+`" is the same`, "", "")
	}
}

// findField looks for a field anywhere in JSON, also in JSON that a text holds.
func findField(text, name string) (string, bool) {
	var value any
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return "", false
	}
	return search(value, name)
}

func search(value any, name string) (string, bool) {
	switch v := value.(type) {
	case map[string]any:
		if found, ok := v[name]; ok {
			data, _ := json.Marshal(found)
			return string(data), true
		}
		for _, key := range slices.Sorted(maps.Keys(v)) {
			if found, ok := search(v[key], name); ok {
				return found, true
			}
		}
	case []any:
		for _, item := range v {
			if found, ok := search(item, name); ok {
				return found, true
			}
		}
	case string:
		if t := strings.TrimSpace(v); strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
			return findField(t, name)
		}
	}
	return "", false
}
