package a2acheck_test

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

const token = "Bearer secret-token-value"

// agent is a small A2A agent, correct unless something is switched on.
type agent struct {
	old, rest, protected, open, silent, wrongErrors, bareCard, oldPath bool
	// faults of the lifecycle
	takesBroken, cancelsAnything, dies, broken bool
	// elsewhere is the interface URL the card names instead of this agent's own.
	elsewhere string
	// state is the state of the task a message gets; a message reply when empty.
	state string
	delay time.Duration
	// extended claims a card for signed-in callers; extendedOpen gives it to anyone
	extended, extendedOpen bool
	// seen are the Authorization headers of the calls, sent the messages.
	seen []string
	sent int
}

func (a *agent) card(base string) map[string]any {
	url := base + "/a2a"
	if a.elsewhere != "" {
		url = a.elsewhere
	}
	c := map[string]any{"name": "Orders agent", "description": "Finds orders.", "version": "1", "capabilities": map[string]any{"extendedAgentCard": a.extended},
		"defaultInputModes": []string{"text/plain"}, "defaultOutputModes": []string{"text/plain"},
		"skills": []any{map[string]any{"id": "find", "name": "Find order", "description": "Finds one order.", "tags": []string{}}}}
	binding := "JSONRPC"
	if a.rest {
		binding = "HTTP+JSON"
	}
	if a.old {
		c["url"], c["preferredTransport"], c["protocolVersion"] = url, binding, "0.3.0"
	} else {
		c["supportedInterfaces"] = []any{map[string]any{"url": url, "protocolBinding": binding, "protocolVersion": "1.0"}}
	}
	if a.protected || a.open {
		c["securityRequirements"] = []any{map[string]any{"bearer": []string{}}}
	}
	if a.bareCard {
		delete(c, "description")
		c["skills"] = []any{}
	}
	return c
}

func (a *agent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := "/.well-known/agent-card.json"
	if a.oldPath {
		path = "/.well-known/agent.json"
	}
	if r.URL.Path == path {
		_ = json.NewEncoder(w).Encode(a.card("http://" + r.Host))
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/a2a") {
		http.NotFound(w, r)
		return
	}
	a.seen = append(a.seen, r.Header.Get("Authorization"))
	if a.protected && r.Header.Get("Authorization") != token {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if a.silent {
		http.NotFound(w, r)
		return
	}
	body, _ := io.ReadAll(r.Body)
	var req struct {
		Method string `json:"method"`
	}
	if a.dies && a.broken {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if len(body) > 0 && json.Unmarshal(body, &req) != nil {
		a.broken = true
		if !a.takesBroken {
			w.WriteHeader(http.StatusBadRequest)
		}
		return
	}
	if a.cancelsAnything && (req.Method == "CancelTask" || strings.HasSuffix(r.URL.Path, ":cancel")) {
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{}})
		return
	}
	version := r.Header.Get("A2A-Version")
	if (a.old && version != "") || (!a.old && version != "1.0") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if a.extended && req.Method == "GetExtendedAgentCard" {
		if !a.extendedOpen && r.Header.Get("Authorization") != token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": a.card("http://" + r.Host)})
		return
	}
	sends := req.Method == "SendMessage" || req.Method == "message/send" || strings.HasSuffix(r.URL.Path, "/message:send")
	if sends {
		a.sent++
		time.Sleep(a.delay)
		// an agent may repeat what it was given
		text := "you sent " + r.Header.Get("Authorization")
		result := map[string]any{"message": map[string]any{"role": "ROLE_AGENT", "parts": []any{map[string]any{"text": text}}}}
		if a.old {
			result = map[string]any{"kind": "message", "role": "agent", "parts": []any{map[string]any{"kind": "text", "text": text}}}
		}
		if a.state != "" {
			result = map[string]any{"task": map[string]any{"id": "1", "status": map[string]any{"state": "TASK_STATE_" + strings.ToUpper(a.state)}}}
			if a.old {
				result = map[string]any{"kind": "task", "id": "1", "status": map[string]any{"state": a.state}}
			}
		}
		if a.rest {
			_ = json.NewEncoder(w).Encode(result)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
		return
	}
	if a.rest {
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, `{"code":404,"status":"NOT_FOUND","details":[{"reason":"TASK_NOT_FOUND","domain":"a2a-protocol.org"}]}`)
		return
	}
	code := -32001
	if a.wrongErrors {
		code = -32603
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "error": map[string]any{"code": code, "message": "no"}})
}

func serve(t *testing.T, a *agent) string {
	t.Helper()
	s := httptest.NewServer(a)
	t.Cleanup(s.Close)
	return s.URL
}

func check(t *testing.T, opts a2acheck.Options) *interop.Report {
	t.Helper()
	if opts.Timeout == 0 {
		opts.Timeout = 3 * time.Second
	}
	r, err := a2acheck.Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func step(t *testing.T, r *interop.Report, name string) interop.Step {
	t.Helper()
	for _, s := range r.Steps {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no step %s in %+v", name, r.Steps)
	return interop.Step{}
}

func written(t *testing.T, r *interop.Report) string {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestBothGenerationsAndBindingsAnswer(t *testing.T) {
	for name, a := range map[string]*agent{"1.0 JSON-RPC": {}, "1.0 HTTP+JSON": {rest: true}, "0.3 JSON-RPC": {old: true}} {
		t.Run(name, func(t *testing.T) {
			r := check(t, a2acheck.Options{Address: serve(t, a)})
			if r.Verdict != a2acheck.Answers {
				t.Fatalf("%s: %+v", r.Words, r.Steps)
			}
			for _, s := range r.Steps {
				if s.Status == interop.Failed || s.Status == interop.Warned {
					t.Errorf("%+v", s)
				}
			}
			if a.sent != 0 {
				t.Error("a message was sent without being asked for")
			}
			if len(r.Offer.Skills) != 1 || !strings.Contains(r.Offer.Skills[0], "Find order") {
				t.Errorf("%v", r.Offer.Skills)
			}
			if step(t, r, a2acheck.StepAccess).CheckID != "CS-A2A-019" {
				t.Errorf("%+v", step(t, r, a2acheck.StepAccess))
			}
		})
	}
}

func TestFaultsAreFound(t *testing.T) {
	cases := map[string]struct {
		a    *agent
		step string
		id   string
	}{
		"old card path":     {&agent{oldPath: true}, a2acheck.StepCard, "CS-A2A-009"},
		"required missing":  {&agent{bareCard: true}, a2acheck.StepContents, "CS-A2A-008"},
		"no skills":         {&agent{bareCard: true}, a2acheck.StepSkills, "CS-A2A-010"},
		"not A2A":           {&agent{silent: true}, a2acheck.StepA2A, "CS-A2A-014"},
		"wrong error":       {&agent{wrongErrors: true}, a2acheck.StepA2A, "CS-A2A-015"},
		"open against card": {&agent{open: true}, a2acheck.StepAccess, "CS-A2A-017"},
		"refused":           {&agent{protected: true}, a2acheck.StepA2A, "CS-A2A-016"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s := step(t, check(t, a2acheck.Options{Address: serve(t, c.a)}), c.step)
			if s.CheckID != c.id {
				t.Errorf("%+v", s)
			}
		})
	}
}

func TestFaultsOfTheInterface(t *testing.T) {
	answers := func(card, reply string, status int) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/.well-known/") {
				_, _ = fmt.Fprint(w, strings.ReplaceAll(card, "HERE", "http://"+r.Host))
				return
			}
			body, _ := io.ReadAll(r.Body)
			if status != http.StatusOK && !strings.Contains(string(body), "GetTask") {
				status = http.StatusOK
			}
			w.WriteHeader(status)
			if strings.Contains(string(body), "GetTask") {
				_, _ = fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"no"}}`)
				return
			}
			_, _ = fmt.Fprint(w, reply)
		}))
	}
	rpc := `{"name":"a","supportedInterfaces":[{"url":"HERE/a2a","protocolBinding":"JSONRPC","protocolVersion":"1.0"}]}`
	cases := map[string]struct {
		card, reply string
		status      int
		step        string
	}{
		"CS-A2A-013": {`{"name":"a","supportedInterfaces":[{"url":"HERE","protocolBinding":"GRPC"}]}`, "", 200, a2acheck.StepInterface},
		"CS-A2A-018": {rpc, "", 401, a2acheck.StepAccess},
		"CS-A2A-023": {rpc, `{"jsonrpc":"2.0","id":1,"error":{"code":-32005,"message":"no"}}`, 200, a2acheck.StepSend},
	}
	for id, c := range cases {
		s := answers(c.card, c.reply, c.status)
		r := check(t, a2acheck.Options{Address: s.URL, Send: &a2acheck.SendRequest{Text: "hello"}})
		s.Close()
		if got := step(t, r, c.step); got.CheckID != id {
			t.Errorf("%s: %+v", id, got)
		}
	}

	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"name":"a","supportedInterfaces":[{"url":"http://127.0.0.1:1/a2a","protocolBinding":"JSONRPC"}]}`)
	}))
	defer s.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	r := check(t, a2acheck.Options{Address: s.URL, TLS: executor.TLSFiles{CAFile: ca}})
	if got := step(t, r, a2acheck.StepInterface); got.CheckID != "CS-A2A-012" {
		t.Errorf("%+v", got)
	}
}

func TestReachFailures(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	untrusted := httptest.NewTLSServer(http.NotFoundHandler())
	defer untrusted.Close()
	for id, address := range map[string]string{"CS-A2A-001": "https://no-such-host.invalid", "CS-A2A-002": closed.URL, "CS-A2A-003": untrusted.URL} {
		r := check(t, a2acheck.Options{Address: address})
		found := false
		for _, s := range r.Steps {
			found = found || s.CheckID == id
		}
		if !found {
			t.Errorf("%s: %+v", id, r.Steps)
		}
	}
}

func TestNoCard(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"CS-A2A-004": http.NotFound,
		"CS-A2A-005": func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, "<html>") },
		"CS-A2A-016": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) },
	} {
		s := httptest.NewServer(h)
		r := check(t, a2acheck.Options{Address: s.URL})
		s.Close()
		if got := step(t, r, a2acheck.StepCard); got.CheckID != name || r.Verdict != a2acheck.DoesNotAnswer {
			t.Errorf("%s: %+v", name, got)
		}
		if got := step(t, r, a2acheck.StepA2A); got.Status != interop.NotChecked {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestACredentialIsUsedAndNeverWritten(t *testing.T) {
	a := &agent{protected: true}
	r := check(t, a2acheck.Options{Address: serve(t, a), Headers: map[string]string{"Authorization": token}, Send: &a2acheck.SendRequest{Text: "hello", ShowReply: true}})
	if r.Verdict != a2acheck.Answers || step(t, r, a2acheck.StepAccess).Status != interop.Passed {
		t.Fatalf("%+v", r.Steps)
	}
	if out := written(t, r); strings.Contains(out, "secret-token") || !strings.Contains(r.Call.Reply, "you sent Bearer ***") {
		t.Error(out)
	}
	// the probe, the same without the headers and with each made-up token, the message, and the three of the lifecycle
	if fmt.Sprint(a.seen) != fmt.Sprint([]string{token, "", "Bearer " + seccheck.FakeToken, "Bearer " + seccheck.FakeJWT, token, token, token, token}) {
		t.Errorf("%q", a.seen)
	}
}

func TestAnInterfaceElsewhereGetsNoCredentialAndNoMessage(t *testing.T) {
	other := &agent{}
	address := serve(t, &agent{elsewhere: serve(t, other) + "/a2a"})
	opts := a2acheck.Options{Address: address, Headers: map[string]string{"Authorization": token}, Send: &a2acheck.SendRequest{Text: "hello"}}
	r := check(t, opts)
	if step(t, r, a2acheck.StepInterface).CheckID != "CS-A2A-011" || step(t, r, a2acheck.StepSend).CheckID != "CS-A2A-022" || other.sent != 0 {
		t.Errorf("%d %+v", other.sent, r.Steps)
	}
	opts.AllowOtherHost = true
	check(t, opts)
	if other.sent != 1 {
		t.Errorf("sent %d", other.sent)
	}
	for _, header := range other.seen {
		if header != "" {
			t.Errorf("the credential went to the other host: %q", header)
		}
	}
}

func TestSendingAMessage(t *testing.T) {
	cases := map[string]struct {
		a      *agent
		status string
		step   interop.Status
		id     string
	}{
		"message":      {&agent{}, "message", interop.Passed, ""},
		"old message":  {&agent{old: true}, "message", interop.Passed, ""},
		"rest message": {&agent{rest: true}, "message", interop.Passed, ""},
		"completed":    {&agent{state: "completed"}, "completed", interop.Passed, ""},
		"old failed":   {&agent{old: true, state: "failed"}, "failed", interop.Failed, "CS-A2A-024"},
		"needs input":  {&agent{state: "input_required"}, "input-required", interop.Warned, "CS-A2A-026"},
		"too slow":     {&agent{delay: 500 * time.Millisecond}, "timeout", interop.Failed, "CS-A2A-025"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := check(t, a2acheck.Options{Address: serve(t, c.a), Timeout: 200 * time.Millisecond, Send: &a2acheck.SendRequest{Text: "hello"}})
			s := step(t, r, a2acheck.StepSend)
			if r.Call == nil || r.Call.Status != c.status || s.Status != c.step || s.CheckID != c.id || r.Call.Reply != "" {
				t.Errorf("%+v %+v", r.Call, s)
			}
		})
	}
}

func TestWrongInputIsRefused(t *testing.T) {
	for _, opts := range []a2acheck.Options{
		{Address: "agent.example.com"},
		{Address: "https://user:pw@agent.example.com"},
		{Address: "https://agent.example.com", Headers: map[string]string{"A2A-Version": "9"}},
		{Address: "https://agent.example.com", Send: &a2acheck.SendRequest{Text: " "}},
	} {
		if _, err := a2acheck.Run(context.Background(), opts); err == nil {
			t.Errorf("%+v was accepted", opts)
		}
	}
}

func TestVersionsAreReported(t *testing.T) {
	for name, c := range map[string]struct {
		a            *agent
		spoken, note string
	}{
		"1.0": {&agent{}, "[1.0]", "0.3"},
		"0.3": {&agent{old: true}, "[0.3.0]", "only 1.0"},
	} {
		v := check(t, a2acheck.Options{Address: serve(t, c.a)}).Versions
		if v == nil || fmt.Sprint(v.Spoken) != c.spoken || !v.Declared || !strings.Contains(v.Note, c.note) {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

func TestClaimsAreTried(t *testing.T) {
	for name, c := range map[string]struct {
		code    int
		answers string
		failed  bool
	}{
		"holds":       {-32001, "yes", false},
		"unsupported": {-32004, "no", true},
		"unclear":     {-32603, "not-checked", false},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/.well-known/") {
				_, _ = fmt.Fprintf(w, `{"name":"a","capabilities":{"streaming":true},"defaultInputModes":[],"skills":[{"id":"s","name":"Find"}],"supportedInterfaces":[{"url":"http://%s/a2a","protocolBinding":"JSONRPC"}]}`, r.Host)
				return
			}
			body, _ := io.ReadAll(r.Body)
			code := -32001
			if strings.Contains(string(body), "SubscribeToTask") {
				code = c.code
			}
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"error":{"code":%d,"message":"x"}}`, code)
		}))
		r := check(t, a2acheck.Options{Address: s.URL})
		s.Close()
		if len(r.Claims) != 3 || r.Claims[0].Answers != c.answers || !r.Claims[0].Claimed || r.Claims[1].Claimed || r.Claims[1].Answers != "not-checked" {
			t.Errorf("%s: %+v", name, r.Claims)
		}
		ids := ""
		for _, st := range r.Steps {
			ids += st.CheckID + " "
		}
		if strings.Contains(ids, "CS-DISC-001") != c.failed || !strings.Contains(ids, "CS-DISC-004") || !strings.Contains(ids, "CS-DISC-005") {
			t.Errorf("%s: %s", name, ids)
		}
	}
}

func TestMediaTypesFewHandle(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"name":"a","defaultInputModes":["text/plain"],"defaultOutputModes":["text/plain"],"skills":[{"id":"s","name":"Listen","inputModes":["audio/wav"]},{"id":"t","name":"Read"}]}`)
	}))
	t.Cleanup(s.Close)
	r := check(t, a2acheck.Options{Address: s.URL})
	for _, st := range r.Steps {
		if st.CheckID == "CS-SCHEMA-007" && strings.Contains(st.Detail, "(1): Listen") {
			return
		}
	}
	t.Errorf("%+v", r.Steps)
}

func TestAnUndefinedScheme(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"name":"a","securityRequirements":[{"schemes":{"oauth":{"list":[]}}}],"securitySchemes":{"bearer":{}}}`)
	}))
	t.Cleanup(s.Close)
	r := check(t, a2acheck.Options{Address: s.URL})
	for _, st := range r.Steps {
		if st.CheckID == "CS-SEC-004" && strings.HasSuffix(st.Detail, ": oauth") {
			return
		}
	}
	t.Errorf("%+v", r.Steps)
}

func TestLifecycle(t *testing.T) {
	for name, c := range map[string]struct {
		a    *agent
		want string
	}{
		"as it should":     {&agent{}, ""},
		"over HTTP":        {&agent{rest: true}, ""},
		"cancels anything": {&agent{cancelsAnything: true}, "CS-LIFE-003"},
		"takes broken":     {&agent{takesBroken: true}, "CS-LIFE-004"},
		"dies when broken": {&agent{dies: true}, "CS-LIFE-005"},
	} {
		var got []string
		for _, s := range check(t, a2acheck.Options{Address: serve(t, c.a)}).Steps {
			if s.Name == lifecheck.StepName && s.CheckID != "" {
				got = append(got, s.CheckID)
			}
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %v, want %q", name, got, c.want)
		}
		if c.a.sent != 0 {
			t.Errorf("%s: a message was sent", name)
		}
	}
}

func TestACardWithNothingToSpeakFails(t *testing.T) {
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"http://`+r.Host+`","protocolBinding":"GRPC"}]}`)
	}))
	t.Cleanup(agent.Close)
	r, err := a2acheck.Run(context.Background(), a2acheck.Options{Address: agent.URL, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if !r.CouldNotCheck || !r.Fails(checks.Failure) || !strings.HasPrefix(r.Words, "could not check") {
		t.Errorf("%v %q", r.CouldNotCheck, r.Words)
	}
}

func TestTheExtendedCardIsNotForEveryone(t *testing.T) {
	signedIn := map[string]string{"Authorization": token}
	for name, c := range map[string]struct {
		open    bool
		headers map[string]string
		warns   bool
	}{
		"open, asked with no header":    {true, nil, true},
		"open, asked with a header":     {true, signedIn, true},
		"guarded, asked with a header":  {false, signedIn, false},
		"guarded, asked with no header": {false, nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := check(t, a2acheck.Options{Address: serve(t, &agent{extended: true, extendedOpen: c.open}), Headers: c.headers})
			if got := strings.Contains(written(t, r), "CS-A2A-027"); got != c.warns {
				t.Errorf("warned %v: %+v %+v", got, r.Claims, r.Steps)
			}
		})
	}
}
