package interop

import (
	"slices"
	"strings"
	"time"
)

// ScopeLine says under what conditions a report was made, so that it is not read as more than
// that. headers are names only: a value is never written.
func ScopeLine(at time.Time, headers []string, clientCert bool, more ...string) string {
	parts := slices.DeleteFunc(more, func(s string) bool { return s == "" })
	sent := make([]string, 0, len(headers)+1)
	for _, name := range headers {
		sent = append(sent, strings.ToLower(Clean(name)))
	}
	slices.Sort(sent)
	if clientCert {
		sent = append(sent, "a client certificate")
	}
	if len(sent) == 0 {
		parts = append(parts, "no header or client certificate given")
	} else {
		parts = append(parts, "sent with "+strings.Join(sent, ", "))
	}
	return strings.Join(append(parts, at.UTC().Format("2006-01-02 15:04 UTC")), "; ")
}

// VersionScope names the versions that answered, for the scope line.
func (v *Versions) VersionScope() string {
	if v == nil || len(v.Spoken) == 0 {
		return ""
	}
	text := "version " + strings.Join(v.Spoken, ", ")
	if v.Declared {
		text += " as declared"
	}
	return text
}
