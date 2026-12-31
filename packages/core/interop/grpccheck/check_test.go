package grpccheck_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

// certificate makes a self-signed certificate for 127.0.0.1 and localhost and returns it with the
// file that makes a client trust it.
func certificate(t *testing.T, lifetime time.Duration) (tls.Certificate, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test agent"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(lifetime),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, DNSNames: []string{"localhost"},
		IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, ca
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func serveGRPC(t *testing.T, opts ...grpc.ServerOption) string {
	t.Helper()
	l := listen(t)
	s := grpc.NewServer(opts...)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	return l.Addr().String()
}

func webServer(t *testing.T, configure func(*httptest.Server)) string {
	t.Helper()
	s := httptest.NewUnstartedServer(http.NotFoundHandler())
	configure(s)
	t.Cleanup(s.Close)
	return s.Listener.Addr().String()
}

func check(t *testing.T, opts grpccheck.Options) *interop.Report {
	t.Helper()
	if opts.Timeout == 0 {
		opts.Timeout = 5 * time.Second
	}
	r, err := grpccheck.Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Steps) != 5 {
		t.Fatalf("every step must be listed, got %+v", r.Steps)
	}
	for _, s := range r.Steps {
		if s.CheckID != "" {
			if _, ok := checks.ByID(s.CheckID); !ok {
				t.Errorf("%s is not in the check list", s.CheckID)
			}
		}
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
	t.Fatalf("no step %q in %+v", name, r.Steps)
	return interop.Step{}
}

func expect(t *testing.T, r *interop.Report, name string, status interop.Status, id string) interop.Step {
	t.Helper()
	s := step(t, r, name)
	if s.Status != status || s.CheckID != id {
		t.Errorf("%s: %s %s (%s), want %s %s", name, s.Status, s.CheckID, s.Detail, status, id)
	}
	return s
}

func TestPlaintextGRPCServerAnswers(t *testing.T) {
	r := check(t, grpccheck.Options{Address: serveGRPC(t), Plaintext: true})
	if r.Verdict != grpccheck.Answers || r.Fails(checks.Warning) {
		t.Fatalf("%+v", r)
	}
	expect(t, r, grpccheck.StepTLS, interop.NotApplicable, "CS-GRPC-007")
	expect(t, r, grpccheck.StepHTTP2, interop.Passed, "")
	if s := expect(t, r, grpccheck.StepGRPC, interop.Passed, ""); !strings.Contains(s.Detail, "UNIMPLEMENTED") {
		t.Errorf("detail: %s", s.Detail)
	}
}

func TestTLSGRPCServerAnswers(t *testing.T) {
	cert, ca := certificate(t, 365*24*time.Hour)
	address := serveGRPC(t, grpc.Creds(credentials.NewServerTLSFromCert(&cert)))
	r := check(t, grpccheck.Options{Address: address, TLS: executor.TLSFiles{CAFile: ca}})
	if r.Verdict != grpccheck.Answers || r.Fails(checks.Warning) {
		t.Fatalf("%+v", r)
	}
	expect(t, r, grpccheck.StepTLS, interop.Passed, "")
}

// A server that refuses everything without credentials still answers as gRPC.
func TestGRPCServerThatRefusesStillAnswers(t *testing.T) {
	address := serveGRPC(t, grpc.UnknownServiceHandler(func(any, grpc.ServerStream) error {
		return status.Error(codes.Unauthenticated, "no token\x1b[31m")
	}))
	r := check(t, grpccheck.Options{Address: address, Plaintext: true})
	s := expect(t, r, grpccheck.StepGRPC, interop.Passed, "")
	if !strings.Contains(s.Detail, "UNAUTHENTICATED") || strings.ContainsRune(s.Detail, 0x1b) {
		t.Errorf("detail: %q", s.Detail)
	}
}

func TestUnknownHostName(t *testing.T) {
	r := check(t, grpccheck.Options{Address: "no-such-host.invalid:50051", Plaintext: true})
	expect(t, r, grpccheck.StepDNS, interop.Failed, "CS-GRPC-001")
	expect(t, r, grpccheck.StepTCP, interop.NotChecked, "CS-GRPC-008")
	expect(t, r, grpccheck.StepGRPC, interop.NotChecked, "CS-GRPC-008")
}

func TestClosedPort(t *testing.T) {
	l := listen(t)
	address := l.Addr().String()
	_ = l.Close()
	r := check(t, grpccheck.Options{Address: address, Plaintext: true})
	expect(t, r, grpccheck.StepTCP, interop.Failed, "CS-GRPC-002")
	expect(t, r, grpccheck.StepGRPC, interop.NotChecked, "CS-GRPC-008")
}

func TestUntrustedCertificate(t *testing.T) {
	cert, _ := certificate(t, 365*24*time.Hour)
	r := check(t, grpccheck.Options{Address: serveGRPC(t, grpc.Creds(credentials.NewServerTLSFromCert(&cert)))})
	s := expect(t, r, grpccheck.StepTLS, interop.Failed, "CS-GRPC-003")
	if !strings.Contains(s.Fix, "--ca-cert") {
		t.Errorf("fix: %s", s.Fix)
	}
	expect(t, r, grpccheck.StepGRPC, interop.NotChecked, "CS-GRPC-008")
}

func TestTLSAgainstAPlaintextServerSaysSo(t *testing.T) {
	address := webServer(t, func(s *httptest.Server) { s.Start() })
	r := check(t, grpccheck.Options{Address: address})
	if s := expect(t, r, grpccheck.StepTLS, interop.Failed, "CS-GRPC-003"); !strings.Contains(s.Fix, "--plaintext") {
		t.Errorf("fix: %s (%s)", s.Fix, s.Detail)
	}
}

func TestCertificateThatExpiresSoonWarns(t *testing.T) {
	cert, ca := certificate(t, 48*time.Hour)
	address := serveGRPC(t, grpc.Creds(credentials.NewServerTLSFromCert(&cert)))
	r := check(t, grpccheck.Options{Address: address, TLS: executor.TLSFiles{CAFile: ca}})
	expect(t, r, grpccheck.StepTLS, interop.Warned, "CS-GRPC-006")
	if r.Verdict != grpccheck.Answers || r.Fails(checks.Failure) || !r.Fails(checks.Warning) {
		t.Errorf("%+v", r)
	}
}

func TestServerWithoutHTTP2(t *testing.T) {
	cert, ca := certificate(t, 365*24*time.Hour)
	address := webServer(t, func(s *httptest.Server) {
		s.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"http/1.1"}, MinVersion: tls.VersionTLS12}
		s.StartTLS()
	})
	r := check(t, grpccheck.Options{Address: address, TLS: executor.TLSFiles{CAFile: ca}})
	if r.Verdict == grpccheck.Answers {
		t.Fatalf("%+v", r)
	}
	// Go's server refuses the handshake when no protocol matches; others agree on none
	if step(t, r, grpccheck.StepTLS).Status != interop.Failed {
		expect(t, r, grpccheck.StepHTTP2, interop.Failed, "CS-GRPC-004")
	}
}

func TestPlainHTTP1ServerIsNotGRPC(t *testing.T) {
	address := webServer(t, func(s *httptest.Server) { s.Start() })
	r := check(t, grpccheck.Options{Address: address, Plaintext: true})
	expect(t, r, grpccheck.StepHTTP2, interop.Failed, "CS-GRPC-004")
	expect(t, r, grpccheck.StepGRPC, interop.NotChecked, "CS-GRPC-008")
}

// A gRPC library would call this 404 UNIMPLEMENTED and let it pass.
func TestHTTP2WebServerIsNotGRPC(t *testing.T) {
	cert, ca := certificate(t, 365*24*time.Hour)
	address := webServer(t, func(s *httptest.Server) {
		s.EnableHTTP2 = true
		s.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		s.StartTLS()
	})
	r := check(t, grpccheck.Options{Address: address, TLS: executor.TLSFiles{CAFile: ca}})
	expect(t, r, grpccheck.StepHTTP2, interop.Passed, "")
	if s := expect(t, r, grpccheck.StepGRPC, interop.Failed, "CS-GRPC-005"); !strings.Contains(s.Detail, "404") {
		t.Errorf("detail: %s", s.Detail)
	}
}

func TestSilentServerTimesOut(t *testing.T) {
	l := listen(t)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { _ = conn.Close() })
		}
	}()
	r := check(t, grpccheck.Options{Address: l.Addr().String(), Plaintext: true, Timeout: 500 * time.Millisecond})
	if s := expect(t, r, grpccheck.StepGRPC, interop.Failed, "CS-GRPC-005"); !strings.Contains(s.Detail, "no answer within") {
		t.Errorf("detail: %s", s.Detail)
	}
}

func TestBadAddressIsAnError(t *testing.T) {
	for _, address := range []string{"", "localhost", "http://localhost:80", "localhost:0", "localhost:x", ":50051", "user@host:1", "host:1/path"} {
		if _, err := grpccheck.Run(context.Background(), grpccheck.Options{Address: address}); err == nil {
			t.Errorf("%q was accepted", address)
		}
	}
}
