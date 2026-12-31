package interop

import "strings"

// Versions are the protocol versions of a target. Versions of one protocol are often incompatible,
// so a report says which work and which do not.
type Versions struct {
	Spoken  []string `json:"spoken"`
	Refused []string `json:"refused,omitempty"`
	// Declared says that the list is what the target says of itself and was not tried.
	Declared bool `json:"declared,omitempty"`
	// Note says which clients cannot connect, when some cannot.
	Note string `json:"note,omitempty"`
}

// Line is the versions as one sentence.
func (v *Versions) Line() string {
	spoken := "none found"
	if len(v.Spoken) > 0 {
		spoken = strings.Join(v.Spoken, ", ")
	}
	if v.Declared {
		spoken += " (as the target declares)"
	}
	if len(v.Refused) > 0 {
		spoken += "; refused: " + strings.Join(v.Refused, ", ")
	}
	if v.Note != "" {
		spoken += ". " + v.Note
	}
	return spoken
}
