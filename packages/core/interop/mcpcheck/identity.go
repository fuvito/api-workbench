package mcpcheck

import (
	"net/http"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

// identity sends a made-up token to a server that has just refused a caller without one, and reads
// what it publishes about signing in.
func (r *run) identity(bare answer, modern bool) {
	started := time.Now()
	r.doing("trying a made-up token")
	ctx, cancel := r.context()
	defer cancel()
	fake := *r
	fake.headers = seccheck.Fake(r.headers)
	var a answer
	var err error
	if modern {
		a, err = fake.post(ctx, 6, "server/discover", modernParams(modernVersion), fake.modernHeaders("server/discover", modernVersion))
	} else {
		a, err = fake.post(ctx, 6, "initialize", initializeParams(), fake.headers)
		if err == nil && a.status == http.StatusOK {
			fake.end(&server{session: a.header.Get("Mcp-Session-Id")})
		}
	}
	if err != nil {
		r.add(seccheck.Unknown(err.Error()), started)
	} else {
		r.add(seccheck.Invented(a.status == http.StatusOK && a.message != nil && a.message.Error == nil), started)
	}
	if at := seccheck.MetadataURL(bare.header.Get("WWW-Authenticate")); at != "" {
		for _, step := range seccheck.SignIn(r.ctx, r.client, r.opts.Timeout, at, r.url) {
			step.Detail = r.hide(step.Detail)
			r.add(step, started)
		}
	}
}
