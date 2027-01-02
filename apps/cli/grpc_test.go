package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/grpc"
)

func grpcAddress(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	return l.Addr().String()
}

func runGRPC(args ...string) (string, int) {
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(append([]string{"grpc"}, args...))
	err := root.Execute()
	var xe *exitError
	switch {
	case errors.As(err, &xe):
		return out.String(), xe.code
	case err != nil:
		return err.Error(), 2
	}
	return out.String(), 0
}

func TestGRPCCommandOnAServer(t *testing.T) {
	out, code := runGRPC(grpcAddress(t), "--plaintext")
	if code != 0 || !strings.Contains(out, "answers as gRPC (contract not known)") || !strings.Contains(out, "Not covered:") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

func TestGRPCCommandFailsOnAClosedPortAndWritesJSON(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	_ = l.Close()
	file := filepath.Join(t.TempDir(), "reports", "grpc.json")
	if out, code := runGRPC(address, "--plaintext", "--format", "json", "--output", file); code != 1 {
		t.Fatalf("exit %d: %s", code, out)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Verdict string
		Steps   []struct{ CheckID, Status string }
	}
	if err := json.Unmarshal(data, &report); err != nil || report.Verdict != "failed" || len(report.Steps) != 10 {
		t.Fatalf("%v: %s", err, data)
	}
}

func TestGRPCCommandRefusesAWrongCommandLine(t *testing.T) {
	for _, args := range [][]string{
		{"http://localhost:1"}, {"localhost:1", "--format", "html"}, {"localhost:1", "--fail-on", "note"},
		{"localhost:1", "--timeout", "0s"}, {"localhost:1", "--ca-cert", "no-such-file.pem"},
	} {
		if out, code := runGRPC(args...); code != 2 {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}

func TestGRPCCommandMarkdown(t *testing.T) {
	out, code := runGRPC(grpcAddress(t), "--plaintext", "--format", "markdown")
	if code != 0 || !strings.Contains(out, "| TCP connection | passed |") || !strings.Contains(out, "## Not covered") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

func TestGRPCCommandReadsAContract(t *testing.T) {
	proto := filepath.Join(t.TempDir(), "a.proto")
	source := "syntax = \"proto3\";\npackage a.v1;\nmessage M {}\nservice S { rpc Do(M) returns (stream M); }\n"
	if err := os.WriteFile(proto, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	// the server has no reflection, so the file is listed and nothing is compared
	out, code := runGRPC(grpcAddress(t), "--plaintext", "--proto", proto)
	if code != 0 || !strings.Contains(out, "contract read, not compared") || !strings.Contains(out, "Do(a.v1.M) returns stream a.v1.M") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if out, code := runGRPC("localhost:1", "--proto", "no-such.proto"); code != 2 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestGRPCCommandCallFlags(t *testing.T) {
	address := grpcAddress(t)
	// no contract and no reflection: the call is asked for and cannot be made
	out, code := runGRPC(address, "--plaintext", "--call", "a.v1.S/Do")
	if code != 1 || !strings.Contains(out, "CS-GRPC-015") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	t.Setenv("CLRSIG_TEST_TOKEN", "")
	for _, args := range [][]string{
		{"--data", "{}"}, {"--show-reply"}, {"--call", "Do"}, {"--call", "a.S/Do", "--data", "{"},
		{"--call", "a.S/Do", "--data", "no-such.json"}, {"--metadata", "novalue"},
		{"--metadata", "a=1", "--metadata", "A=2"}, {"--metadata-env", "authorization=CLRSIG_TEST_TOKEN"},
	} {
		if out, code := runGRPC(append([]string{address, "--plaintext"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}

func TestEveryInteropReportSaysItsScope(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	t.Setenv("SCOPE_TOKEN", "Bearer scope-secret-value")
	for _, args := range [][]string{
		{"rest", "check", server.URL},
		{"mcp", "check", server.URL},
		{"interop", server.URL},
		{"interop", server.URL, "-f", "markdown"},
	} {
		cmd := newRootCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append(args, "--header-env", "Authorization=SCOPE_TOKEN"))
		_ = cmd.Execute()
		got := out.String()
		if !strings.Contains(got, "sent with authorization") || strings.Contains(got, "scope-secret-value") {
			t.Errorf("%v: %s", args, got)
		}
	}
}

func TestASavedAgentWithoutABaselineSaysSo(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	file := filepath.Join(t.TempDir(), "a.yaml")
	if err := os.WriteFile(file, []byte("schemaVersion: 1\nname: a\naddress: "+server.URL+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"interop", "--agent", file})
	_ = cmd.Execute()
	if got := out.String(); !strings.Contains(got, "none is recorded for this saved agent") || !strings.Contains(got, "[note]") {
		t.Error(got)
	}
}
