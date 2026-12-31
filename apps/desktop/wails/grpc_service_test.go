package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
)

func grpcTestService(t *testing.T) *GrpcService {
	t.Helper()
	ws := NewWorkspaceService()
	ws.workspacePath = ""
	return NewGrpcService(ws)
}

func grpcTestServer(t *testing.T) string {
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

const desktopProto = "syntax = \"proto3\";\npackage a.v1;\nmessage M {}\nservice S { rpc Do(M) returns (M); }\n"

func TestCheckGrpcAndExport(t *testing.T) {
	s := grpcTestService(t)
	if got := s.ExportGrpcReport("json"); got.Error == "" {
		t.Error("nothing to export yet")
	}
	out := s.CheckGrpc(GrpcInput{Address: grpcTestServer(t), Plaintext: true})
	if out.Error != "" || out.Report == nil || out.Report.Words != "answers as gRPC (contract not known)" || out.Report.Call != nil {
		t.Fatalf("%+v", out)
	}
	for format, says := range map[string]string{"json": `"verdict": "answers-grpc"`, "markdown": "# grpc check:"} {
		if got := s.ExportGrpcReport(format); !strings.Contains(got.Content, says) {
			t.Errorf("%s: %+v", format, got)
		}
	}
}

func TestCheckGrpcReadsOnlyChosenFiles(t *testing.T) {
	s := grpcTestService(t)
	path := filepath.Join(t.TempDir(), "a.proto")
	if err := os.WriteFile(path, []byte(desktopProto), 0o600); err != nil {
		t.Fatal(err)
	}
	in := GrpcInput{Address: grpcTestServer(t), Plaintext: true, Protos: []string{path}}
	if out := s.CheckGrpc(in); !strings.Contains(out.Error, "Browse") {
		t.Fatalf("a file nobody chose was read: %+v", out)
	}
	s.pick = func(string) ([]string, error) { return []string{path}, nil }
	s.PickGrpcFiles("proto")
	out := s.CheckGrpc(in)
	if out.Error != "" || out.Report.Contract == nil || out.Report.Contract.Services[0].Name != "a.v1.S" {
		t.Fatalf("%+v", out)
	}
}

func TestCheckGrpcRefusesWrongInput(t *testing.T) {
	s := grpcTestService(t)
	for name, in := range map[string]GrpcInput{
		"address":  {Address: "http://x"},
		"method":   {Address: "127.0.0.1:1", Method: "Do"},
		"data":     {Address: "127.0.0.1:1", Method: "a.S/Do", Data: "{"},
		"metadata": {Address: "127.0.0.1:1", Metadata: []GrpcMetadataIO{{"a", "1"}, {"A", "2"}}},
	} {
		if out := s.CheckGrpc(in); out.Error == "" {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestCancelGrpc(t *testing.T) {
	s := grpcTestService(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	done := make(chan GrpcOutput)
	// the port accepts and never answers
	go func() {
		done <- s.CheckGrpc(GrpcInput{Address: l.Addr().String(), Plaintext: true, TimeoutSeconds: 30})
	}()
	time.Sleep(200 * time.Millisecond)
	s.CancelGrpc()
	select {
	case out := <-done:
		if !strings.Contains(out.Error, "cancelled") {
			t.Errorf("%+v", out)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the check did not stop")
	}
}
