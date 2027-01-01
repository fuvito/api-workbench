package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCallsAreSavedAndRun(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	ws := &WorkspaceService{workspacePath: t.TempDir()}
	s := NewOverviewService(ws, nil)
	path := filepath.Join(ws.workspacePath, "agents", "a.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("schemaVersion: \"1\"\naddress: "+server.URL+"/mcp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	call := AgentCallIO{Protocol: "mcp", Name: "find", Input: `{"id": 12}`, Expect: "success"}
	if out := s.SaveAgentCalls(path, []AgentCallIO{call}); out.Error != "" || len(out.Calls) != 1 || out.Calls[0].Input != `{"id":12}` {
		t.Fatalf("%+v", out)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "id: 12\n") {
		t.Errorf("%s", data)
	}
	if out := s.RunAgentCalls(path, "", []AgentCallIO{call}); out.Error != "" || out.Report == nil {
		t.Errorf("%+v", out)
	}
	if out := s.RunAgentCalls(path, "", []AgentCallIO{{Protocol: "mcp", Name: "find", Input: "[1]"}}); !strings.Contains(out.Error, "not a JSON object") {
		t.Errorf("%+v", out)
	}
	if out := s.ListAgentOperations(path, "", "rest"); out.Error != "" || out.Report == nil || out.Report.Protocol != "rest" {
		t.Errorf("%+v", out)
	}
	if out := s.SaveAgentCalls(path, nil); out.Error != "" || len(out.Calls) != 0 {
		t.Errorf("removing all calls: %+v", out)
	}
	if out := s.LoadAgentCalls(filepath.Join(ws.workspacePath, "other.yaml")); out.Error == "" {
		t.Error("a file outside agents was read")
	}
}
