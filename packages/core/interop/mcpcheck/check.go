// Package mcpcheck tests whether a URL can be reached and speaks the Model Context Protocol over
// Streamable HTTP, in either generation: from 2026-07-28 without a handshake, or with initialize.
//
// It speaks the protocol itself, so that what the server sent is seen as it was sent. It calls no
// tool.
package mcpcheck

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

// Verdicts of a report.
const (
	Answers       = "answers-mcp"
	DoesNotAnswer = "failed"
)

// The names of the steps after reach's, in the order they run.
const (
	StepMCP = "MCP"
	// StepErrors is how the server refuses what it does not have.
	StepErrors = "Errors"
	StepAccess = "Access"
	StepOrigin = "Origin"
)

// The versions this check speaks.
const (
	modernVersion = "2026-07-28"
	legacyVersion = "2025-11-25"
)

var knownLegacy = []string{legacyVersion, "2025-06-18", "2025-03-26", "2024-11-05"}

const (
	defaultTimeout = 10 * time.Second
	// badOrigin is a web page no server should trust.
	badOrigin = "https://clearsignal-origin-probe.invalid"
	// noSuchMethod runs nothing: no server has it.
	noSuchMethod = "clearsignal/doesNotExist"
)

// Options says what to check.
type Options struct {
	// URL is the MCP endpoint, http or https.
	URL string
	// Headers are sent with every request, such as Authorization. Their values are never written.
	Headers map[string]string
	// TLS holds extra CA certificates and a client certificate, as files.
	TLS executor.TLSFiles
	// Timeout is for each step; 10 seconds when zero.
	Timeout time.Duration
	// Expect is a saved tool list, from ParseList; nil compares nothing.
	Expect []ToolDef
	// Calls are made after the checks; nothing else is called.
	Calls []agentfile.Call
	// Listed receives the tools when the whole list was read, for saving.
	Listed func([]ToolDef)
	// Call is the tool to call; nil calls nothing.
	Call *CallRequest
	// Doing is told what the check is about to wait for, so that a caller can show it.
	Doing func(string)
}

func (r *run) doing(what string) {
	if r.opts.Doing != nil {
		r.opts.Doing(what)
	}
}

type httpHeader = http.Header

// reserved are the headers the protocol sets itself.
var reserved = []string{"host", "content-type", "content-length", "accept", "origin", "connection",
	"mcp-protocol-version", "mcp-method", "mcp-name", "mcp-session-id"}

// CheckHeaders refuses headers the check sets itself.
func CheckHeaders(headers map[string]string) error {
	for name := range headers {
		if name == "" || strings.ContainsAny(name, " :\r\n") {
			return fmt.Errorf("%q is not a header name", interop.Clean(name))
		}
		if slices.Contains(reserved, strings.ToLower(name)) {
			return fmt.Errorf("header %s is set by the check itself", name)
		}
		if strings.ContainsAny(headers[name], "\r\n") {
			return fmt.Errorf("header %s: the value has a line break", name)
		}
	}
	return nil
}

type run struct {
	ctx     context.Context
	opts    Options
	url     *url.URL
	headers http.Header
	client  *http.Client
	secrets []string
	report  *interop.Report
	// compared says that the tools were held against a saved list.
	compared bool
}

func parseURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, fmt.Errorf("give the full address of the MCP endpoint, such as https://example.com/mcp")
	}
	if u.User != nil {
		return nil, fmt.Errorf("leave the credential out of the address: give it as a header")
	}
	return u, nil
}

// Run checks the URL. An error means nothing could be tried (a bad address, header or certificate
// file); everything learned about the target is in the report.
func Run(ctx context.Context, opts Options) (*interop.Report, error) {
	started := time.Now()
	u, err := parseURL(opts.URL)
	if err != nil {
		return nil, err
	}
	if err := CheckHeaders(opts.Headers); err != nil {
		return nil, err
	}
	if opts.Call != nil {
		if opts.Call.Tool == "" {
			return nil, fmt.Errorf("name the tool to call")
		}
		if _, err := Arguments(opts.Call.Arguments); err != nil {
			return nil, err
		}
	}
	if err := agentfile.ValidateCalls(opts.Calls); err != nil {
		return nil, err
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	var cfg *tls.Config
	if u.Scheme == "https" {
		cfg = &tls.Config{MinVersion: tls.VersionTLS12, ServerName: u.Hostname()}
		if err := opts.TLS.Apply(cfg); err != nil {
			return nil, err
		}
	}
	r := &run{ctx: ctx, opts: opts, url: u, headers: http.Header{}, report: &interop.Report{
		SchemaVersion: interop.SchemaVersion,
		Protocol:      "mcp",
		Encrypted:     u.Scheme == "https",
		Verdict:       DoesNotAnswer,
		NotCovered:    []string{"calling a tool, reading a resource or getting a prompt", "whether a tool does what its description says", "signing in with OAuth"},
	}}
	for name, value := range opts.Headers {
		r.headers.Set(name, value)
		// short values such as "true" are not secrets, and masking them would garble the report
		if token := value[strings.LastIndex(value, " ")+1:]; len(token) >= 6 {
			r.secrets = append(r.secrets, value, token)
		}
	}
	// a query often carries a key
	shown := *u
	if q := u.Query(); len(q) > 0 {
		for name, values := range q {
			r.secrets = append(r.secrets, values...)
			q.Set(name, "***")
		}
		shown.RawQuery = q.Encode()
		r.secrets = append(r.secrets, u.RawQuery)
	}
	r.report.Target = shown.String()

	transport := reach.NewTransport(&http.Transport{TLSClientConfig: cfg, ForceAttemptHTTP2: true}, r.url)
	defer transport.CloseIdleConnections()
	// a redirect is reported, not followed: a credential goes only where the user said
	r.client = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	target := reach.Target{
		Ctx: ctx, Address: net.JoinHostPort(u.Hostname(), port), Host: u.Hostname(), Timeout: opts.Timeout,
		Prefix:          "CS-MCP",
		PlaintextDetail: "not encrypted (http): anyone on the way can read and change the traffic",
		PlaintextFix:    "use an http:// address",
		Add:             r.add,
	}
	r.doing("connecting")
	reached := target.Resolve() && target.Connect()
	if reached {
		var tlsCfg *tls.Config
		if cfg != nil {
			tlsCfg = cfg.Clone()
		}
		_, reached = target.Handshake(tlsCfg)
	}
	if reached {
		r.speak()
	}
	if len(r.report.Calls) > 0 {
		r.report.NotCovered[0] = "tools you did not name, reading a resource and getting a prompt"
	}
	if r.report.Call != nil {
		r.report.NotCovered[0] = "the other tools, whether the reply is right, reading a resource and getting a prompt"
	}
	for _, s := range seccheck.Token(r.headers, time.Now()) {
		r.add(s, time.Now())
	}
	r.skipTheRest()
	if step, ok := transport.Limits.Step(); ok {
		r.add(step, time.Now())
	}
	r.report.Words = r.words()
	r.report.Scope = interop.ScopeLine(started, slices.Collect(maps.Keys(opts.Headers)), opts.TLS.ClientCertFile != "", r.report.Versions.VersionScope())
	return r.report, ctx.Err()
}

// hide masks the credentials in text from the server, which may repeat them.
func (r *run) hide(text string) string {
	for _, secret := range r.secrets {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "***")
		}
	}
	return text
}

func (r *run) add(s interop.Step, started time.Time) {
	s.Detail = interop.Clean(r.hide(s.Detail))
	r.append(s, started)
}

// addLong is add for a detail that lists names and is already limited.
func (r *run) addLong(s interop.Step, started time.Time) {
	s.Detail = interop.CleanLong(r.hide(s.Detail))
	r.append(s, started)
}

func (r *run) append(s interop.Step, started time.Time) {
	s.DurationMS = time.Since(started).Milliseconds()
	r.report.Steps = append(r.report.Steps, s)
}

// server is what was learned about how to talk to it.
type server struct {
	modern   bool
	versions []string
	name     string
	session  string
	// capabilities says which lists the server has.
	capabilities map[string]json.RawMessage
}

// modernParams carries what every request of the version without a handshake must say.
func modernParams(version string) map[string]any {
	return map[string]any{"_meta": map[string]any{
		"io.modelcontextprotocol/protocolVersion":    version,
		"io.modelcontextprotocol/clientCapabilities": map[string]any{},
		"io.modelcontextprotocol/clientInfo":         map[string]any{"name": "clrsig", "version": "1"},
	}}
}

func (r *run) modernHeaders(method, version string) http.Header {
	h := r.headers.Clone()
	h.Set("MCP-Protocol-Version", version)
	h.Set("Mcp-Method", method)
	return h
}

func initializeParams() map[string]any {
	return map[string]any{"protocolVersion": legacyVersion, "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "clrsig", "version": "1"}}
}

func (r *run) context() (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.ctx, r.opts.Timeout)
}

// recognized are the errors only a server of the new versions gives.
func recognized(e *rpcError) bool { return e != nil && e.Code <= -32020 && e.Code >= -32022 }

func (r *run) speak() {
	started := time.Now()
	ctx, cancel := r.context()
	defer cancel()
	r.doing("asking how it speaks MCP")
	a, err := r.post(ctx, 1, "server/discover", modernParams(modernVersion), r.modernHeaders("server/discover", modernVersion))
	if err != nil {
		r.noAnswer(err, started)
		return
	}
	if r.refused(a, started) {
		return
	}

	var found *server
	switch m := a.message; {
	case m != nil && m.Result != nil:
		var res struct {
			SupportedVersions []string                   `json:"supportedVersions"`
			Capabilities      map[string]json.RawMessage `json:"capabilities"`
			Meta              struct {
				Info struct {
					Name    string `json:"name"`
					Version string `json:"version"`
				} `json:"io.modelcontextprotocol/serverInfo"`
			} `json:"_meta"`
		}
		if json.Unmarshal(m.Result, &res) == nil && len(res.SupportedVersions) > 0 {
			found = &server{modern: true, versions: res.SupportedVersions, capabilities: res.Capabilities, name: strings.TrimSpace(res.Meta.Info.Name + " " + res.Meta.Info.Version)}
		}
	case m != nil && recognized(m.Error):
		// it speaks the new form, so initialize is not tried unless it names an older version
		if !slices.ContainsFunc(m.Error.supported(), func(v string) bool { return slices.Contains(knownLegacy, v) }) {
			r.add(interop.Step{
				Name: StepMCP, Status: interop.Failed, CheckID: "CS-MCP-008",
				Detail: "refused server/discover of " + modernVersion + ": " + a.what(),
				Why:    "A client of the newest version cannot begin.",
				Fix:    "Accept a request of " + modernVersion + ", or name the versions that are supported.",
			}, started)
			return
		}
	}
	if found == nil {
		var failed string
		if found, failed, a = r.initialize(ctx); found == nil {
			if r.refused(a, started) {
				return
			}
			r.notMCP(ctx, failed, a, started)
			return
		}
	}

	r.report.Verdict = Answers
	detail, status := "", interop.Passed
	if found.modern {
		detail = "without a handshake; versions " + strings.Join(found.versions, ", ")
	} else {
		detail = "with the initialize handshake, version " + found.versions[0] + "; not " + modernVersion
		if !slices.Contains(knownLegacy, found.versions[0]) {
			status = interop.Warned
		}
	}
	if found.name != "" {
		detail += "; it calls itself " + found.name
	}
	step := interop.Step{Name: StepMCP, Status: status, Detail: detail}
	if status == interop.Warned {
		step.CheckID = "CS-MCP-009"
		step.Why = "A client that does not know the version disconnects."
		step.Fix = "Answer initialize with a published version."
	}
	r.add(step, started)

	r.doing("asking for a method it does not have")
	r.errors(found)
	r.doing("asking without your headers")
	r.access(found)
	r.doing("asking as a foreign web page")
	r.origin(found)
	r.versions(found)
	r.offer(found)
	r.lifecycle(found)
	r.end(found)
}

// initialize is the handshake of the older versions. failed says why it did not work.
func (r *run) initialize(ctx context.Context) (s *server, failed string, a answer) {
	a, err := r.post(ctx, 2, "initialize", initializeParams(), r.headers)
	if err != nil {
		return nil, err.Error(), a
	}
	var res struct {
		ProtocolVersion string                     `json:"protocolVersion"`
		Capabilities    map[string]json.RawMessage `json:"capabilities"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if a.message == nil || a.message.Result == nil || json.Unmarshal(a.message.Result, &res) != nil || res.ProtocolVersion == "" {
		return nil, a.what(), a
	}
	s = &server{versions: []string{res.ProtocolVersion}, session: a.header.Get("Mcp-Session-Id"), capabilities: res.Capabilities,
		name: strings.TrimSpace(res.ServerInfo.Name + " " + res.ServerInfo.Version)}
	if s.session != "" {
		r.secrets = append(r.secrets, s.session)
	}
	_, _ = r.post(ctx, nil, "notifications/initialized", nil, r.legacyHeaders(s))
	return s, "", a
}

func (r *run) legacyHeaders(s *server) http.Header {
	h := r.headers.Clone()
	h.Set("MCP-Protocol-Version", s.versions[0])
	if s.session != "" {
		h.Set("Mcp-Session-Id", s.session)
	}
	return h
}

// end closes the session an initialize opened; a server may refuse, which is allowed.
func (r *run) end(s *server) (int, error) {
	if s.session == "" {
		return 0, nil
	}
	ctx, cancel := r.context()
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, r.url.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header = r.legacyHeaders(s)
	res, err := r.client.Do(req)
	if err != nil {
		return 0, err
	}
	_ = res.Body.Close()
	return res.StatusCode, nil
}

// errors asks for a method no server has.
func (r *run) errors(s *server) {
	started := time.Now()
	ctx, cancel := r.context()
	defer cancel()
	var a answer
	var err error
	if s.modern {
		a, err = r.post(ctx, 3, noSuchMethod, modernParams(modernVersion), r.modernHeaders(noSuchMethod, modernVersion))
	} else {
		a, err = r.post(ctx, 3, noSuchMethod, nil, r.legacyHeaders(s))
	}
	step := interop.Step{Name: StepErrors, Status: interop.Passed, Detail: "a method that does not exist is refused with -32601"}
	refused := err == nil && a.message != nil && a.message.Error != nil && a.message.Error.Code == -32601
	if !refused || (s.modern && a.status != http.StatusNotFound) {
		saw := a.what()
		if err != nil {
			saw = err.Error()
		}
		want := "JSON-RPC error -32601"
		if s.modern {
			want += " with HTTP 404"
		}
		step = interop.Step{
			Name: StepErrors, Status: interop.Warned, CheckID: "CS-MCP-010",
			Detail: "a method that does not exist was answered with " + saw,
			Why:    "A client cannot tell a missing method from another failure.",
			Fix:    "Answer it with " + want + ".",
		}
	}
	r.add(step, started)
}

// access asks without the credential: a protected server should say so, and say where to sign in.
func (r *run) access(s *server) {
	started := time.Now()
	if len(r.headers) == 0 {
		r.add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-MCP-012", Detail: "it answers without a credential: anyone who can reach it can use it"}, started)
		return
	}
	ctx, cancel := r.context()
	defer cancel()
	bare := *r
	bare.headers = http.Header{}
	var a answer
	var err error
	if s.modern {
		a, err = bare.post(ctx, 4, "server/discover", modernParams(modernVersion), bare.modernHeaders("server/discover", modernVersion))
	} else {
		a, err = bare.post(ctx, 4, "initialize", initializeParams(), bare.headers)
		if err == nil {
			bare.end(&server{versions: s.versions, session: a.header.Get("Mcp-Session-Id")})
		}
	}
	switch {
	case err != nil:
		r.add(interop.Step{Name: StepAccess, Status: interop.NotChecked, CheckID: "CS-MCP-011", Detail: "without the headers: " + err.Error()}, started)
	case a.status == http.StatusUnauthorized && strings.Contains(a.header.Get("WWW-Authenticate"), "resource_metadata"):
		r.add(interop.Step{Name: StepAccess, Status: interop.Passed, Detail: "without the headers it answers 401 and says where to sign in"}, started)
		r.identity(a, s.modern)
	case a.status == http.StatusUnauthorized || a.status == http.StatusForbidden:
		r.add(signIn(a), started)
		r.identity(a, s.modern)
	default:
		r.add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-MCP-012", Detail: "it also answers without the headers given: " + a.what()}, started)
	}
}

func signIn(a answer) interop.Step {
	return interop.Step{
		Name: StepAccess, Status: interop.Warned, CheckID: "CS-MCP-013",
		Detail: fmt.Sprintf("without a credential it answers %d and does not say where to sign in", a.status),
		Why:    "A client that does not already know how to sign in cannot find out.",
		Fix:    `Answer 401 with WWW-Authenticate: Bearer resource_metadata="…" (RFC 9728).`,
	}
}

// refused handles an answer that says the caller is not allowed.
func (r *run) refused(a answer, started time.Time) bool {
	if a.status != http.StatusUnauthorized && a.status != http.StatusForbidden {
		return false
	}
	detail := fmt.Sprintf("HTTP %d: nothing could be asked without a credential", a.status)
	fix := "Give one with --header-env, for example Authorization=TOKEN_VARIABLE (the variable holds \"Bearer …\")."
	if len(r.headers) > 0 {
		detail = fmt.Sprintf("HTTP %d with the headers given", a.status)
		fix = "Check that the credential is right, not expired, and allowed for this server."
	}
	r.add(interop.Step{Name: StepMCP, Status: interop.Failed, CheckID: "CS-MCP-014", Detail: detail, Why: "The server refused the request, so nothing about it could be checked.", Fix: fix}, started)
	if len(r.headers) == 0 {
		if a.status == http.StatusUnauthorized && strings.Contains(a.header.Get("WWW-Authenticate"), "resource_metadata") {
			r.add(interop.Step{Name: StepAccess, Status: interop.Passed, Detail: "it says where to sign in"}, time.Now())
		} else {
			r.add(signIn(a), time.Now())
		}
		// the generation is not known yet, so both are tried
		r.identity(a, true, false)
	}
	return true
}

// origin sends the first request again as a web page of a stranger would.
func (r *run) origin(s *server) {
	started := time.Now()
	ctx, cancel := r.context()
	defer cancel()
	var a answer
	var err error
	if s.modern {
		h := r.modernHeaders("server/discover", modernVersion)
		h.Set("Origin", badOrigin)
		a, err = r.post(ctx, 5, "server/discover", modernParams(modernVersion), h)
	} else {
		h := r.headers.Clone()
		h.Set("Origin", badOrigin)
		a, err = r.post(ctx, 5, "initialize", initializeParams(), h)
		if err == nil {
			r.end(&server{versions: s.versions, session: a.header.Get("Mcp-Session-Id")})
		}
	}
	switch {
	case err != nil:
		r.add(interop.Step{Name: StepOrigin, Status: interop.NotChecked, CheckID: "CS-MCP-011", Detail: err.Error()}, started)
	case a.status == http.StatusForbidden:
		r.add(interop.Step{Name: StepOrigin, Status: interop.Passed, Detail: "a request from a foreign web page is refused with 403"}, started)
	default:
		r.add(interop.Step{
			Name: StepOrigin, Status: interop.Warned, CheckID: "CS-MCP-015",
			Detail: "a request with the Origin of a foreign web page was not refused: " + a.what(),
			Why:    "A web page you visit could reach the server through your browser (DNS rebinding).",
			Fix:    "Check the Origin header and answer 403 to one that is not allowed.",
		}, started)
	}
}

func (r *run) noAnswer(err error, started time.Time) {
	detail, fix := err.Error(), "Check that this is the MCP endpoint, and that the server is running."
	if errors.Is(err, context.DeadlineExceeded) {
		detail = fmt.Sprintf("no answer within %s", r.opts.Timeout)
		fix = "Check that the server answers, or give it longer with --timeout."
	}
	r.add(interop.Step{Name: StepMCP, Status: interop.Failed, CheckID: "CS-MCP-004", Detail: detail, Why: "The port is open, but an MCP client could not talk to what is behind it.", Fix: fix}, started)
}

func (r *run) notMCP(ctx context.Context, failed string, a answer, started time.Time) {
	step := interop.Step{
		Name: StepMCP, Status: interop.Failed, CheckID: "CS-MCP-004",
		Detail: "neither server/discover nor initialize was answered as MCP: " + failed,
		Why:    "An MCP client could not talk to what is behind this address.",
		Fix:    "Check the path of the address: the MCP endpoint is often /mcp.",
	}
	switch {
	case a.status >= 300 && a.status < 400:
		step.Detail = fmt.Sprintf("redirected (HTTP %d) to %s", a.status, a.header.Get("Location"))
		step.Fix = "Give that address if you trust it. Redirects are not followed, so a credential goes only where you said."
	case r.oldTransport(ctx):
		step.CheckID = "CS-MCP-005"
		step.Detail = "it uses the HTTP+SSE transport of 2024-11-05, which this check does not speak"
		step.Why = "That transport is deprecated; newer clients may not connect."
		step.Fix = "Move the server to Streamable HTTP."
	}
	r.add(step, started)
}

// skipTheRest lists every step that did not run, so that it is not taken to have passed.
func (r *run) skipTheRest() {
	ran := map[string]bool{}
	for _, s := range r.report.Steps {
		ran[s.Name] = true
	}
	names := []string{reach.StepDNS, reach.StepTCP, reach.StepTLS, StepMCP, StepErrors, StepAccess, StepOrigin, StepTools, StepResources, StepPrompts, StepDefinitions, lifecheck.StepName}
	if r.opts.Expect != nil {
		names = append(names, StepCompare)
	}
	if r.opts.Call != nil {
		names = append(names, StepCall)
	}
	for _, name := range names {
		reason := "the check stopped at a failure"
		if r.report.Verdict == Answers {
			reason = "there was no complete tool list"
		}
		if !ran[name] {
			r.report.Steps = append(r.report.Steps, interop.Step{Name: name, Status: interop.NotChecked, CheckID: "CS-MCP-011", Detail: reason})
		}
	}
}

func (r *run) words() string {
	if r.report.Verdict == Answers {
		if r.compared {
			return "answers as MCP (compared with the saved list)"
		}
		return "answers as MCP"
	}
	for _, s := range r.report.Steps {
		if s.CheckID == "CS-MCP-014" {
			return "refused access, so MCP could not be checked"
		}
	}
	return "did not answer as MCP"
}
