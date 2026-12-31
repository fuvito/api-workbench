package interop

import "strings"

// Offer is what an agent says it can do, for protocols that list tools rather than services.
type Offer struct {
	Tools     []Tool   `json:"tools"`
	Resources []string `json:"resources"`
	Prompts   []string `json:"prompts"`
	// Skills are what an A2A agent says it can do, each as name and description.
	Skills []string `json:"skills,omitempty"`
}

// Tool is one operation an agent offers.
type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Arguments are the top-level inputs; a required one ends with "*".
	Arguments []string `json:"arguments,omitempty"`
	// ReadOnly is the server's claim, never proof; nil when it says nothing.
	ReadOnly *bool `json:"claimsReadOnly,omitempty"`
}

// Line is the tool as one line of a report.
func (t Tool) Line() string {
	line := t.Name + "(" + strings.Join(t.Arguments, ", ") + ")"
	if t.ReadOnly != nil && *t.ReadOnly {
		line += " [says it only reads]"
	}
	if t.Description != "" {
		line += " — " + t.Description
	}
	return Clean(line)
}
