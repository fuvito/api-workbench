// Package restcheck tests how an agent's endpoint answers over HTTP: whether another agent can reach
// it, what it does without a credential, how its errors look and whether it publishes an OpenAPI
// spec. It sends GET and OPTIONS only. Comparing a server with its spec is Spec Conformance, not this.
package restcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// Verdicts of a report. There is no handshake that makes a server "REST": AnswersREST says that JSON
// or an OpenAPI spec was seen, AnswersHTTP that neither was.
const (
	AnswersREST   = "answers-rest"
	AnswersHTTP   = "answers-http"
	DoesNotAnswer = "failed"
)

// The names of the steps after reach's.
const (
	StepHTTP       = "HTTP"
	StepAccess     = "Access"
	StepErrors     = "Errors"
	StepDisclosure = "Disclosure"
	StepSpec       = "OpenAPI"
)

const (
	probePath = "clearsignal-probe-does-not-exist"
	maxBody   = 512 << 10
	maxSpec   = 8 << 20
	// specAccept marks the request for the spec, which may be large
	specAccept = "application/openapi+json"
)

// Options says what to check.
type Options = httpcheck.Options

var reserved = []string{"host", "content-length", "connection", "transfer-encoding"}

type run struct {
	*httpcheck.Run
	client *http.Client
	json   bool
	spec   string
	// document is the spec as read, for judging the replies of calls.
	document []byte
	// base is the path the spec's operations are under.
	base    string
	refused bool
}

type answer struct {
	status int
	header http.Header
	body   []byte
}

// Run checks the address. An error means nothing could be tried.
func Run(ctx context.Context, opts Options) (*interop.Report, error) {
	return RunCalls(ctx, opts, nil)
}

// RunCalls checks the address and then makes the calls given; nothing else is called.
func RunCalls(ctx context.Context, opts Options, calls []agentfile.Call) (*interop.Report, error) {
	started := time.Now()
	if err := agentfile.ValidateCalls(calls); err != nil {
		return nil, err
	}
	base, err := httpcheck.New(ctx, opts, "rest", reserved, []string{"http", "https"})
	if err != nil {
		return nil, err
	}
	r := &run{Run: base}
	r.Report.Verdict = DoesNotAnswer
	r.Report.NotCovered = []string{"calling the operations of a spec", "whether the server matches its spec (Spec Conformance does that)", "methods that change anything"}
	transport := reach.NewTransport(&http.Transport{TLSClientConfig: r.TLS, ForceAttemptHTTP2: true}, r.URL)
	defer transport.CloseIdleConnections()
	// a redirect is reported, not followed: a credential goes only where the user said
	r.client = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	if r.Reach("CS-REST", "use an http:// address") {
		r.endpoint()
		r.calls(calls)
	}
	r.SkipTheRest("CS-REST-016", StepHTTP, StepAccess, StepErrors, StepDisclosure, StepSpec)
	for _, s := range seccheck.Token(r.Headers, time.Now()) {
		r.Add(s, time.Now())
	}
	if t, ok := r.client.Transport.(*reach.Transport); ok {
		if step, limited := t.Limits.Step(); limited {
			r.Add(step, time.Now())
		}
	}
	r.Report.Words = r.words()
	r.Report.Scope = interop.ScopeLine(started, slices.Collect(maps.Keys(opts.Headers)), opts.TLS.ClientCertFile != "")
	return r.Report, ctx.Err()
}

func (r *run) request(method string, u *url.URL, headers http.Header) (answer, error) {
	ctx, cancel := context.WithTimeout(r.Ctx, r.Opts.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return answer{}, err
	}
	req.Header = headers.Clone()
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json, */*;q=0.5")
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "clrsig")
	}
	res, err := r.client.Do(req)
	if err != nil {
		return answer{}, err
	}
	defer func() { _ = res.Body.Close() }()
	limit := int64(maxBody)
	if strings.HasPrefix(headers.Get("Accept"), specAccept) {
		limit = maxSpec
	}
	// a stream never ends; what has come by then is enough
	body, _ := io.ReadAll(io.LimitReader(res.Body, limit))
	return answer{status: res.StatusCode, header: res.Header, body: body}, nil
}

func isJSON(a answer) bool {
	kind := strings.ToLower(a.header.Get("Content-Type"))
	return strings.Contains(kind, "json") && json.Valid(bytes.TrimSpace(a.body))
}

func (r *run) endpoint() {
	started := time.Now()
	r.Doing("asking the address")
	a, err := r.request(http.MethodGet, r.URL, r.Headers)
	if err != nil {
		r.Add(interop.Step{Name: StepHTTP, Status: interop.Failed, CheckID: "CS-REST-004", Detail: err.Error(),
			Why: "The port is open, and no HTTP answer came.", Fix: "Check the port and that an HTTP server is there."}, started)
		return
	}
	r.Report.Verdict = AnswersHTTP
	r.json = isJSON(a)
	detail := fmt.Sprintf("GET answered %d", a.status)
	if kind := a.header.Get("Content-Type"); kind != "" {
		detail += " with " + kind
	}
	if o, err := r.request(http.MethodOptions, r.URL, r.Headers); err == nil && o.header.Get("Allow") != "" {
		detail += "; OPTIONS allows " + o.header.Get("Allow")
	}
	step := interop.Step{Name: StepHTTP, Status: interop.Passed, Detail: detail}
	switch {
	case a.status >= 500:
		step.Status, step.CheckID = interop.Warned, "CS-REST-018"
		step.Why, step.Fix = "A caller cannot tell whether to try again.", "Make the address answer without a server error."
	case a.status >= 300 && a.status < 400:
		step.CheckID = "CS-REST-017"
		step.Detail += fmt.Sprintf(": a redirect to %s, which was not followed", a.header.Get("Location"))
	}
	r.Add(step, started)

	r.access(a)
	probe := r.errors()
	r.disclosure(a, probe)
	r.openapi(a)
}

func denied(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden
}

func (r *run) access(a answer) {
	started := time.Now()
	given := len(r.Headers) > 0
	bare := a
	if given {
		if denied(a.status) {
			r.refused = true
			r.Add(interop.Step{Name: StepAccess, Status: interop.Failed, CheckID: "CS-REST-011", Detail: fmt.Sprintf("refused with %d although headers were given", a.status),
				Why: "Another agent with this credential cannot use it.", Fix: "Check the token and what it is allowed to do."}, started)
			return
		}
		r.Doing("asking without the headers")
		var err error
		if bare, err = r.request(http.MethodGet, r.URL, http.Header{}); err != nil {
			r.Add(interop.Step{Name: StepAccess, Status: interop.NotChecked, CheckID: "CS-REST-016", Detail: "the request without the headers got no answer"}, started)
			return
		}
	}
	switch {
	case bare.status == http.StatusUnauthorized && bare.header.Get("WWW-Authenticate") == "":
		r.Add(interop.Step{Name: StepAccess, Status: interop.Warned, CheckID: "CS-REST-010", Detail: "401 without a WWW-Authenticate header",
			Why: "Another agent cannot learn how to sign in.", Fix: `Send WWW-Authenticate, such as "Bearer".`}, started)
	case denied(bare.status):
		detail := fmt.Sprintf("without a credential it is refused with %d", bare.status)
		if v := bare.header.Get("WWW-Authenticate"); v != "" {
			detail += " (" + v + ")"
		}
		r.Add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-REST-008", Detail: detail}, started)
	default:
		r.Add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-REST-009", Detail: fmt.Sprintf("the address answers %d without a credential: anyone who can reach it gets that answer", bare.status)}, started)
	}
	if !given && denied(a.status) {
		r.refused = true
	}
	r.identity(bare)
}

// errors asks for a path that does not exist, under the address.
func (r *run) errors() answer {
	started := time.Now()
	u := *r.URL
	u.Path, u.RawPath, u.RawQuery = path.Join("/", u.Path, probePath), "", ""
	r.Doing("asking for a path that does not exist")
	a, err := r.request(http.MethodGet, &u, r.Headers)
	if err != nil {
		r.Add(interop.Step{Name: StepErrors, Status: interop.NotChecked, CheckID: "CS-REST-016", Detail: err.Error()}, started)
		return answer{header: http.Header{}}
	}
	if isJSON(a) {
		r.json = true
	}
	switch kind := strings.ToLower(a.header.Get("Content-Type")); {
	case a.status >= 200 && a.status < 300:
		r.Add(interop.Step{Name: StepErrors, Status: interop.Warned, CheckID: "CS-REST-012", Detail: fmt.Sprintf("a path that does not exist is answered with %d", a.status),
			Why: "Another agent takes a wrong address for a result.", Fix: "Answer 404 for what does not exist."}, started)
	case denied(a.status):
		r.Add(interop.Step{Name: StepErrors, Status: interop.NotChecked, CheckID: "CS-REST-016", Detail: fmt.Sprintf("a path that does not exist is refused with %d, so its error cannot be seen", a.status)}, started)
	case len(bytes.TrimSpace(a.body)) == 0 || strings.Contains(kind, "html"):
		r.Add(interop.Step{Name: StepErrors, Status: interop.Warned, CheckID: "CS-REST-013", Detail: fmt.Sprintf("a path that does not exist is answered with %d and no body a program can read", a.status),
			Why: "Another agent learns only the number.", Fix: "Answer errors with a JSON body, such as application/problem+json."}, started)
	default:
		r.Add(interop.Step{Name: StepErrors, Status: interop.Passed, Detail: fmt.Sprintf("a path that does not exist is answered with %d and %s", a.status, kind)}, started)
	}
	return a
}

var (
	traces = []string{"Traceback (most recent call last)", "\tat ", `\n    at `, "\n    at ", "goroutine 1 [", "Exception in thread", "NullPointerException", "node_modules/"}
	// a product and a version, such as nginx/1.25.3
	versioned = regexp.MustCompile(`[A-Za-z][\w.-]*/\d+\.\d+`)
)

func (r *run) disclosure(answers ...answer) {
	started := time.Now()
	var found []string
	add := func(what string) {
		if !slices.Contains(found, what) {
			found = append(found, what)
		}
	}
	for _, a := range answers {
		if a.status >= 400 && slices.ContainsFunc(traces, func(t string) bool { return bytes.Contains(a.body, []byte(t)) }) {
			add("a stack trace in an error")
		}
		for _, name := range []string{"Server", "X-Powered-By", "X-AspNet-Version"} {
			if v := a.header.Get(name); v != "" && (name != "Server" || versioned.MatchString(v)) {
				add(name + ": " + v)
			}
		}
	}
	if len(found) > 0 {
		r.Add(interop.Step{Name: StepDisclosure, Status: interop.Warned, CheckID: "CS-REST-014", Detail: "it says how it is built: " + strings.Join(found, ", "),
			Why: "It tells an attacker what to try.", Fix: "Leave out stack traces and version headers."}, started)
		return
	}
	r.Add(interop.Step{Name: StepDisclosure, Status: interop.Passed, Detail: "no stack trace or version header seen"}, started)
}

var specStart = regexp.MustCompile(`(?m)^\s*\{?\s*"?(openapi|swagger)"?\s*:`)

func (r *run) openapi(a answer) {
	started := time.Now()
	r.Doing("looking for an OpenAPI spec")
	address := ""
	if a.status == http.StatusOK && specStart.Match(a.body[:min(len(a.body), 4096)]) {
		r.spec, address = r.Report.Target, r.URL.String()
	} else {
		var client *http.Client
		// the search has its own client, which guards private addresses; only own certificates need ours
		if r.Opts.TLS.CAFile != "" || r.Opts.TLS.ClientCertFile != "" {
			client = r.client
		}
		found, err := openapi.FindSpecCandidates(r.Ctx, client, r.URL.String())
		if err == nil {
			for _, c := range found.Candidates {
				if c.Checked && !c.Example {
					r.spec = fmt.Sprintf("%s (%d operations)", c.Address, c.Operations)
					address = c.Address
					break
				}
			}
		}
	}
	if r.spec == "" {
		// an API under a path often keeps its spec there, where a documentation page would not
		for _, name := range []string{"openapi.json", "openapi.yaml"} {
			u := *r.URL
			u.Path, u.RawPath, u.RawQuery = path.Join("/", u.Path, name), "", ""
			got, err := r.request(http.MethodGet, &u, http.Header{"Accept": []string{specAccept + ", */*"}})
			if err == nil && got.status == http.StatusOK && specStart.Match(got.body[:min(len(got.body), 4096)]) {
				r.spec, address = u.String(), u.String()
				break
			}
		}
	}
	if r.spec != "" {
		r.Add(interop.Step{Name: StepSpec, Status: interop.Passed, Detail: "found at " + r.spec}, started)
		r.schemas(address)
		return
	}
	r.Add(interop.Step{Name: StepSpec, Status: interop.Passed, CheckID: "CS-REST-015", Detail: "no OpenAPI spec found at the usual places: another agent has to be told what to call"}, started)
}

func (r *run) words() string {
	if r.Report.Verdict == DoesNotAnswer {
		return "did not answer over HTTP"
	}
	var seen []string
	if r.json {
		seen = append(seen, "JSON")
	}
	if r.spec != "" {
		seen = append(seen, "an OpenAPI spec")
	}
	if len(seen) > 0 {
		r.Report.Verdict = AnswersREST
	}
	switch {
	case r.refused:
		return "answers over HTTP, and refused access"
	case len(seen) == 0:
		return "answers over HTTP; no JSON and no OpenAPI spec seen"
	}
	return "answers over HTTP, with " + strings.Join(seen, " and ")
}

// Refused says whether the report's target turned the caller away.
func Refused(r *interop.Report) bool { return strings.Contains(r.Words, "refused access") }

// HasSpec says whether an OpenAPI spec was found.
func HasSpec(r *interop.Report) bool {
	return slices.ContainsFunc(r.Steps, func(s interop.Step) bool { return s.Name == StepSpec && s.Status == interop.Passed && s.CheckID == "" })
}
