// Package grpccheck tests whether an address can be reached and answers as gRPC.
//
// It speaks just enough gRPC itself, over net/http, so that what the server sent is seen as it was
// sent. A gRPC client library turns a plain web server's 404 into the gRPC status UNIMPLEMENTED,
// which would let a server that is not gRPC pass.
package grpccheck

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
)

// Verdicts of a report.
const (
	Answers       = "answers-grpc"
	DoesNotAnswer = "failed"
)

// The names of the steps, in the order they run.
const (
	StepDNS   = "Host name"
	StepTCP   = "TCP connection"
	StepTLS   = "TLS"
	StepHTTP2 = "HTTP/2"
	StepGRPC  = "gRPC"
	// StepReflection asks the server what it offers.
	StepReflection = "Reflection"
	StepContract   = "Contract"
	// StepCompare compares the two; there is one step for each difference.
	StepCompare = "Server vs contract"
	StepCall    = "Call"
)

const (
	defaultTimeout = 10 * time.Second
	expiresSoon    = 30 * 24 * time.Hour
	// probePath is a method no server has, so the question cannot run anything.
	probePath = "/clearsignal.probe.v1.Probe/DoesNotExist"
	maxBody   = 64 << 10
)

// Options says what to check.
type Options struct {
	// Address is host:port.
	Address string
	// Plaintext connects without TLS.
	Plaintext bool
	// TLS holds extra CA certificates and a client certificate, as files.
	TLS executor.TLSFiles
	// Timeout is for each step; 10 seconds when zero.
	Timeout time.Duration
	// Contract is what the user supplied, from LoadContract; nil when nothing was.
	Contract *Contract
	// Call is the method to call; nil calls nothing.
	Call *CallRequest
	// Metadata is sent with the reflection questions and the call. It is never written anywhere.
	Metadata map[string]string
}

type run struct {
	ctx    context.Context
	opts   Options
	host   string
	report *interop.Report
}

// Run checks the address. An error means nothing could be tried (a bad address or certificate
// file); everything learned about the target is in the report.
func Run(ctx context.Context, opts Options) (*interop.Report, error) {
	host, err := parseAddress(opts.Address)
	if err != nil {
		return nil, err
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	if err := CheckMetadata(opts.Metadata); err != nil {
		return nil, err
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host, NextProtos: []string{"h2"}}
	if err := opts.TLS.Apply(cfg); err != nil {
		return nil, err
	}
	r := &run{ctx: ctx, opts: opts, host: host, report: &interop.Report{
		SchemaVersion: interop.SchemaVersion,
		Target:        opts.Address,
		Protocol:      "grpc",
		Encrypted:     !opts.Plaintext,
		Verdict:       DoesNotAnswer,
		NotCovered:    []string{"calling a method", "authentication"},
	}}

	ok := r.resolve() && r.connect() && r.handshake(cfg.Clone())
	if ok {
		r.probe(cfg.Clone())
	}
	known := r.contract(cfg.Clone())
	if opts.Call != nil && r.report.Verdict == Answers {
		r.call(cfg.Clone(), known)
	}
	if r.report.Call != nil {
		r.report.NotCovered[slices.Index(r.report.NotCovered, "calling a method")] = "whether the reply is right (only that it fits the contract), and the other methods"
	}
	r.skipTheRest()
	r.report.Words = words(r.report)
	return r.report, ctx.Err()
}

func parseAddress(address string) (string, error) {
	if strings.Contains(address, "://") || strings.ContainsAny(address, "/@?# ") {
		return "", fmt.Errorf("%q is not an address: give host:port, such as localhost:50051", interop.Clean(address))
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" {
		return "", fmt.Errorf("%q is not an address: give host:port, such as localhost:50051", address)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("%q: the port must be a number from 1 to 65535", address)
	}
	return host, nil
}

func (r *run) add(s interop.Step, started time.Time) {
	s.Detail = interop.Clean(s.Detail)
	s.DurationMS = time.Since(started).Milliseconds()
	r.report.Steps = append(r.report.Steps, s)
}

func (r *run) resolve() bool {
	started := time.Now()
	if net.ParseIP(r.host) != nil {
		r.add(interop.Step{Name: StepDNS, Status: interop.NotApplicable, Detail: "the address is an IP address"}, started)
		return true
	}
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	ips, err := net.DefaultResolver.LookupHost(ctx, r.host)
	if err != nil {
		r.add(interop.Step{
			Name: StepDNS, Status: interop.Failed, CheckID: "CS-GRPC-001", Detail: err.Error(),
			Why: "Without an IP address for the name nothing can be sent.",
			Fix: "Check the spelling of the host name, and that this computer can resolve it (VPN, DNS).",
		}, started)
		return false
	}
	r.add(interop.Step{Name: StepDNS, Status: interop.Passed, Detail: r.host + " is " + strings.Join(ips, ", ")}, started)
	return true
}

func (r *run) dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "tcp", r.opts.Address)
}

func (r *run) connect() bool {
	started := time.Now()
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	conn, err := r.dial(ctx)
	if err != nil {
		r.add(interop.Step{
			Name: StepTCP, Status: interop.Failed, CheckID: "CS-GRPC-002", Detail: err.Error(),
			Why: "Nothing accepted the connection, so the protocol could not be tried.",
			Fix: "Check the port, that the server is running, and that no firewall is in the way.",
		}, started)
		return false
	}
	remote := conn.RemoteAddr().String()
	_ = conn.Close()
	r.add(interop.Step{Name: StepTCP, Status: interop.Passed, Detail: "connected to " + remote}, started)
	return true
}

// handshake also settles HTTP/2 for TLS, where it is agreed during the handshake.
func (r *run) handshake(cfg *tls.Config) bool {
	started := time.Now()
	if r.opts.Plaintext {
		r.add(interop.Step{
			Name: StepTLS, Status: interop.NotApplicable, CheckID: "CS-GRPC-007",
			Detail: "not encrypted (--plaintext): anyone on the way can read and change the traffic",
		}, started)
		return true
	}
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()
	conn, err := r.dial(ctx)
	if err != nil {
		return r.tlsFailed(err, started)
	}
	defer func() { _ = conn.Close() }()
	secured := tls.Client(conn, cfg)
	if err := secured.HandshakeContext(ctx); err != nil {
		return r.tlsFailed(err, started)
	}
	state := secured.ConnectionState()
	r.certificate(state, started)

	if state.NegotiatedProtocol != "h2" {
		offered := state.NegotiatedProtocol
		if offered == "" {
			offered = "no protocol"
		}
		r.add(interop.Step{
			Name: StepHTTP2, Status: interop.Failed, CheckID: "CS-GRPC-004",
			Detail: "the server agreed on " + offered + " in the TLS handshake, not h2",
			Why:    "gRPC runs over HTTP/2 only.",
			Fix:    "Turn HTTP/2 on in the server or in the proxy in front of it.",
		}, time.Now())
		return false
	}
	r.add(interop.Step{Name: StepHTTP2, Status: interop.Passed, Detail: "agreed in the TLS handshake (h2)"}, time.Now())
	return true
}

func (r *run) certificate(state tls.ConnectionState, started time.Time) {
	step := interop.Step{Name: StepTLS, Status: interop.Passed, Detail: tls.VersionName(state.Version) + ", certificate verified"}
	if len(state.PeerCertificates) > 0 {
		cert := state.PeerCertificates[0]
		step.Detail += fmt.Sprintf(": %s, issued by %s, valid until %s", cert.Subject, cert.Issuer, cert.NotAfter.UTC().Format("2006-01-02"))
		if time.Until(cert.NotAfter) < expiresSoon {
			step.Status, step.CheckID = interop.Warned, "CS-GRPC-006"
			step.Why = "When it expires every client that verifies it stops connecting."
			step.Fix = "Renew the certificate."
		}
	}
	r.add(step, started)
}

func (r *run) tlsFailed(err error, started time.Time) bool {
	fix := "Check the certificate: its name, dates and issuer."
	var notTLS tls.RecordHeaderError
	var unknown x509.UnknownAuthorityError
	var name x509.HostnameError
	switch {
	case errors.As(err, &notTLS):
		fix = "The server does not speak TLS on this port. If that is intended, use --plaintext."
	case errors.As(err, &unknown):
		fix = "The issuer is not trusted here. For your own CA, give its certificate with --ca-cert."
	case errors.As(err, &name):
		fix = "Connect by a name the certificate has, or get a certificate with this name."
	}
	r.add(interop.Step{
		Name: StepTLS, Status: interop.Failed, CheckID: "CS-GRPC-003", Detail: err.Error(),
		Why: "A client that verifies certificates cannot talk to this server.", Fix: fix,
	}, started)
	return false
}

// probe calls a method no server has. A gRPC server answers that with a gRPC status.
func (r *run) probe(cfg *tls.Config) {
	started := time.Now()
	ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
	defer cancel()

	var protocols http.Protocols
	scheme := "https"
	if r.opts.Plaintext {
		scheme = "http"
		protocols.SetUnencryptedHTTP2(true)
	} else {
		protocols.SetHTTP2(true)
	}
	// no proxy: the steps before connected directly, and this one must test the same thing
	transport := &http.Transport{TLSClientConfig: cfg, Protocols: &protocols}
	defer transport.CloseIdleConnections()

	target := url.URL{Scheme: scheme, Host: r.opts.Address, Path: probePath}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), bytes.NewReader(make([]byte, 5)))
	if err != nil {
		r.notGRPC(err.Error(), "", started)
		return
	}
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("TE", "trailers")
	req.Header.Set("User-Agent", "clrsig")

	res, err := transport.RoundTrip(req)
	if err != nil {
		r.noAnswer(err, started)
		return
	}
	defer func() { _ = res.Body.Close() }()
	if r.opts.Plaintext {
		r.add(interop.Step{Name: StepHTTP2, Status: interop.Passed, Detail: "the server answered in HTTP/2"}, started)
	}
	if _, err := io.Copy(io.Discard, io.LimitReader(res.Body, maxBody)); err != nil {
		r.notGRPC("the answer broke off: "+err.Error(), "", started)
		return
	}

	contentType := res.Header.Get("Content-Type")
	status, message := res.Trailer.Get("Grpc-Status"), res.Trailer.Get("Grpc-Message")
	if status == "" {
		// an answer with no body carries the status in the headers
		status, message = res.Header.Get("Grpc-Status"), res.Header.Get("Grpc-Message")
	}
	code, err := strconv.Atoi(status)
	if !strings.HasPrefix(contentType, "application/grpc") || err != nil {
		r.notGRPC(fmt.Sprintf("answered HTTP %d with Content-Type %q and no gRPC status", res.StatusCode, contentType), "", started)
		return
	}
	detail := "answered a call to a method that does not exist with status " + codeName(code)
	if decoded, err := url.PathUnescape(message); err == nil && decoded != "" {
		detail += ": " + decoded
	}
	r.add(interop.Step{Name: StepGRPC, Status: interop.Passed, Detail: detail}, started)
	r.report.Verdict = Answers
}

func (r *run) noAnswer(err error, started time.Time) {
	detail, fix := err.Error(), ""
	// what net/http says when the bytes that came back are not HTTP/2 frames
	if r.opts.Plaintext && (strings.Contains(detail, "frame too large") || strings.Contains(detail, "HTTP/1.1")) {
		r.add(interop.Step{
			Name: StepHTTP2, Status: interop.Failed, CheckID: "CS-GRPC-004",
			Detail: "the server did not answer in HTTP/2: " + detail,
			Why:    "gRPC runs over HTTP/2 only.",
			Fix:    "Check the port. If a proxy or a web server is there, it must pass HTTP/2 without TLS (h2c) through.",
		}, started)
		return
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		detail = fmt.Sprintf("no answer within %s", r.opts.Timeout)
		fix = "Check that the server answers, or give it longer with --timeout."
	case r.opts.Plaintext:
		fix = "The server may expect TLS (leave --plaintext out), or speak only HTTP/1.1."
	case strings.Contains(detail, "certificate required"):
		fix = "The server asks for a client certificate: give --client-cert and --client-key."
	}
	r.notGRPC(detail, fix, started)
}

func (r *run) notGRPC(detail, fix string, started time.Time) {
	if fix == "" {
		fix = "Check that this is the gRPC port, and that any proxy in front passes HTTP/2 and trailers through."
	}
	r.add(interop.Step{
		Name: StepGRPC, Status: interop.Failed, CheckID: "CS-GRPC-005", Detail: detail,
		Why: "The port is open, but a gRPC client could not talk to what is behind it.", Fix: fix,
	}, started)
}

// maxDifferences is how many differences are listed one by one.
const maxDifferences = 50

// contract asks a server that answers as gRPC what it offers, and compares that with what the
// user supplied.
func (r *run) contract(cfg *tls.Config) (known []protoreflect.ServiceDescriptor) {
	supplied := r.opts.Contract
	var server *reflected
	started := time.Now()
	if r.report.Verdict == Answers {
		var err error
		if server, err = r.reflectServer(cfg); err != nil {
			detail := "not available: " + r.hide(status.Convert(err).Message())
			if status.Code(err) == codes.Unauthenticated || status.Code(err) == codes.PermissionDenied {
				detail += " (credentials can be given with --metadata-env)"
			}
			if status.Code(err) == codes.Unimplemented {
				detail = "the server does not offer it, which is allowed"
			}
			r.add(interop.Step{Name: StepReflection, Status: interop.NotChecked, CheckID: "CS-GRPC-009", Detail: detail}, started)
		} else {
			r.add(interop.Step{Name: StepReflection, Status: interop.Passed, Detail: fmt.Sprintf("answered (%s) with %d service(s)", server.version, len(server.services))}, started)
		}
	}

	switch {
	case supplied != nil:
		known = supplied.services
		r.report.Contract = &interop.Contract{Source: supplied.source, Services: listed(supplied.services)}
		r.add(interop.Step{Name: StepContract, Status: interop.Passed, Detail: fmt.Sprintf("read from %s: %d service(s)", supplied.source, len(supplied.services))}, time.Now())
	case server != nil && len(server.services) > 0:
		known = server.services
		r.report.Contract = &interop.Contract{Source: "reflection", Services: listed(server.services)}
		r.add(interop.Step{Name: StepContract, Status: interop.Passed, Detail: fmt.Sprintf("taken from the server's reflection: %d service(s)", len(server.services))}, time.Now())
		r.report.NotCovered = append([]string{"whether the server does what its own description says"}, r.report.NotCovered...)
	default:
		r.add(interop.Step{
			Name: StepContract, Status: interop.NotChecked, CheckID: "CS-GRPC-010",
			Detail: "none: give --proto or --descriptor-set to see the services and methods",
		}, time.Now())
		r.report.NotCovered = append([]string{"the contract (services, methods and messages)"}, r.report.NotCovered...)
	}
	if supplied == nil {
		return known
	}
	if server == nil {
		r.report.NotCovered = append([]string{"whether the server has what the contract says"}, r.report.NotCovered...)
		return known
	}
	r.report.Contract.Compared = true
	r.differences(compare(supplied.services, server.services))
	return known
}

func (r *run) differences(found []difference) {
	explain := map[string]interop.Step{
		"CS-GRPC-011": {Status: interop.Failed, Why: "A client built from the contract gets UNIMPLEMENTED for it.", Fix: "Deploy the version of the server that has it, or correct the contract."},
		"CS-GRPC-012": {Status: interop.Failed, Why: "Client and server read the same bytes differently, or one cannot send what the other expects.", Fix: "Use one contract on both sides. A field keeps its number and type for good."},
		"CS-GRPC-013": {Status: interop.Warned, Why: "The bytes still fit, but the JSON form and generated code use the name.", Fix: "Use the same name on both sides."},
		"CS-GRPC-014": {Status: interop.Passed},
	}
	failing := 0
	for i, d := range found {
		if i == maxDifferences {
			break
		}
		step := explain[d.id]
		step.Name, step.CheckID, step.Detail = StepCompare, d.id, d.detail
		r.add(step, time.Now())
		if d.id != "CS-GRPC-014" {
			failing++
		}
	}
	if rest := found[min(len(found), maxDifferences):]; len(rest) > 0 {
		// the worst of what is left decides, so a long list cannot hide a failure
		worst := explain["CS-GRPC-014"]
		worst.CheckID = "CS-GRPC-014"
		for _, d := range rest {
			if s := explain[d.id]; s.Status == interop.Failed || (s.Status == interop.Warned && worst.Status != interop.Failed) {
				worst, worst.CheckID = s, d.id
			}
		}
		worst.Name, worst.Detail = StepCompare, fmt.Sprintf("and %d more difference(s), not listed", len(rest))
		r.add(worst, time.Now())
	}
	if failing == 0 && len(found) <= maxDifferences {
		r.add(interop.Step{Name: StepCompare, Status: interop.Passed, Detail: "the server has everything the contract names, with the same types"}, time.Now())
	}
}

// words says the verdict, and how far the contract was checked.
func words(r *interop.Report) string {
	if r.Verdict != Answers {
		return "did not answer as gRPC"
	}
	switch {
	case r.Contract == nil:
		return "answers as gRPC (contract not known)"
	case r.Contract.Compared:
		return "answers as gRPC (compared with the contract from " + r.Contract.Source + ")"
	case r.Contract.Source == "reflection":
		return "answers as gRPC (contract from its own reflection, nothing to compare with)"
	}
	return "answers as gRPC (contract read, not compared with the server)"
}

// skipTheRest lists every step that did not run, so that it is not taken to have passed.
func (r *run) skipTheRest() {
	ran := map[string]bool{}
	for _, s := range r.report.Steps {
		ran[s.Name] = true
	}
	names := []string{StepDNS, StepTCP, StepTLS, StepHTTP2, StepGRPC, StepReflection}
	if r.opts.Contract != nil {
		names = append(names, StepCompare)
	}
	if r.opts.Call != nil {
		names = append(names, StepCall)
	}
	for _, name := range names {
		reason := "the check stopped at a failure"
		if name == StepCompare && r.report.Verdict == Answers {
			reason = "the server gave no description to compare with"
		}
		if !ran[name] {
			r.report.Steps = append(r.report.Steps, interop.Step{
				Name: name, Status: interop.NotChecked, CheckID: "CS-GRPC-008", Detail: reason,
			})
		}
	}
}

func codeName(code int) string {
	names := []string{"OK", "CANCELLED", "UNKNOWN", "INVALID_ARGUMENT", "DEADLINE_EXCEEDED", "NOT_FOUND", "ALREADY_EXISTS",
		"PERMISSION_DENIED", "RESOURCE_EXHAUSTED", "FAILED_PRECONDITION", "ABORTED", "OUT_OF_RANGE", "UNIMPLEMENTED",
		"INTERNAL", "UNAVAILABLE", "DATA_LOSS", "UNAUTHENTICATED"}
	if code >= 0 && code < len(names) {
		return names[code]
	}
	return strconv.Itoa(code)
}
