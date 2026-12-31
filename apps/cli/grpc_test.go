package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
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
	if code != 0 || !strings.Contains(out, "answers as gRPC (contract not checked)") || !strings.Contains(out, "Not covered:") {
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
	if err := json.Unmarshal(data, &report); err != nil || report.Verdict != "failed" || len(report.Steps) != 5 {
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
