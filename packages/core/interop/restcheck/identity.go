package restcheck

import (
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
	if a, err := r.request(http.MethodGet, r.URL, seccheck.Fake(r.Headers)); err != nil {
		r.Add(seccheck.Unknown(err.Error()), started)
	} else {
		r.Add(seccheck.Invented(a.status >= 200 && a.status < 300), started)
	}
	if at := seccheck.MetadataURL(bare.header.Get("WWW-Authenticate")); at != "" {
		for _, s := range seccheck.SignIn(r.Ctx, r.client, r.Opts.Timeout, at, r.URL) {
			r.Add(s, started)
		}
	}
}
