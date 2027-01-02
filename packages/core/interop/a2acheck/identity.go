package a2acheck

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

// invented asks with a token that cannot be valid, after a request without one was refused.
func (r *run) invented(c *agentCard, e endpoint) {
	started := time.Now()
	r.doing("trying a made-up token")
	r.add(seccheck.Each(func(token string) interop.Step {
		a, err := r.probe(c, e, seccheck.Fake(r.headers, token))
		if err != nil {
			return seccheck.Unknown(err.Error())
		}
		return seccheck.Tried(!refused(a) && answersTheProbe(e, a), a.status, a.what())
	}), started)
}

// schemes names the sign-in requirements the card does not define.
func (r *run) schemes(c *agentCard) {
	var defined map[string]json.RawMessage
	_ = json.Unmarshal(c.fields["securitySchemes"], &defined)
	var missing []string
	for _, raw := range append(slices.Clone(c.SecurityRequirements), c.Security...) {
		var need map[string]json.RawMessage
		if json.Unmarshal(raw, &need) != nil {
			continue
		}
		// 1.0 puts the names under "schemes"
		var under map[string]json.RawMessage
		if json.Unmarshal(need["schemes"], &under) == nil && under != nil {
			need = under
		}
		for _, name := range slices.Sorted(maps.Keys(need)) {
			if _, ok := defined[name]; !ok && !slices.Contains(missing, name) {
				missing = append(missing, name)
			}
		}
	}
	if len(missing) > 0 {
		r.add(interop.Step{Name: seccheck.StepIdentity, Status: interop.Warned, CheckID: "CS-SEC-004",
			Detail: "the card asks for a scheme it does not define: " + strings.Join(missing, ", "),
			Why:    "A caller cannot tell what to send.", Fix: "Define it under securitySchemes."}, time.Now())
	}
}

func (r *run) token() {
	for _, s := range seccheck.Token(map[string][]string(http.Header.Clone(r.headers)), time.Now()) {
		r.add(s, time.Now())
	}
}
