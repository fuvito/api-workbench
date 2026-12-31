package mcpcheck

import (
	"encoding/json"
	"slices"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// handshakes are the published versions that begin with initialize over Streamable HTTP.
var handshakes = []string{legacyVersion, "2025-06-18", "2025-03-26"}

// versions tries each published version, so that the report says which a client can use and not
// only the one this check happened to agree on.
func (r *run) versions(found *server) {
	r.doing("asking which versions it speaks")
	var spoken, refused []string
	if found.modern {
		for _, v := range found.versions {
			if !slices.Contains(handshakes, v) {
				spoken = append(spoken, interop.Clean(r.hide(v)))
			}
		}
	} else {
		refused = append(refused, modernVersion)
	}
	for i, version := range handshakes {
		if !found.modern && version == found.versions[0] {
			spoken = append(spoken, version)
			continue
		}
		// an older server was already asked for the newest of these and chose another
		if !found.modern && i == 0 {
			refused = append(refused, version)
			continue
		}
		switch ok, answered := r.tryVersion(version); {
		case ok:
			spoken = append(spoken, version)
		case answered:
			refused = append(refused, version)
		}
	}
	// a version that is none of the published ones is still what the server speaks
	if !found.modern && !slices.Contains(handshakes, found.versions[0]) {
		spoken = append(spoken, interop.Clean(r.hide(found.versions[0])))
	}

	v := &interop.Versions{Spoken: spoken, Refused: refused}
	handshake := slices.ContainsFunc(spoken, func(s string) bool { return s != modernVersion && slices.Contains(knownLegacy, s) })
	switch newest := slices.Contains(spoken, modernVersion); {
	case newest && !handshake:
		v.Note = "Clients that begin with initialize (" + legacyVersion + " and older) cannot connect."
	case !newest && handshake:
		v.Note = "Clients that speak only " + modernVersion + " cannot connect."
	}
	r.report.Versions = v
}

// tryVersion begins a handshake of one version. answered is false when nothing came back, so
// nothing is known.
func (r *run) tryVersion(version string) (ok, answered bool) {
	ctx, cancel := r.context()
	defer cancel()
	params := initializeParams()
	params["protocolVersion"] = version
	a, err := r.post(ctx, 6, "initialize", params, r.headers)
	if err != nil {
		return false, false
	}
	var res struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if a.message == nil || a.message.Result == nil || json.Unmarshal(a.message.Result, &res) != nil {
		return false, true
	}
	if session := a.header.Get("Mcp-Session-Id"); session != "" {
		r.secrets = append(r.secrets, session)
		r.end(&server{versions: []string{res.ProtocolVersion}, session: session})
	}
	return res.ProtocolVersion == version, true
}
