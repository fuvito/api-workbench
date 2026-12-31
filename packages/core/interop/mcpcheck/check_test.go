package mcpcheck_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
)

// fake is a small MCP server, strict unless a fault is switched on.
type fake struct {
	legacy, sse, token, anyOrigin, noSignInHint, wrongErrors bool
	version                                                  string
	deleted                                                  atomic.Int32
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" && !f.anyOrigin {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if f.token && r.Header.Get("Authorization") != "Bearer secret-token-value" {
		if !f.noSignInHint {
			w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="https://example.test/.well-known/oauth-protected-resource"`)
		}
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodDelete {
		f.deleted.Add(1)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
	}
	body, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(body, &req)
	if req.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	reply := func(status int, key string, value any) {
		data, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, key: value})
		if f.sse {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(status)
			_, _ = fmt.Fprintf(w, ": hello\n\nevent: message\ndata: %s\n\n", data)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(data)
	}
	version := f.version
	if version == "" {
		version = "2025-11-25"
	}
	switch {
	case !f.legacy && req.Method == "server/discover" && r.Header.Get("Mcp-Method") == req.Method:
		reply(200, "result", map[string]any{"resultType": "complete", "supportedVersions": []string{"2026-07-28"},
			"_meta": map[string]any{"io.modelcontextprotocol/serverInfo": map[string]any{"name": "fake", "version": "2"}}})
	case f.legacy && req.Method == "initialize":
		w.Header().Set("Mcp-Session-Id", "session-abc")
		reply(200, "result", map[string]any{"protocolVersion": version, "serverInfo": map[string]any{"name": "old"}})
	case f.legacy && req.Method == "server/discover":
		reply(400, "error", map[string]any{"code": -32600, "message": "no session"})
	case f.wrongErrors:
		reply(200, "result", map[string]any{})
	default:
		// data may be any value: a real server sends the method name
		reply(404, "error", map[string]any{"code": -32601, "message": "method not found", "data": req.Method})
	}
}

func serve(t *testing.T, h http.Handler) string {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s.URL + "/mcp"
}

func check(t *testing.T, opts mcpcheck.Options) *interop.Report {
	t.Helper()
	if opts.Timeout == 0 {
		opts.Timeout = 3 * time.Second
	}
	r, err := mcpcheck.Run(context.Background(), opts)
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

func TestBothGenerationsAnswer(t *testing.T) {
	for name, f := range map[string]*fake{"new": {}, "new with events": {sse: true}, "old": {legacy: true}, "old with events": {legacy: true, sse: true}} {
		r := check(t, mcpcheck.Options{URL: serve(t, f)})
		if r.Verdict != mcpcheck.Answers || r.Fails(checks.Warning) && step(t, r, "TLS").Status == interop.Warned {
			t.Errorf("%s: %+v", name, r.Steps)
		}
		for _, n := range []string{"MCP", "Errors", "Origin"} {
			if s := step(t, r, n); s.Status != interop.Passed {
				t.Errorf("%s: %+v", name, s)
			}
		}
		want := "without a handshake; versions 2026-07-28; it calls itself fake 2"
		if f.legacy {
			want = "with the initialize handshake, version 2025-11-25; not 2026-07-28; it calls itself old"
			// the check opened one session and closed it; the foreign Origin was refused before one opened
			if f.deleted.Load() != 1 {
				t.Errorf("%s: %d sessions closed", name, f.deleted.Load())
			}
		}
		if got := step(t, r, "MCP").Detail; got != want {
			t.Errorf("%s: %q", name, got)
		}
		if step(t, r, "TLS").CheckID != "CS-MCP-007" || step(t, r, "Access").CheckID != "CS-MCP-012" {
			t.Errorf("%s: %+v", name, r.Steps)
		}
	}
}

func TestFaultsAreFound(t *testing.T) {
	for name, c := range map[string]struct {
		f         *fake
		step, id  string
		withToken bool
	}{
		"any origin":              {f: &fake{anyOrigin: true}, step: "Origin", id: "CS-MCP-015"},
		"unknown version":         {f: &fake{legacy: true, version: "1999-01-01"}, step: "MCP", id: "CS-MCP-009"},
		"wrong errors":            {f: &fake{wrongErrors: true}, step: "Errors", id: "CS-MCP-010"},
		"no credential":           {f: &fake{token: true}, step: "MCP", id: "CS-MCP-014"},
		"no sign-in hint":         {f: &fake{token: true, noSignInHint: true}, step: "Access", id: "CS-MCP-013"},
		"hint missing with token": {f: &fake{token: true, noSignInHint: true}, step: "Access", id: "CS-MCP-013", withToken: true},
	} {
		opts := mcpcheck.Options{URL: serve(t, c.f)}
		if c.withToken {
			opts.Headers = map[string]string{"Authorization": "Bearer secret-token-value"}
		}
		if got := step(t, check(t, opts), c.step); got.CheckID != c.id {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestACredentialIsUsedAndNeverWritten(t *testing.T) {
	url := serve(t, &fake{token: true})
	r := check(t, mcpcheck.Options{URL: url + "?key=query-secret-value", Headers: map[string]string{"Authorization": "Bearer secret-token-value"}})
	if r.Verdict != mcpcheck.Answers || step(t, r, "Access").Status != interop.Passed {
		t.Fatalf("%+v", r.Steps)
	}
	wrong := check(t, mcpcheck.Options{URL: url, Headers: map[string]string{"Authorization": "Bearer wrong-token-value"}})
	if wrong.Words != "refused access, so MCP could not be checked" {
		t.Errorf("%q %+v", wrong.Words, wrong.Steps)
	}
	for _, report := range []*interop.Report{r, wrong} {
		data, _ := json.Marshal(report)
		for _, secret := range []string{"secret-token-value", "wrong-token-value", "query-secret-value"} {
			if strings.Contains(string(data), secret) {
				t.Errorf("the report holds %s: %s", secret, data)
			}
		}
	}
}

func TestNotMCP(t *testing.T) {
	redirected := atomic.Bool{}
	elsewhere := serve(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { redirected.Store(true) }))
	for name, c := range map[string]struct {
		h        http.HandlerFunc
		id, says string
	}{
		"web server": {func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) }, "CS-MCP-004", "404"},
		"redirect": {func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, elsewhere, http.StatusTemporaryRedirect)
		}, "CS-MCP-004", "redirected"},
		"old transport": {func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "event: endpoint\ndata: /messages\n\n")
		}, "CS-MCP-005", "HTTP+SSE"},
		"silent": {func(_ http.ResponseWriter, r *http.Request) {
			_, _ = io.ReadAll(r.Body)
			<-r.Context().Done()
		}, "CS-MCP-004", "no answer within"},
	} {
		r := check(t, mcpcheck.Options{URL: serve(t, c.h), Timeout: time.Second})
		got := step(t, r, "MCP")
		if r.Verdict != mcpcheck.DoesNotAnswer || got.CheckID != c.id || !strings.Contains(got.Detail, c.says) {
			t.Errorf("%s: %+v", name, got)
		}
		if step(t, r, "Origin").Status != interop.NotChecked {
			t.Errorf("%s: a step that did not run is not marked", name)
		}
	}
	if redirected.Load() {
		t.Error("the redirect was followed")
	}
}

func TestReachFailures(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := l.Addr().String()
	_ = l.Close()
	self := httptest.NewTLSServer(&fake{})
	t.Cleanup(self.Close)
	for url, want := range map[string][2]string{
		"http://no-such-host.invalid/mcp": {"Host name", "CS-MCP-001"},
		"http://" + closed + "/mcp":       {"TCP connection", "CS-MCP-002"},
		self.URL + "/mcp":                 {"TLS", "CS-MCP-003"},
	} {
		if got := step(t, check(t, mcpcheck.Options{URL: url}), want[0]); got.CheckID != want[1] {
			t.Errorf("%s: %+v", url, got)
		}
	}
}

func TestWrongInputIsRefused(t *testing.T) {
	for _, opts := range []mcpcheck.Options{
		{URL: "localhost:80/mcp"}, {URL: "https://user:pw@example.com/mcp"},
		{URL: "http://127.0.0.1/mcp", Headers: map[string]string{"Origin": "x"}},
		{URL: "http://127.0.0.1/mcp", Headers: map[string]string{"X": "a\r\nb"}},
	} {
		if _, err := mcpcheck.Run(context.Background(), opts); err == nil {
			t.Errorf("%+v was accepted", opts)
		}
	}
}

func TestNewestVersionRefused(t *testing.T) {
	url := serve(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32022,"message":"Unsupported protocol version","data":{"supported":[]}}}`)
	}))
	if got := step(t, check(t, mcpcheck.Options{URL: url}), "MCP"); got.CheckID != "CS-MCP-008" {
		t.Errorf("%+v", got)
	}
}

// the handshake and certificate rules are shared with gRPC; this shows they report as MCP
func TestCertificateThatExpiresSoonWarns(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(48 * time.Hour),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, IsCA: true, BasicConstraintsValid: true,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	s := httptest.NewUnstartedServer(&fake{})
	s.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	s.StartTLS()
	t.Cleanup(s.Close)
	r := check(t, mcpcheck.Options{URL: s.URL + "/mcp", TLS: executor.TLSFiles{CAFile: ca}})
	if got := step(t, r, "TLS"); got.CheckID != "CS-MCP-006" || r.Verdict != mcpcheck.Answers {
		t.Errorf("%+v", r.Steps)
	}
}
