package mcpcheck

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
)

// lifecycle sends a message that cannot be read, and tries sessions that are over. Nothing is
// called; it closes the session it was given.
func (r *run) lifecycle(s *server) {
	r.doing("sending a broken message")
	r.broken(s)
	r.doing("trying sessions that are over")
	r.sessions(s)
}

// again asks the read-only question used to see whether a request is served.
func (r *run) again(s *server, session string) (answer, error) {
	ctx, cancel := r.context()
	defer cancel()
	if s.modern {
		return r.post(ctx, 8, "server/discover", modernParams(modernVersion), r.modernHeaders("server/discover", modernVersion))
	}
	method := "ping"
	if _, ok := s.capabilities["tools"]; ok {
		method = "tools/list"
	}
	h := r.legacyHeaders(s)
	if session != "" {
		h.Set("Mcp-Session-Id", session)
	}
	return r.post(ctx, 8, method, nil, h)
}

func served(a answer) bool { return a.message != nil && a.message.Result != nil }

func (r *run) broken(s *server) {
	started := time.Now()
	before, err := r.again(s, "")
	if err != nil || !served(before) {
		r.add(lifecheck.Unknown("a broken message was not sent: a normal request is not answered with a result"), started)
		return
	}
	ctx, cancel := r.context()
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url.String(), bytes.NewReader([]byte(lifecheck.Broken)))
	if err != nil {
		r.add(lifecheck.Unknown(err.Error()), started)
		return
	}
	if s.modern {
		req.Header = r.modernHeaders("server/discover", modernVersion)
	} else {
		req.Header = r.legacyHeaders(s)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "clrsig")
	var status int
	var body []byte
	res, err := r.client.Do(req)
	if err == nil {
		status = res.StatusCode
		body, _ = io.ReadAll(io.LimitReader(res.Body, 64<<10))
		_ = res.Body.Close()
	}
	r.add(lifecheck.Refusal(status, body, err), started)

	started = time.Now()
	after, err := r.again(s, "")
	saw := after.what()
	if err != nil {
		saw = err.Error()
	}
	r.add(lifecheck.After(err == nil && served(after), saw), started)
}

func (r *run) sessions(s *server) {
	started := time.Now()
	switch {
	case s.modern:
		r.add(lifecheck.Absent("version "+modernVersion+" has no sessions"), started)
		return
	case s.session == "":
		r.add(lifecheck.Absent("the server gives no session ID"), started)
		return
	}
	if a, err := r.again(s, ""); err != nil || !served(a) {
		r.add(lifecheck.Unknown("sessions were not tried: a normal request is not answered with a result"), started)
		return
	}
	a, err := r.again(s, lifecheck.MadeUpSession)
	switch {
	case err != nil:
		r.add(lifecheck.Unknown("a made-up session ID: "+err.Error()), started)
	case served(a):
		r.add(interop.Step{Name: lifecheck.StepName, Status: interop.Failed, CheckID: "CS-LIFE-001", Detail: "a request with a made-up session ID is served",
			Why: "The session means nothing: anyone can name one, and a client never learns that its own has ended.", Fix: "Answer 404 to a session ID the server did not give."}, started)
	default:
		r.add(interop.Step{Name: lifecheck.StepName, Status: interop.Passed, Detail: fmt.Sprintf("a made-up session ID is refused with %d", a.status)}, started)
	}

	started = time.Now()
	status, err := r.end(s)
	switch {
	case err != nil:
		r.add(lifecheck.Unknown("closing the session: "+err.Error()), started)
		return
	case status == http.StatusMethodNotAllowed:
		r.add(lifecheck.Absent("the server does not let a client close its session"), started)
		return
	case status >= 300:
		r.add(lifecheck.Unknown(fmt.Sprintf("closing the session was answered with %d", status)), started)
		return
	}
	a, err = r.again(s, "")
	s.session = ""
	switch {
	case err != nil:
		r.add(lifecheck.Unknown("after closing the session: "+err.Error()), started)
	case served(a):
		r.add(interop.Step{Name: lifecheck.StepName, Status: interop.Failed, CheckID: "CS-LIFE-002", Detail: "a session the client closed is still served",
			Why: "What the session allows goes on after the client has ended it.", Fix: "Forget the session on DELETE and answer 404 to its ID afterwards."}, started)
	default:
		r.add(interop.Step{Name: lifecheck.StepName, Status: interop.Passed, Detail: fmt.Sprintf("a closed session is refused with %d", a.status)}, started)
	}
}
