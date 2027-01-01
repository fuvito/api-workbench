// Package reach is the first layers of every protocol check of Agent Interoperability: the host
// name, the TCP connection and TLS. Each protocol gives the findings its own check IDs.
package reach

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// The names of the steps.
const (
	StepDNS = "Host name"
	StepTCP = "TCP connection"
	StepTLS = "TLS"
)

const expiresSoon = 30 * 24 * time.Hour

// Target is what to reach and how to report it.
type Target struct {
	Ctx     context.Context
	Address string // host:port
	Host    string
	Timeout time.Duration
	// Prefix starts the check IDs, such as CS-GRPC. The numbers are the same for every protocol:
	// 001 name, 002 connection, 003 TLS, 006 certificate about to expire, 007 not encrypted.
	Prefix string
	// Plaintext is how to say "without TLS" and what to do about it, in the protocol's terms.
	PlaintextDetail, PlaintextFix string
	// Add records one step.
	Add func(interop.Step, time.Time)
}

// Loopback says whether a host name or address is this computer's own.
func Loopback(host string) bool {
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
}

// Resolve looks the host name up.
func (t Target) Resolve() bool {
	started := time.Now()
	if net.ParseIP(t.Host) != nil {
		t.Add(interop.Step{Name: StepDNS, Status: interop.NotApplicable, Detail: "the address is an IP address"}, started)
		return true
	}
	ctx, cancel := context.WithTimeout(t.Ctx, t.Timeout)
	defer cancel()
	ips, err := net.DefaultResolver.LookupHost(ctx, t.Host)
	if err != nil {
		t.Add(interop.Step{
			Name: StepDNS, Status: interop.Failed, CheckID: t.Prefix + "-001", Detail: err.Error(),
			Why: "Without an IP address for the name nothing can be sent.",
			Fix: "Check the spelling of the host name, and that this computer can resolve it (VPN, DNS).",
		}, started)
		return false
	}
	t.Add(interop.Step{Name: StepDNS, Status: interop.Passed, Detail: t.Host + " is " + strings.Join(ips, ", ")}, started)
	return true
}

func (t Target) dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "tcp", t.Address)
}

// Connect opens a TCP connection.
func (t Target) Connect() bool {
	started := time.Now()
	ctx, cancel := context.WithTimeout(t.Ctx, t.Timeout)
	defer cancel()
	conn, err := t.dial(ctx)
	if err != nil {
		t.Add(interop.Step{
			Name: StepTCP, Status: interop.Failed, CheckID: t.Prefix + "-002", Detail: err.Error(),
			Why: "Nothing accepted the connection, so the protocol could not be tried.",
			Fix: "Check the port, that the server is running, and that no firewall is in the way.",
		}, started)
		return false
	}
	remote := conn.RemoteAddr().String()
	_ = conn.Close()
	t.Add(interop.Step{Name: StepTCP, Status: interop.Passed, Detail: "connected to " + remote}, started)
	return true
}

// Handshake checks TLS. A nil cfg means the target is not encrypted. The state is that of a
// handshake that succeeded.
func (t Target) Handshake(cfg *tls.Config) (tls.ConnectionState, bool) {
	started := time.Now()
	var none tls.ConnectionState
	if cfg == nil {
		step := interop.Step{Name: StepTLS, Status: interop.NotApplicable, CheckID: t.Prefix + "-007", Detail: t.PlaintextDetail}
		// what stays on this computer cannot be read on the way
		if !Loopback(t.Host) {
			step.Status = interop.Warned
			step.Why, step.Fix = "A credential or data sent this way can be read and changed on the way.", "Offer it over TLS."
		}
		t.Add(step, started)
		return none, true
	}
	ctx, cancel := context.WithTimeout(t.Ctx, t.Timeout)
	defer cancel()
	conn, err := t.dial(ctx)
	if err != nil {
		t.tlsFailed(err, started)
		return none, false
	}
	defer func() { _ = conn.Close() }()
	secured := tls.Client(conn, cfg)
	if err := secured.HandshakeContext(ctx); err != nil {
		t.tlsFailed(err, started)
		return none, false
	}
	state := secured.ConnectionState()
	t.certificate(state, started)
	return state, true
}

func (t Target) certificate(state tls.ConnectionState, started time.Time) {
	step := interop.Step{Name: StepTLS, Status: interop.Passed, Detail: tls.VersionName(state.Version) + ", certificate verified"}
	if len(state.PeerCertificates) > 0 {
		cert := state.PeerCertificates[0]
		step.Detail += fmt.Sprintf(": %s, issued by %s, valid until %s", cert.Subject, cert.Issuer, cert.NotAfter.UTC().Format("2006-01-02"))
		if time.Until(cert.NotAfter) < expiresSoon {
			step.Status, step.CheckID = interop.Warned, t.Prefix+"-006"
			step.Why = "When it expires every client that verifies it stops connecting."
			step.Fix = "Renew the certificate."
		}
	}
	t.Add(step, started)
}

func (t Target) tlsFailed(err error, started time.Time) {
	fix := "Check the certificate: its name, dates and issuer."
	var notTLS tls.RecordHeaderError
	var unknown x509.UnknownAuthorityError
	var name x509.HostnameError
	switch {
	case errors.As(err, &notTLS):
		fix = "The server does not speak TLS on this port. If that is intended, " + t.PlaintextFix + "."
	case errors.As(err, &unknown):
		fix = "The issuer is not trusted here. For your own CA, give its certificate with --ca-cert."
	case errors.As(err, &name):
		fix = "Connect by a name the certificate has, or get a certificate with this name."
	}
	t.Add(interop.Step{
		Name: StepTLS, Status: interop.Failed, CheckID: t.Prefix + "-003", Detail: err.Error(),
		Why: "A client that verifies certificates cannot talk to this server.", Fix: fix,
	}, started)
}
