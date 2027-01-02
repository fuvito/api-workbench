package mcpcheck

import (
	"context"
	"net/http"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

// identity sends a made-up token to a server that has just refused a caller without one, and reads
// what it publishes about signing in. forms are the generations to ask in: true for the newest.
func (r *run) identity(bare answer, forms ...bool) {
	started := time.Now()
	r.doing("trying a made-up token")
	ctx, cancel := r.context()
	defer cancel()
	r.add(seccheck.Each(func(token string) interop.Step {
		fake := *r
		fake.headers = seccheck.Fake(r.headers, token)
		var step interop.Step
		for _, modern := range forms {
			got := fake.invented(ctx, modern)
			// an accepted token settles it; a refusal outweighs a form the server does not know
			if step.Status != interop.Passed || got.Status == interop.Failed {
				step = got
			}
			if step.Status == interop.Failed {
				break
			}
		}
		return step
	}), started)
	if at := seccheck.MetadataURL(bare.header.Get("WWW-Authenticate")); at != "" {
		for _, step := range seccheck.SignIn(r.ctx, r.client, r.opts.Timeout, at, r.url) {
			step.Detail = r.hide(step.Detail)
			r.add(step, started)
		}
	}
}

func (r *run) invented(ctx context.Context, modern bool) interop.Step {
	var a answer
	var err error
	if modern {
		a, err = r.post(ctx, 6, "server/discover", modernParams(modernVersion), r.modernHeaders("server/discover", modernVersion))
	} else {
		a, err = r.post(ctx, 6, "initialize", initializeParams(), r.headers)
		if err == nil && a.status == http.StatusOK {
			r.end(&server{session: a.header.Get("Mcp-Session-Id")})
		}
	}
	if err != nil {
		return seccheck.Unknown(err.Error())
	}
	return seccheck.Tried(a.status == http.StatusOK && a.message != nil && a.message.Error == nil, a.status, a.what())
}
