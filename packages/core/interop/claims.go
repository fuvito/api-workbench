package interop

// Answers of a claim.
const (
	ClaimHolds   = "yes"
	ClaimFails   = "no"
	ClaimUnknown = "not-checked"
)

// Claim is one capability: whether the agent says it has it, and whether it answers like it.
type Claim struct {
	Capability string `json:"capability"`
	Claimed    bool   `json:"claimed"`
	// Answers is "yes", "no" or "not-checked". Not checked is never to be read as passed.
	Answers string `json:"answers"`
	Detail  string `json:"detail,omitempty"`
}
