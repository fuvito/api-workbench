package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavedAgentsAreSavedRunAndCompared(t *testing.T) {
	ws := NewWorkspaceService()
	s := NewOverviewService(ws, NewConformanceService(ws, nil))
	if out := s.ListSavedAgents(); out.Workspace || out.Error != "" {
		t.Fatalf("%+v", out)
	}
	ws.workspacePath = t.TempDir()
	in := OverviewInput{
		Address: mcpTestServer(t), Token: "secret-token-value", ExpectMcp: true, AgentName: "Orders Agent",
		HeaderVars: []AgentHeaderIO{{Name: "Authorization", Env: "SAVED_AGENT_UNSET"}},
	}
	saved := s.SaveAgent(in)
	if saved.Error != "" || filepath.Base(saved.Path) != "orders-agent.yaml" {
		t.Fatalf("%+v", saved)
	}
	data, _ := os.ReadFile(saved.Path)
	if strings.Contains(string(data), "secret-token") || !strings.Contains(string(data), "env: SAVED_AGENT_UNSET") {
		t.Fatalf("%s", data)
	}
	if out := s.SaveAgent(in); !strings.Contains(out.Error, "already") {
		t.Errorf("another agent replaced the file: %+v", out)
	}
	if list := s.ListSavedAgents(); len(list.Agents) != 1 || list.Agents[0].Name != "Orders Agent" {
		t.Fatalf("%+v", list)
	}

	run := saved.Input
	if out := s.CheckOverview(run); !strings.Contains(out.Error, "SAVED_AGENT_UNSET is not set") {
		t.Fatalf("%+v", out)
	}
	run.Token = "secret-token-value"
	out := s.CheckOverview(run)
	if out.Error != "" || !out.Saved || out.Report.Compared {
		t.Fatalf("%+v", out)
	}
	if b := s.SaveAgentBaseline(); b.Error != "" || !strings.HasSuffix(b.Path, "orders-agent.baseline.yaml") {
		t.Fatalf("%+v", b)
	}
	if out = s.CheckOverview(run); !out.Report.Compared || len(out.Report.Changes) != 0 {
		t.Errorf("%+v", out.Report)
	}
	if list := s.ListSavedAgents(); len(list.Agents) != 1 {
		t.Errorf("the baseline is listed as an agent: %+v", list)
	}

	// another address is not compared with, nor recorded for, the saved agent
	run.Address = mcpTestServer(t)
	if out = s.CheckOverview(run); out.Saved || out.Report.Compared {
		t.Errorf("%+v", out)
	}
	if b := s.SaveAgentBaseline(); b.Error == "" {
		t.Error("a baseline was recorded for another address")
	}
	if got := s.LoadSavedAgent(filepath.Join(ws.workspacePath, "clrsig.yaml")); got.Error == "" {
		t.Error("a file outside agents/ was opened")
	}
}
