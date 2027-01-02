package overview_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
)

func mcpServer(t *testing.T, token string) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" && r.Header.Get("Authorization") != token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Origin") != "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(string(body), `"server/discover"`) {
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"supportedVersions":["2026-07-28"],"capabilities":{}}}`)
			if r.Header.Get("Authorization") != token {
				t.Error("unexpected header")
			}
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":3,"error":{"code":-32601,"message":"no"}}`)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

// grpcServer is a plaintext server with reflection; seen receives the authorization it was sent.
func grpcServer(t *testing.T, seen *string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
		md, _ := metadata.FromIncomingContext(stream.Context())
		*seen += strings.Join(md.Get("authorization"), "")
		return nil
	}))
	reflection.Register(s)
	go func() { _ = s.Serve(listener) }()
	t.Cleanup(s.Stop)
	return listener.Addr().String()
}

func run(t *testing.T, o overview.Options) *overview.Report {
	t.Helper()
	o.Timeout = 2 * time.Second
	r, err := overview.Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func results(r *overview.Report) string {
	var out []string
	for _, c := range r.Checks {
		out = append(out, c.Name+" "+c.Result)
	}
	return strings.Join(out, ", ")
}

func ids(r *overview.Report) string {
	var out []string
	for _, f := range r.Findings {
		out = append(out, f.CheckID)
	}
	return strings.Join(out, " ")
}

func TestASilentProtocolIsNotAFaultUnlessExpected(t *testing.T) {
	url := mcpServer(t, "")
	r := run(t, overview.Options{Address: url})
	if results(r) != "REST not-found, MCP answers, WebSocket not-found, gRPC not-found, A2A not-found" || r.Verdict == overview.Problems || strings.Contains(ids(r), "GRPC") {
		t.Errorf("%s: %s %s", results(r), r.Verdict, ids(r))
	}
	r = run(t, overview.Options{Address: url, Expect: []string{"grpc"}})
	if results(r) != "REST not-found, MCP answers, WebSocket not-found, gRPC missing, A2A not-found" || r.Verdict != overview.Problems || !strings.Contains(ids(r), "CS-INTEROP-001") {
		t.Errorf("%s: %s %s", results(r), r.Verdict, ids(r))
	}
}

func TestOnlyHostAndPortTriesGRPCWithTheHeaders(t *testing.T) {
	var seen string
	address := grpcServer(t, &seen)
	r := run(t, overview.Options{Address: "http://" + address, Headers: map[string]string{"Authorization": "Bearer secret-value"}})
	if results(r) != "REST not-found, MCP not-found, WebSocket not-found, gRPC answers, A2A not-found" || seen != "" {
		t.Errorf("a second protocol was sent the token: %s %q", results(r), seen)
	}
	r = run(t, overview.Options{Address: "http://" + address, Expect: []string{"grpc"}, Headers: map[string]string{"Authorization": "Bearer secret-value"}})
	if results(r) != "REST not-found, MCP not-found, WebSocket not-found, gRPC answers, A2A not-found" || r.Verdict == overview.Problems {
		t.Errorf("%s %s %s", results(r), r.Verdict, ids(r))
	}
}

func TestRefusedUnreachableAndSilent(t *testing.T) {
	r := run(t, overview.Options{Address: mcpServer(t, "Bearer right-token")})
	if r.Verdict != overview.CouldNotCheck || !r.Fails(checks.Failure) || len(r.Findings) != 0 {
		t.Errorf("%s %s %s", results(r), r.Verdict, ids(r))
	}

	closed := httptest.NewServer(http.NotFoundHandler())
	url := closed.URL
	closed.Close()
	r = run(t, overview.Options{Address: url})
	if results(r) != "MCP unreachable" || r.Verdict != overview.Problems || ids(r) != "CS-MCP-002" {
		t.Errorf("%s %s %s", results(r), r.Verdict, ids(r))
	}

	silent := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(silent.Close)
	r = run(t, overview.Options{Address: silent.URL})
	if r.Verdict != overview.Problems || ids(r) != "CS-INTEROP-002" {
		t.Errorf("%s %s %s", results(r), r.Verdict, ids(r))
	}
}

func TestReadinessRunsWhenASpecIsGiven(t *testing.T) {
	spec := []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    delete:\n      responses: {'200': {description: ok}}\n")
	r := run(t, overview.Options{Address: mcpServer(t, ""), Spec: spec, SpecFormat: "yaml", SpecName: "api.yaml"})
	last := r.Checks[len(r.Checks)-1]
	if last.Name != "Agent readiness" || len(last.Readiness) == 0 || last.Failures+last.Warnings == 0 {
		t.Fatalf("%+v", last)
	}
	md := r.Markdown()
	for _, want := range []string{"# Agent Interoperability: ", "| Agent readiness | spec read |", "\n## mcp check: ", "calling a tool, a method or an operation"} {
		if !strings.Contains(md, want) {
			t.Errorf("no %q in\n%s", want, md)
		}
	}
}

func TestWhatCannotBeTried(t *testing.T) {
	for _, o := range []overview.Options{
		{Address: "ftp://x"}, {Address: "https://u:p@x.test"}, {Address: "nonsense"},
		{Address: "x.test:1", Expect: []string{"mcp"}}, {Address: "x.test:1", Expect: []string{"a2a"}},
		{Address: "x.test:1", Spec: []byte("not a spec"), SpecFormat: "yaml"},
	} {
		if _, err := overview.Run(context.Background(), o); err == nil {
			t.Errorf("%+v was accepted", o)
		}
	}
}

func TestAnA2AAgentAndAHostThatRefusesEverythingElse(t *testing.T) {
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/agent-card.json" {
			_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"http://`+r.Host+`/a2a","protocolBinding":"JSONRPC"}]}`)
			return
		}
		if r.URL.Path == "/a2a" {
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"no"}}`)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(agent.Close)
	r := run(t, overview.Options{Address: agent.URL, Expect: []string{"a2a"}})
	if !strings.Contains(results(r), "A2A answers") || !strings.Contains(results(r), "MCP not-found") || !strings.Contains(ids(r), "CS-A2A-008") {
		t.Errorf("%s: %s", results(r), ids(r))
	}

	// an MCP server with a token in front of every path is not an A2A agent that refused
	mcp := mcpServer(t, "Bearer right-token")
	r = run(t, overview.Options{Address: mcp, Headers: map[string]string{"Authorization": "Bearer right-token"}})
	if !strings.Contains(results(r), "MCP answers") || !strings.Contains(results(r), "A2A not-found") || r.Verdict == overview.CouldNotCheck {
		t.Errorf("%s: %s %s", results(r), r.Verdict, ids(r))
	}
}

// careless is an MCP 2026-07-28 server that wants a bearer token and takes any.
func careless(t *testing.T) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(string(body), `"server/discover"`) {
			var asked struct{ ID json.RawMessage }
			_ = json.Unmarshal(body, &asked)
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"supportedVersions":["2026-07-28"],"capabilities":{}}}`, asked.ID)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":3,"error":{"code":-32601,"message":"no"}}`)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func TestAServerThatTakesAnyTokenIsSeenWithoutOne(t *testing.T) {
	r := run(t, overview.Options{Address: careless(t)})
	if !strings.Contains(results(r), "MCP could-not-check") || !strings.Contains(results(r), "gRPC") {
		t.Errorf("%s", results(r))
	}
	var mcp []string
	for _, s := range r.Checks[1].Report.Steps {
		mcp = append(mcp, s.CheckID)
	}
	if !strings.Contains(strings.Join(mcp, " "), "CS-SEC-001") {
		t.Errorf("the made-up token was not seen to be accepted: %v", mcp)
	}
	// refused or not, what was seen about who gets in belongs in the summary
	if !strings.Contains(ids(r), "CS-SEC-001") || r.Verdict != overview.Problems || r.Checks[1].Failures != 1 {
		t.Errorf("%s: %s %s %d", results(r), r.Verdict, ids(r), r.Checks[1].Failures)
	}
}

func TestACardWithNothingToSpeakCouldNotBeChecked(t *testing.T) {
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/agent-card.json" {
			_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"http://`+r.Host+`","protocolBinding":"GRPC"}]}`)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(agent.Close)
	for _, expect := range [][]string{nil, {"a2a"}} {
		r := run(t, overview.Options{Address: agent.URL, Expect: expect})
		if !strings.Contains(results(r), "A2A not-spoken") || r.Verdict == overview.NoProblem || !r.Fails(checks.Failure) || strings.Contains(ids(r), "CS-INTEROP-00") {
			t.Errorf("expect %v: %s: %s %s", expect, results(r), r.Verdict, ids(r))
		}
	}
}

func TestOverviewScopeAndAdviceAreTrue(t *testing.T) {
	locked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	t.Cleanup(locked.Close)
	report, err := overview.Run(context.Background(), overview.Options{Address: locked.URL, Expect: []string{overview.MCP}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.Scope, "MCP (access refused)") || strings.Contains(report.Scope, "none answered") {
		t.Errorf("scope: %s", report.Scope)
	}
	plain := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(plain.Close)
	address := strings.TrimPrefix(plain.URL, "http://")
	report, err = overview.Run(context.Background(), overview.Options{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) == 0 || !strings.Contains(report.Findings[0].Fix, "http://"+address) || strings.Contains(report.Findings[0].Fix, "--plaintext") {
		t.Errorf("findings: %+v", report.Findings)
	}
}
