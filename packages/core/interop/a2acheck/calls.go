package a2acheck

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

const pollEvery = 500 * time.Millisecond

// calls sends the messages the user listed, and follows a task that is still at work.
func (r *run) calls(c *agentCard, e endpoint) {
	for _, wanted := range r.opts.Calls {
		if r.ctx.Err() != nil {
			return
		}
		r.one(c, e, wanted)
	}
}

// taskState asks for the task once; empty when it could not be told.
func (r *run) taskState(c *agentCard, e endpoint) string {
	now, _ := r.get(c, e)
	return now
}

func (r *run) get(c *agentCard, e endpoint) (string, []byte) {
	method := "GetTask"
	if c.old {
		method = "tasks/get"
	}
	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	a, err := r.ask(c, e, headers, method, map[string]any{"id": r.task}, http.MethodGet, "/tasks/"+url.PathEscape(r.task))
	if err != nil {
		return "", nil
	}
	body := []byte(a.result)
	if e.binding == bindingHTTP {
		body = a.body
	}
	var got task
	if json.Unmarshal(body, &got) != nil || got.Status.State == "" {
		return "", nil
	}
	return state(got.Status.State), body
}

// follow asks for a task until it stops working or the time for a step is up.
func (r *run) follow(c *agentCard, e endpoint) (now_ string, payload []byte) {
	until := time.Now().Add(r.opts.Timeout)
	for time.Now().Before(until) {
		select {
		case <-r.ctx.Done():
			return now_, payload
		case <-time.After(pollEvery):
		}
		if now, body := r.get(c, e); now != "" {
			now_, payload = now, body
			if now_ != "working" && now_ != "submitted" {
				break
			}
		}
	}
	return now_, payload
}

func (r *run) one(card *agentCard, e endpoint, wanted agentfile.Call) {
	c := interop.NewCall(r.report, "a2a", "message", wanted.Expect, func(text string) string { return redact.Excerpt(r.hide(text), maxReply) })
	defer c.Done()
	text, _ := wanted.Input["text"].(string)
	plain := r.headers
	defer func() { r.headers, r.messageID = plain, "" }()
	if wanted.IdempotencyKey {
		r.headers = plain.Clone()
		r.headers.Set(interop.IdempotencyHeader, interop.IdempotencyKey())
	}
	if wanted.Cancel {
		r.cancelled(card, e, c, text)
		return
	}
	// a retry is the same message, so both sends carry this
	r.messageID = messageID()

	got := r.attempt(card, e, text)
	if got.status == "" {
		c.Add(interop.Failed, "CS-CALL-001", got.said, "Nothing was sent.", got.fix)
		return
	}
	c.Result.Reply = got.reply
	if c.Refusal(got.refused(), got.said) {
		return
	}
	switch {
	case got.answered():
		c.Lacks(got.full, wanted.Contains)
		if wanted.Again {
			second := r.attempt(card, e, text)
			c.Repeated(got.full, interop.Second{Answered: second.answered(), Fault: second.fault(), Said: second.said, Reply: second.full}, wanted.Same)
		}
		c.Answered()
		c.NotTried("a message is free text")
	case got.status == "working" || got.status == "submitted" || got.status == "input-required" || got.status == "auth-required":
		c.Add(interop.Warned, "CS-CALL-007", "the task is still "+got.status+" when the time is up", "Whether the agent does what was asked is not known.", "Give it longer with a higher timeout, or answer what it asks in a client that can.")
	default:
		c.Unsuccessful(got.said)
	}
}

// attempted is what one send of a message came to; without a status nothing was sent.
// full is the whole reply, to be judged; reply is what is shown of it.
type attempted struct{ status, reply, full, said, checkID, fix string }

func (a attempted) answered() bool { return a.status == "message" || a.status == "completed" }

func (a attempted) refused() bool {
	return a.status == "failed" || a.status == "rejected" || (a.checkID == "CS-A2A-023" && !a.fault())
}

func (a attempted) fault() bool {
	return a.checkID == "CS-A2A-022" || a.checkID == "CS-A2A-025" || a.status == "no result" || a.status == "internal error" || strings.HasPrefix(a.status, "HTTP 5") || a.status == ""
}

// attempt sends the message once, follows a task still at work, and takes the message's own step
// and result out of the report.
func (r *run) attempt(card *agentCard, e endpoint, text string) attempted {
	before, single := len(r.report.Steps), r.opts.Send
	r.opts.Send, r.task = &SendRequest{Text: text, ShowReply: true}, ""
	r.send(card, e)
	r.opts.Send = single
	made := slices.Clone(r.report.Steps[before:])
	r.report.Steps = r.report.Steps[:before]
	call := r.report.Call
	r.report.Call = nil

	out := attempted{said: made[0].Detail, checkID: made[0].CheckID, fix: made[0].Fix}
	if call == nil {
		return out
	}
	out.status, out.reply, out.full = call.Status, call.Reply, call.Full
	if !r.atOnce && (out.status == "working" || out.status == "submitted") && r.task != "" {
		r.doing("following the task")
		if now, payload := r.follow(card, e); now != "" {
			out.status, out.said = now, "the task is "+now
			out.reply = interop.CleanLong(r.hide(redact.Excerpt(string(payload), maxReply)))
			out.full = interop.Plain(payload)
		}
	}
	return out
}
