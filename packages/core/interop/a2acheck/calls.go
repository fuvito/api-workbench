package a2acheck

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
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

// follow asks for a task until it stops working or the time for a step is up.
func (r *run) follow(c *agentCard, e endpoint) (now_ string, payload []byte) {
	method := "GetTask"
	if c.old {
		method = "tasks/get"
	}
	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	until := time.Now().Add(r.opts.Timeout)
	for time.Now().Before(until) {
		select {
		case <-r.ctx.Done():
			return now_, payload
		case <-time.After(pollEvery):
		}
		a, err := r.ask(c, e, headers, method, map[string]any{"id": r.task}, http.MethodGet, "/tasks/"+url.PathEscape(r.task))
		if err != nil {
			continue
		}
		body := []byte(a.result)
		if e.binding == bindingHTTP {
			body = a.body
		}
		var got task
		if json.Unmarshal(body, &got) != nil || got.Status.State == "" {
			continue
		}
		now_, payload = state(got.Status.State), body
		if now_ != "working" && now_ != "submitted" {
			break
		}
	}
	return now_, payload
}

func (r *run) one(card *agentCard, e endpoint, wanted agentfile.Call) {
	c := interop.NewCall(r.report, "a2a", "message", wanted.Expect, func(text string) string { return redact.Excerpt(r.hide(text), maxReply) })
	defer c.Done()
	text, _ := wanted.Input["text"].(string)
	// the message's own step is replaced by the judgement of it
	before, single := len(r.report.Steps), r.opts.Send
	r.opts.Send, r.task = &SendRequest{Text: text, ShowReply: true}, ""
	r.send(card, e)
	r.opts.Send = single
	made := slices.Clone(r.report.Steps[before:])
	r.report.Steps = r.report.Steps[:before]
	call := r.report.Call
	r.report.Call = nil

	if call == nil {
		c.Add(interop.Failed, "CS-CALL-001", made[0].Detail, "Nothing was sent.", made[0].Fix)
		return
	}
	status, reply, said := call.Status, call.Reply, made[0].Detail
	if (status == "working" || status == "submitted") && r.task != "" {
		r.doing("following the task")
		if now, payload := r.follow(card, e); now != "" {
			status, said = now, "the task is "+now
			reply = interop.CleanLong(r.hide(redact.Excerpt(string(payload), maxReply)))
		}
	}
	c.Result.Reply = reply
	answered := status == "message" || status == "completed"
	refused := status == "failed" || status == "rejected" || (made[0].CheckID == "CS-A2A-023" && status != "no result")
	if c.Refusal(refused, said) {
		return
	}
	switch {
	case answered:
		c.Lacks(reply, wanted.Contains)
		c.Answered()
		c.NotTried("a message is free text")
	case status == "working" || status == "submitted" || status == "input-required" || status == "auth-required":
		c.Add(interop.Warned, "CS-CALL-007", "the task is still "+status+" when the time is up", "Whether the agent does what was asked is not known.", "Give it longer with a higher timeout, or answer what it asks in a client that can.")
	default:
		c.Unsuccessful(said)
	}
}
