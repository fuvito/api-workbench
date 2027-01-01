package a2acheck

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
)

// lifecycle asks to cancel a task that does not exist and sends a message that cannot be read.
// Neither makes the agent do anything.
func (r *run) lifecycle(c *agentCard, e endpoint) {
	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	started := time.Now()
	r.doing("cancelling a task that does not exist")
	method := "CancelTask"
	if c.old {
		method = "tasks/cancel"
	}
	a, err := r.ask(c, e, headers, method, map[string]any{"id": noSuchTask}, http.MethodPost, "/tasks/"+noSuchTask+":cancel")
	switch {
	case err != nil:
		r.add(lifecheck.Unknown("cancelling a task that does not exist: "+err.Error()), started)
	case answersTheProbe(e, a):
		r.add(interop.Step{Name: lifecheck.StepName, Status: interop.Passed, Detail: "cancelling a task that does not exist is answered with “task not found”"}, started)
	default:
		r.add(interop.Step{Name: lifecheck.StepName, Status: interop.Warned, CheckID: "CS-LIFE-003", Detail: "cancelling a task that does not exist was answered with " + a.what(),
			Why: "A client cannot tell that there is nothing to cancel.", Fix: "Answer with TaskNotFoundError (JSON-RPC -32001, HTTP 404)."}, started)
	}

	started = time.Now()
	r.doing("sending a broken message")
	address := e.url
	// never the address messages are sent to
	if e.binding != bindingRPC {
		address = strings.TrimSuffix(e.url, "/") + "/tasks/" + noSuchTask + ":cancel"
	}
	h := headers.Clone()
	h.Set("Content-Type", "application/json")
	if !c.old {
		h.Set("A2A-Version", e.version)
	}
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	res, body, err := r.request(ctx, http.MethodPost, address, bytes.NewReader([]byte(lifecheck.Broken)), h, maxBody)
	status := 0
	if err == nil {
		status = res.StatusCode
	}
	r.add(lifecheck.Refusal(status, body, err), started)

	started = time.Now()
	after, err := r.probe(c, e, headers)
	saw := after.what()
	if err != nil {
		saw = err.Error()
	}
	r.add(lifecheck.After(err == nil && after.status < http.StatusInternalServerError, saw), started)
}
