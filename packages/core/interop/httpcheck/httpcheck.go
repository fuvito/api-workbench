// Package httpcheck is what the REST and WebSocket checks share: the address, the headers, the
// masking of credentials and the first layers of reaching the host.
package httpcheck

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
)

const defaultTimeout = 10 * time.Second

// Options says what to reach. Headers are sent to the host of Address and nowhere else, and their
// values are never written.
type Options struct {
	Address string
	Headers map[string]string
	TLS     executor.TLSFiles
	// Timeout is for each step; 10 seconds when zero.
	Timeout time.Duration
	// Doing is told what the check is about to wait for.
	Doing func(string)
}

// Run is one check that is going on.
type Run struct {
	Ctx     context.Context
	Opts    Options
	URL     *url.URL
	Headers http.Header
	TLS     *tls.Config
	Report  *interop.Report
	secrets []string
}

// New reads the options. schemes are the address schemes allowed, the plain one first of each pair.
func New(ctx context.Context, opts Options, protocol string, reserved, schemes []string) (*Run, error) {
	u, err := url.Parse(opts.Address)
	if err != nil || !slices.Contains(schemes, u.Scheme) || u.Hostname() == "" {
		return nil, fmt.Errorf("give an address that starts with %s://", strings.Join(schemes, ":// or "))
	}
	if u.User != nil {
		return nil, fmt.Errorf("leave the credential out of the address: give it as a header")
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if err := opts.TLS.Apply(cfg); err != nil {
		return nil, err
	}
	r := &Run{Ctx: ctx, Opts: opts, URL: u, Headers: http.Header{}, TLS: cfg, Report: &interop.Report{
		SchemaVersion: interop.SchemaVersion, Protocol: protocol, Encrypted: u.Scheme == "https" || u.Scheme == "wss",
	}}
	for name, value := range opts.Headers {
		if name == "" || strings.ContainsAny(name, " :\r\n") || strings.ContainsAny(value, "\r\n") {
			return nil, fmt.Errorf("%q cannot be sent as a header", interop.Clean(name))
		}
		if slices.Contains(reserved, strings.ToLower(name)) {
			return nil, fmt.Errorf("header %s is set by the check itself", name)
		}
		r.Headers.Set(name, value)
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
	r.Report.Target = shown.String()
	return r, nil
}

// Doing says what is being waited for.
func (r *Run) Doing(what string) {
	if r.Opts.Doing != nil {
		r.Opts.Doing(what)
	}
}

// Hide masks the credentials in text from the target, which may repeat them.
func (r *Run) Hide(text string) string {
	for _, secret := range r.secrets {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "***")
		}
	}
	return text
}

// Add records one step.
func (r *Run) Add(s interop.Step, started time.Time) {
	s.Detail = interop.Clean(r.Hide(s.Detail))
	s.DurationMS = time.Since(started).Milliseconds()
	r.Report.Steps = append(r.Report.Steps, s)
}

// Reach resolves, connects and checks TLS. prefix starts the check IDs.
func (r *Run) Reach(prefix, plainFix string) bool {
	port := r.URL.Port()
	if port == "" {
		port = "80"
		if r.Report.Encrypted {
			port = "443"
		}
	}
	target := reach.Target{
		Ctx: r.Ctx, Address: net.JoinHostPort(r.URL.Hostname(), port), Host: r.URL.Hostname(), Timeout: r.Opts.Timeout,
		Prefix:          prefix,
		PlaintextDetail: "not encrypted: anyone on the way can read and change the traffic",
		PlaintextFix:    plainFix,
		Add:             r.Add,
	}
	r.Doing("connecting")
	if !target.Resolve() || !target.Connect() {
		return false
	}
	var cfg *tls.Config
	if r.Report.Encrypted {
		cfg = r.TLS.Clone()
		cfg.ServerName = r.URL.Hostname()
	}
	_, ok := target.Handshake(cfg)
	return ok
}

// SkipTheRest lists every step that did not run, so that it is not taken to have passed.
func (r *Run) SkipTheRest(id string, names ...string) {
	ran := map[string]bool{}
	for _, s := range r.Report.Steps {
		ran[s.Name] = true
	}
	for _, name := range append([]string{reach.StepDNS, reach.StepTCP, reach.StepTLS}, names...) {
		if !ran[name] {
			r.Report.Steps = append(r.Report.Steps, interop.Step{Name: name, Status: interop.NotChecked, CheckID: id, Detail: "an earlier step gave nothing to go on"})
		}
	}
}
