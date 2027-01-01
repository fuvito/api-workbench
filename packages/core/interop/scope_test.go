package interop

import (
	"testing"
	"time"
)

func TestScopeLineNamesWhatWasSentAndNeverAValue(t *testing.T) {
	at := time.Date(2027, 1, 1, 19, 22, 33, 0, time.UTC)
	for want, got := range map[string]string{
		"no header or client certificate given; 2027-01-01 19:22 UTC": ScopeLine(at, nil, false, ""),
		"version 1.0 as declared; sent with authorization, x-tenant, a client certificate; 2027-01-01 19:22 UTC": ScopeLine(at, []string{"X-Tenant", "Authorization"}, true,
			(&Versions{Spoken: []string{"1.0"}, Declared: true}).VersionScope()),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
