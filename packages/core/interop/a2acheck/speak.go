package a2acheck

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

const (
	bindingRPC  = "JSONRPC"
	bindingHTTP = "HTTP+JSON"
	// noSuchTask is an ID no agent has, so asking for it reads nothing.
	noSuchTask = "clearsignal-no-such-task"
	// taskNotFound is the JSON-RPC code of both generations.
	taskNotFound = -32001
	maxReply     = 4000
	// internalError is JSON-RPC's word for a fault of the server
	internalError = -32603
	maxBody       = 8 << 20
)

// SendRequest is the one message the user chose to send.
type SendRequest struct {
	Text string
	// ShowReply puts the reply in the report, with credentials masked.
	ShowReply bool
}

// endpoint is the interface of the card that the check talks to.
type endpoint struct {
	url     string
	binding string
	version string
	tenant  string
	// same says that it has the scheme and host the user gave, so the headers may go there.
	same bool
}

func (r *run) choose(c *agentCard) (endpoint, bool) {
	started := time.Now()
	list := c.SupportedInterfaces
	if c.old {
		first := c.PreferredTransport
		if first == "" {
			first = bindingRPC
		}
		list = []iface{{URL: c.URL, ProtocolBinding: first}}
		for _, i := range c.AdditionalInterfaces {
			i.ProtocolBinding = i.Transport
			list = append(list, i)
		}
	}
	var offered []string
	for _, i := range list {
		binding := strings.ToUpper(i.ProtocolBinding)
		offered = append(offered, binding)
		// the HTTP+JSON of 0.3 was shaped differently and is not spoken
		if binding != bindingRPC && (binding != bindingHTTP || c.old) {
			continue
		}
		u, err := url.Parse(i.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
			r.add(interop.Step{Name: StepInterface, Status: interop.Failed, CheckID: "CS-A2A-014", Detail: "the card's " + binding + " URL is not an http(s) address: " + i.URL,
				Why: "A client has nowhere to send its requests.", Fix: "Give the full URL of the interface in the card."}, started)
			return endpoint{}, false
		}
		version := i.ProtocolVersion
		if version == "" && !c.old {
			version = "1.0"
		}
		e := endpoint{url: i.URL, binding: binding, version: version, tenant: i.Tenant, same: u.Scheme == r.url.Scheme && strings.EqualFold(u.Host, r.url.Host)}
		step := interop.Step{Name: StepInterface, Status: interop.Passed, Detail: binding + " at " + i.URL}
		switch {
		case u.Scheme == "http" && r.url.Scheme == "https":
			step.Status, step.CheckID = interop.Warned, "CS-A2A-012"
			step.Why = "The card came encrypted and sends callers to an address that is not."
			step.Fix = "Give an https URL in the card."
		case !e.same:
			step.Status, step.CheckID = interop.Warned, "CS-A2A-011"
			step.Detail += ": another scheme or host than the one you gave, so your headers are not sent there"
			step.Why = "Whoever can change the card can send callers, and their credentials, anywhere."
			step.Fix = "Check that the address is meant; give that address itself to check it with a credential."
		}
		r.add(step, started)
		return e, true
	}
	r.add(interop.Step{Name: StepInterface, Status: interop.NotChecked, CheckID: "CS-A2A-013",
		Detail: "the card offers " + strings.Join(offered, ", ") + "; this check speaks JSON-RPC, and HTTP+JSON of 1.0 (a gRPC interface can be checked with clrsig grpc)"}, started)
	r.report.CouldNotCheck = true
	return endpoint{}, false
}

// reply is what one question gave back.
type reply struct {
	status int
	header http.Header
	body   []byte
	// code and message are the JSON-RPC error, result its result.
	code    int
	message string
	result  json.RawMessage
	rpc     bool
}

func (a reply) what() string {
	switch {
	case a.rpc && a.code != 0:
		return fmt.Sprintf("HTTP %d with JSON-RPC error %d: %s", a.status, a.code, a.message)
	case a.rpc:
		return fmt.Sprintf("HTTP %d with a JSON-RPC result", a.status)
	}
	return fmt.Sprintf("HTTP %d with Content-Type %q", a.status, a.header.Get("Content-Type"))
}

// ask sends a JSON-RPC request, or the HTTP+JSON request of path.
func (r *run) ask(c *agentCard, e endpoint, headers http.Header, method string, params map[string]any, verb, path string) (reply, error) {
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	h := headers.Clone()
	if !c.old {
		h.Set("A2A-Version", e.version)
	}
	address := e.url
	var body []byte
	var err error
	if e.binding == bindingRPC {
		verb = http.MethodPost
		if e.tenant != "" {
			params["tenant"] = e.tenant
		}
		body, err = json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
		h.Set("Content-Type", "application/json")
	} else {
		address = strings.TrimSuffix(e.url, "/") + path
		if verb == http.MethodPost {
			body, err = json.Marshal(params)
			h.Set("Content-Type", "application/a2a+json")
		}
		h.Set("Accept", "application/a2a+json, application/json")
	}
	if err != nil {
		return reply{}, err
	}
	res, data, err := r.request(ctx, verb, address, bytes.NewReader(body), h, maxBody)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = context.DeadlineExceeded
		}
		return reply{}, err
	}
	a := reply{status: res.StatusCode, header: res.Header, body: data}
	if e.binding == bindingRPC {
		var m struct {
			JSONRPC string          `json:"jsonrpc"`
			Result  json.RawMessage `json:"result"`
			Error   *struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(data, &m) == nil && m.JSONRPC == "2.0" && (m.Result != nil || m.Error != nil) {
			a.rpc, a.result = true, m.Result
			if m.Error != nil {
				a.code, a.message = m.Error.Code, m.Error.Message
			}
		}
	}
	return a, nil
}

func refused(a reply) bool {
	return a.status == http.StatusUnauthorized || a.status == http.StatusForbidden
}

// probe asks for a task that does not exist.
func (r *run) probe(c *agentCard, e endpoint, headers http.Header) (reply, error) {
	method := "GetTask"
	if c.old {
		method = "tasks/get"
	}
	return r.ask(c, e, headers, method, map[string]any{"id": noSuchTask}, http.MethodGet, "/tasks/"+noSuchTask)
}

// speak says whether the interface answers as A2A, and how it treats a caller without credential.
func (r *run) speak(c *agentCard, e endpoint) bool {
	started := time.Now()
	r.doing("asking for a task that does not exist")
	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	a, err := r.probe(c, e, headers)
	fail := func(detail, fix string) bool {
		r.add(interop.Step{Name: StepA2A, Status: interop.Failed, CheckID: "CS-A2A-014", Detail: detail,
			Why: "The card names this interface, and a client cannot talk to it.", Fix: fix}, started)
		return false
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fail(fmt.Sprintf("no answer within %s", r.opts.Timeout), "Check that the agent answers, or give it longer with --timeout.")
	case err != nil:
		return fail(err.Error(), "Check the URL in the card and that the agent is running.")
	case refused(a):
		detail := fmt.Sprintf("HTTP %d with the headers given", a.status)
		if len(headers) == 0 {
			detail = fmt.Sprintf("HTTP %d: nothing could be asked without a credential", a.status)
		}
		r.add(interop.Step{Name: StepA2A, Status: interop.Failed, CheckID: "CS-A2A-016", Detail: detail,
			Why: "The agent refused the request, so whether it speaks A2A could not be checked.", Fix: "Give a credential it accepts with --header-env, for example Authorization=TOKEN_VARIABLE."}, started)
		if len(headers) == 0 {
			r.signIn(c, a, time.Now())
			r.invented(c, e)
		}
		return false
	}

	found := answersTheProbe(e, a)
	// an answer in the protocol's form that says the wrong thing is still an answer
	inForm := a.rpc && a.code != -32601
	if e.binding == bindingHTTP {
		inForm = json.Valid(a.body) && bytes.Contains(a.body, []byte("a2a-protocol.org"))
	}
	switch {
	case found:
		version := e.version
		if c.old {
			version = "0.3 or earlier"
		}
		r.add(interop.Step{Name: StepA2A, Status: interop.Passed, Detail: "a task that does not exist is answered with “task not found” (" + e.binding + ", " + version + ")"}, started)
	case inForm:
		r.add(interop.Step{Name: StepA2A, Status: interop.Warned, CheckID: "CS-A2A-015", Detail: "a task that does not exist was answered with " + a.what(),
			Why: "A client cannot tell a missing task from another failure.", Fix: "Answer with TaskNotFoundError (JSON-RPC -32001, HTTP 404)."}, started)
	default:
		return fail("asking for a task was answered with "+a.what(), "Check the URL and the binding in the card.")
	}
	r.report.Verdict = Answers
	r.access(c, e, len(headers) > 0)
	return true
}

// answersTheProbe says that the task asked for was said to be missing, as the binding says it.
func answersTheProbe(e endpoint, a reply) bool {
	if e.binding == bindingHTTP {
		return a.status == http.StatusNotFound && bytes.Contains(a.body, []byte("TASK_NOT_FOUND"))
	}
	return a.rpc && a.code == taskNotFound
}

func (r *run) access(c *agentCard, e endpoint, sent bool) {
	started := time.Now()
	if sent {
		r.doing("asking without your headers")
		a, err := r.probe(c, e, http.Header{})
		if err != nil {
			r.add(interop.Step{Name: StepAccess, Status: interop.NotChecked, CheckID: "CS-A2A-021", Detail: "without the headers: " + err.Error()}, started)
			return
		}
		if refused(a) {
			r.signIn(c, a, started)
			// the headers go only to the host they were given for
			if e.same {
				r.invented(c, e)
			}
			return
		}
	}
	if c.needsSignIn() {
		r.add(interop.Step{Name: StepAccess, Status: interop.Warned, CheckID: "CS-A2A-017", Detail: "the card asks callers to sign in, and the agent answered without a credential",
			Why: "What the card promises to protect is open to anyone who can reach it.", Fix: "Refuse a request without a credential, or take the requirement out of the card."}, started)
		return
	}
	r.add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-A2A-019", Detail: "it answers without a credential: anyone who can reach it can use it"}, started)
}

// signIn says whether a refused caller can find out how to get in.
func (r *run) signIn(c *agentCard, a reply, started time.Time) {
	if c.needsSignIn() || a.header.Get("WWW-Authenticate") != "" {
		r.add(interop.Step{Name: StepAccess, Status: interop.Passed, Detail: fmt.Sprintf("without a credential it answers %d, and says how to sign in", a.status)}, started)
		return
	}
	r.add(interop.Step{Name: StepAccess, Status: interop.Warned, CheckID: "CS-A2A-018", Detail: fmt.Sprintf("without a credential it answers %d, and neither the card nor the answer says how to sign in", a.status),
		Why: "A caller that does not already know cannot find out.", Fix: "Declare the scheme in the card, and answer 401 with WWW-Authenticate."}, started)
}

type task struct {
	ID     string `json:"id"`
	Status struct {
		State string `json:"state"`
	} `json:"status"`
}

// state is a task's state in one spelling for both generations: TASK_STATE_INPUT_REQUIRED and
// input-required are input-required.
func state(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(s, "TASK_STATE_")), "_", "-")
}

func messageID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	// written as a UUID, which the masking of credentials leaves readable
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func (r *run) send(c *agentCard, e endpoint) {
	started := time.Now()
	failed := func(id, status, detail, why, fix string) {
		if r.report.Call != nil {
			r.report.Call.Status = status
		}
		r.add(interop.Step{Name: StepSend, Status: interop.Failed, CheckID: id, Detail: redact.Excerpt(r.hide(detail), maxReply), Why: why, Fix: fix}, started)
	}
	if !e.same && !r.opts.AllowOtherHost {
		failed("CS-A2A-022", "not sent", "the interface is on another host than the one you gave; nothing was sent",
			"A message goes only where you said.", "Check the address in the card, then send it with clrsig a2a check --allow-host.")
		return
	}
	id := r.messageID
	if id == "" {
		id = messageID()
	}
	message := map[string]any{"messageId": id, "role": "ROLE_USER", "parts": []any{map[string]any{"text": r.opts.Send.Text}}}
	method := "SendMessage"
	if c.old {
		method = "message/send"
		message = map[string]any{"kind": "message", "messageId": message["messageId"], "role": "user", "parts": []any{map[string]any{"kind": "text", "text": r.opts.Send.Text}}}
	}
	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	params := map[string]any{"message": message}
	if r.atOnce {
		// answer with the task before it is done; 1.0 and 0.3 name this differently
		params["configuration"] = map[string]any{"returnImmediately": true}
		if c.old {
			params["configuration"] = map[string]any{"blocking": false}
		}
	}
	r.report.Call = &interop.Call{Method: method}
	r.doing("waiting for the reply to the message")
	a, err := r.ask(c, e, headers, method, params, http.MethodPost, "/message:send")
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		failed("CS-A2A-025", "timeout", fmt.Sprintf("no reply within %s", r.opts.Timeout), "Whether the agent acted on the message is not known.", "Give it longer with --timeout.")
		return
	case err != nil:
		failed("CS-A2A-022", "not sent", err.Error(), "The message could not be delivered.", "Check that the agent is running.")
		return
	case a.rpc && a.code != 0, a.status >= 300:
		status := fmt.Sprintf("HTTP %d", a.status)
		if a.rpc && a.code == internalError {
			status = "internal error"
		}
		failed("CS-A2A-023", status, a.what()+" "+string(a.body), "The agent refused the message.", "Read the error; check the credential and what the agent accepts.")
		return
	}

	payload := a.result
	if e.binding == bindingHTTP {
		payload = a.body
	}
	var wrapped struct {
		Task    *task           `json:"task"`
		Message json.RawMessage `json:"message"`
		Kind    string          `json:"kind"`
	}
	if json.Unmarshal(payload, &wrapped) != nil {
		failed("CS-A2A-023", "no result", "the reply is neither a task nor a message: "+a.what(), "A client gets no result.", "Answer with a task or a message.")
		return
	}
	got := wrapped.Task
	if c.old && wrapped.Kind == "task" {
		got = &task{}
		_ = json.Unmarshal(payload, got)
	}
	isMessage := wrapped.Message != nil || (c.old && wrapped.Kind == "message")
	if got == nil && !isMessage {
		failed("CS-A2A-023", "no result", "the reply is neither a task nor a message: "+a.what(), "A client gets no result.", "Answer with a task or a message.")
		return
	}
	r.report.Call.Full = interop.Plain(payload)
	if r.opts.Send.ShowReply {
		r.report.Call.Reply = interop.CleanLong(r.hide(redact.Excerpt(string(payload), maxReply)))
	}
	if got == nil {
		r.report.Call.Status = "message"
		r.add(interop.Step{Name: StepSend, Status: interop.Passed, Detail: "the agent answered with a message"}, started)
		return
	}
	r.task = got.ID
	s := state(got.Status.State)
	r.report.Call.Status = interop.Clean(s)
	switch s {
	case "completed":
		r.add(interop.Step{Name: StepSend, Status: interop.Passed, Detail: "the task was completed"}, started)
	case "failed", "rejected", "canceled":
		failed("CS-A2A-024", s, "the task ended as "+s, "The agent did not do what was asked.", "Read the reply with --show-reply.")
	default:
		r.add(interop.Step{Name: StepSend, Status: interop.Warned, CheckID: "CS-A2A-026", Detail: "the task is " + s + " and was not followed further",
			Why: "The result is not known: the agent waits for something, or is still working.", Fix: "Follow the task with a client that can answer or poll."}, started)
	}
}
