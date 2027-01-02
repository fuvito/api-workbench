package restcheck

import (
	"fmt"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"net/http"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

// identity looks at who gets in. bare is the answer to the request without the headers.
func (r *run) identity(bare answer) {
	if !denied(bare.status) {
		return
	}
	started := time.Now()
	r.Doing("trying a made-up token")
	r.Add(seccheck.Each(func(token string) interop.Step {
		a, err := r.request(http.MethodGet, r.URL, seccheck.Fake(r.Headers, token))
		if err != nil {
			return seccheck.Unknown(err.Error())
		}
		return seccheck.Tried(a.status >= 200 && a.status < 300, a.status, fmt.Sprintf("HTTP %d", a.status))
	}), started)
	if at := seccheck.MetadataURL(bare.header.Get("WWW-Authenticate")); at != "" {
		for _, s := range seccheck.SignIn(r.Ctx, r.client, r.Opts.Timeout, at, r.URL) {
			r.Add(s, started)
		}
	}
}
