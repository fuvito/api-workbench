package interop

// CallResult is what came of one named call.
type CallResult struct {
	Tool   string `json:"tool"`
	Expect string `json:"expect"`
	Status Status `json:"status"`
	// Steps are what was found, the same as in the report's list.
	Steps []Step `json:"steps"`
	// Reply is what came back, with credentials masked.
	Reply string `json:"reply,omitempty"`
}
