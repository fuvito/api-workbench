// Package a2acheck tests whether an agent can be reached and speaks A2A (Agent2Agent) as its agent
// card says, in either generation: 1.0, or 0.3 and earlier.
//
// It speaks the protocol itself. It asks for a task that does not exist, which reads and runs
// nothing, and sends a message only when the caller asks for one.
package a2acheck

import (
	"context"
	"crypto/tls"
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
)

// Verdicts of a report.
const (
	Answers       = "answers-a2a"
	DoesNotAnswer = "failed"
)

// The names of the steps after reach's, in the order they run.
const (
	StepCard      = "Agent card"
	StepContents  = "Card contents"
	StepInterface = "Interface"
	StepA2A       = "A2A"
	StepAccess    = "Access"
	StepSkills    = "Skills"
	StepSignature = "Signature"
	StepSend      = "Send"
)

const defaultTimeout = 10 * time.Second

// Options says what to check.
type Options struct {
	// Address is the agent's host, or the URL of its card.
	Address string
	// Headers are sent to the host of Address and nowhere else. Their values are never written.
	Headers map[string]string
	TLS     executor.TLSFiles
	// Timeout is for each step; 10 seconds when zero.
	Timeout time.Duration
	// Send is the message to send; nil sends nothing.
	Send *SendRequest
	// Calls are messages sent after the checks, as the user listed them.
	Calls []agentfile.Call
	// AllowOtherHost lets Send go to an interface that is not on the host of Address.
	AllowOtherHost bool
	// Doing is told what the check is about to wait for.
	Doing func(string)
}

// reserved are the headers the check sets itself.
var reserved = []string{"host", "content-type", "content-length", "accept", "connection", "a2a-version"}

type run struct {
	ctx     context.Context
	opts    Options
	url     *url.URL
	headers http.Header
	client  *http.Client
	secrets []string
	report  *interop.Report
	// task is the id of the task the last message started.
	task string
	// atOnce asks for the task before it is done
	atOnce bool
	// messageID is set while a message may be sent twice
	messageID string
}

func (r *run) doing(what string) {
	if r.opts.Doing != nil {
		r.opts.Doing(what)
	}
}

func parseAddress(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, fmt.Errorf("give the address of the agent, such as https://agent.example.com")
	}
	if u.User != nil {
		return nil, fmt.Errorf("leave the credential out of the address: give it as a header")
	}
	return u, nil
}

// Run checks the agent. An error means nothing could be tried; everything learned about the agent
// is in the report.
func Run(ctx context.Context, opts Options) (*interop.Report, error) {
	started := time.Now()
	if err := agentfile.ValidateCalls(opts.Calls); err != nil {
		return nil, err
	}
	u, err := parseAddress(opts.Address)
	if err != nil {
		return nil, err
	}
	for name, value := range opts.Headers {
		if name == "" || strings.ContainsAny(name, " :\r\n") || strings.ContainsAny(value, "\r\n") {
			return nil, fmt.Errorf("%q cannot be sent as a header", interop.Clean(name))
		}
		if slices.Contains(reserved, strings.ToLower(name)) {
			return nil, fmt.Errorf("header %s is set by the check itself", name)
		}
	}
	if opts.Send != nil && strings.TrimSpace(opts.Send.Text) == "" {
		return nil, fmt.Errorf("give the text of the message")
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	// used for this host and for the hosts a card may name, so no server name is fixed
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if err := opts.TLS.Apply(cfg); err != nil {
		return nil, err
	}
	r := &run{ctx: ctx, opts: opts, url: u, headers: http.Header{}, report: &interop.Report{
		SchemaVersion: interop.SchemaVersion,
		Protocol:      "a2a",
		Encrypted:     u.Scheme == "https",
		Verdict:       DoesNotAnswer,
		NotCovered:    []string{"sending a message", "whether a skill does what its description says", "streaming, push notifications and the extended card", "verifying a signature of the card"},
	}}
	for name, value := range opts.Headers {
		r.headers.Set(name, value)
		// short values such as "true" are not secrets, and masking them would garble the report
		if token := value[strings.LastIndex(value, " ")+1:]; len(token) >= 6 {
			r.secrets = append(r.secrets, value, token)
		}
	}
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

	transport := reach.NewTransport(&http.Transport{TLSClientConfig: cfg, ForceAttemptHTTP2: true}, u)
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
		Prefix:          "CS-A2A",
		PlaintextDetail: "not encrypted (http): anyone on the way can read and change the traffic",
		PlaintextFix:    "use an http:// address",
		Add:             r.add,
	}
	r.doing("connecting")
	reached := target.Resolve() && target.Connect()
	if reached {
		var tlsCfg *tls.Config
		if u.Scheme == "https" {
			tlsCfg = cfg.Clone()
			tlsCfg.ServerName = u.Hostname()
		}
		_, reached = target.Handshake(tlsCfg)
	}
	if reached {
		r.agent()
	}
	if r.report.Call != nil {
		r.report.NotCovered[0] = "whether the reply is right, and following a task to its end"
	}
	r.token()
	r.skipTheRest()
	if step, ok := transport.Limits.Step(); ok {
		r.add(step, time.Now())
	}
	r.report.Words = r.words()
	r.report.Scope = interop.ScopeLine(started, slices.Collect(maps.Keys(opts.Headers)), opts.TLS.ClientCertFile != "", r.report.Versions.VersionScope())
	return r.report, ctx.Err()
}

// agent reads the card and, as far as it leads, talks to what it names.
func (r *run) agent() {
	c := r.card()
	if c == nil {
		return
	}
	r.versions(c)
	r.contents(c)
	r.skills(c)
	r.usable(c)
	r.signature(c)
	chosen, ok := r.choose(c)
	if !ok {
		return
	}
	if !r.speak(c, chosen) {
		return
	}
	r.claims(c, chosen)
	if r.opts.Send != nil {
		r.send(c, chosen)
	}
	r.calls(c, chosen)
	r.lifecycle(c, chosen)
}

// hide masks the credentials in text from the agent, which may repeat them.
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
	s.DurationMS = time.Since(started).Milliseconds()
	r.report.Steps = append(r.report.Steps, s)
}

// skipTheRest lists every step that did not run, so that it is not taken to have passed.
func (r *run) skipTheRest() {
	ran := map[string]bool{}
	for _, s := range r.report.Steps {
		ran[s.Name] = true
	}
	names := []string{reach.StepDNS, reach.StepTCP, reach.StepTLS, StepCard, StepContents, StepSkills, StepSignature, StepInterface, StepA2A, StepAccess, lifecheck.StepName}
	if r.opts.Send != nil {
		names = append(names, StepSend)
	}
	for _, name := range names {
		if !ran[name] {
			r.report.Steps = append(r.report.Steps, interop.Step{Name: name, Status: interop.NotChecked, CheckID: "CS-A2A-021", Detail: "an earlier step gave nothing to go on"})
		}
	}
}

func (r *run) words() string {
	if r.report.Verdict == Answers {
		return "answers as A2A"
	}
	card := false
	for _, s := range r.report.Steps {
		switch {
		case s.CheckID == "CS-A2A-016":
			return "refused access, so A2A could not be checked"
		case s.CheckID == "CS-A2A-013":
			return "could not check: it has an agent card, and offers no interface this check speaks"
		case s.Name == StepCard && s.Status != interop.Failed && s.Status != interop.NotChecked:
			card = true
		}
	}
	if card {
		return "has an agent card, and did not answer as A2A"
	}
	return "no agent card was read"
}
