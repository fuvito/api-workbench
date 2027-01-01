package a2acheck

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

const (
	taskNotCancelable = -32002
	// watchCancelled is how long a cancelled task is watched for finishing after all.
	watchCancelled = 3 * time.Second
)

// cancelled sends a message, asks to have the answer before the task is done, and cancels it.
func (r *run) cancelled(card *agentCard, e endpoint, c *interop.CallRecorder, text string) {
	r.atOnce = true
	got := r.attempt(card, e, text)
	r.atOnce = false
	if got.status == "" {
		c.Add(interop.Failed, "CS-CALL-001", got.said, "Nothing was sent.", got.fix)
		return
	}
	c.Result.Reply = got.reply
	switch got.status {
	case "working", "submitted", "input-required", "auth-required":
		r.cancelRunning(card, e, c)
	case "message":
		c.Add(interop.Passed, "CS-LIFE-013", "answered with a message, so there was no task to cancel", "", "")
	case "completed", "failed", "rejected", "canceled":
		c.Add(interop.Passed, "CS-LIFE-013", "the task was "+got.status+" before it could be cancelled", "", "")
		r.cancelFinished(card, e, c)
	default:
		c.Unsuccessful(got.said)
	}
}

// cancel asks to cancel the task; state is the one the answer gives.
func (r *run) cancel(card *agentCard, e endpoint) (a reply, now string, err error) {
	method := "CancelTask"
	if card.old {
		method = "tasks/cancel"
	}
	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	r.doing("cancelling the task")
	a, err = r.ask(card, e, headers, method, map[string]any{"id": r.task}, http.MethodPost, "/tasks/"+url.PathEscape(r.task)+":cancel")
	if err != nil {
		return a, "", err
	}
	body := []byte(a.result)
	if e.binding == bindingHTTP {
		body = a.body
	}
	var got task
	_ = json.Unmarshal(body, &got)
	return a, state(got.Status.State), nil
}

func accepted(a reply) bool { return a.status < 300 && a.code == 0 }

func (r *run) cancelRunning(card *agentCard, e endpoint, c *interop.CallRecorder) {
	const why, fix = "A caller cannot stop work it no longer wants.", "Cancel the task, or answer TaskNotCancelableError (JSON-RPC -32002)."
	a, now, err := r.cancel(card, e)
	switch {
	case err != nil:
		c.Add(interop.Warned, "CS-LIFE-010", "cancelling the running task: "+err.Error(), why, fix)
		return
	case !accepted(a):
		if a.code == taskNotCancelable || strings.Contains(string(a.body), "TASK_NOT_CANCELABLE") {
			c.Add(interop.Passed, "", "the running task cannot be cancelled, and the agent says so", "", "")
			return
		}
		c.Add(interop.Warned, "CS-LIFE-010", "cancelling the running task was answered with "+a.what(), why, fix)
		return
	}
	// what the task is afterwards counts, not what the answer to the cancel claims
	until := time.Now().Add(min(r.opts.Timeout, watchCancelled))
	for time.Now().Before(until) && now != "completed" {
		select {
		case <-r.ctx.Done():
			return
		case <-time.After(pollEvery):
		}
		if later := r.taskState(card, e); later != "" {
			now = later
		}
	}
	switch now {
	case "canceled":
		c.Add(interop.Passed, "", "the running task was cancelled and stayed so", "", "")
	case "completed":
		c.Add(interop.Failed, "CS-LIFE-011", "the task was cancelled and later reports completed", "The caller believes nothing was done.", "Stop the work on cancel, and keep the task cancelled.")
	default:
		c.Add(interop.Warned, "CS-LIFE-010", "the cancel was accepted, and the task is still "+now, why, fix)
	}
}

func (r *run) cancelFinished(card *agentCard, e endpoint, c *interop.CallRecorder) {
	a, _, err := r.cancel(card, e)
	switch {
	case err != nil:
		c.Add(interop.NotChecked, "CS-LIFE-013", "cancelling the finished task: "+err.Error(), "", "")
	case accepted(a):
		c.Add(interop.Warned, "CS-LIFE-012", "a finished task is cancelled without an error", "The caller believes work was stopped that was already done.", "Answer TaskNotCancelableError (JSON-RPC -32002).")
	default:
		c.Add(interop.Passed, "", "cancelling the finished task is refused", "", "")
	}
}
