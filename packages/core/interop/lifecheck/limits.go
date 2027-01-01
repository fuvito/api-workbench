package lifecheck

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// Limits notes the rate limit answers that arrive during a check. A limit is never provoked,
// because that would be load on somebody's agent.
type Limits struct {
	mu           sync.Mutex
	seen, silent bool
	wait         string
}

// Note looks at one answer.
func (l *Limits) Note(res *http.Response) {
	if res == nil || res.StatusCode != http.StatusTooManyRequests {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen = true
	if wait := res.Header.Get("Retry-After"); wait != "" {
		l.wait = wait
	} else {
		l.silent = true
	}
}

// Step is what to report; ok is false when no limit answer arrived.
func (l *Limits) Step() (step interop.Step, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.seen {
		return interop.Step{}, false
	}
	if l.silent {
		return interop.Step{Name: StepName, Status: interop.Warned, CheckID: "CS-LIFE-014", Detail: "a request was refused with 429 (too many requests) and no Retry-After; other results here may come from that limit",
			Why: "A caller cannot tell how long to wait, and many retry at once.", Fix: "Send Retry-After with every 429."}, true
	}
	return interop.Step{Name: StepName, Status: interop.Passed, Detail: fmt.Sprintf("a request was refused with 429 (too many requests), with Retry-After: %s; other results here may come from that limit", interop.Clean(l.wait))}, true
}
