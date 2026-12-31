package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckOverviewPutsTheChecksTogether(t *testing.T) {
	ws := NewWorkspaceService()
	ws.workspacePath = t.TempDir()
	s := NewOverviewService(ws, NewConformanceService(ws, nil))
	if got := s.ExportOverviewReport("markdown"); got.Error == "" {
		t.Error("there is nothing to export yet")
	}
	spec := filepath.Join(ws.workspacePath, "api.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    delete:\n      responses: {'200': {description: ok}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := s.CheckOverview(OverviewInput{Address: mcpTestServer(t), Token: "secret-token-value", Spec: spec, ExpectMcp: true})
	if out.Error != "" || out.Report.Checks[0].ResultText != "answers" || out.Report.Checks[len(out.Report.Checks)-1].Name != "Agent readiness" {
		t.Fatalf("%+v", out)
	}
	for _, format := range []string{"markdown", "json"} {
		got := s.ExportOverviewReport(format)
		if got.Error != "" || !strings.Contains(got.Content, "Agent") || strings.Contains(got.Content, "secret-token-value") {
			t.Errorf("%s: %+v", format, got)
		}
	}
	outside := filepath.Join(t.TempDir(), "x.pem")
	for name, bad := range map[string]OverviewInput{
		"file nobody chose": {Address: "x.test:1", CAFile: outside},
		"spec outside":      {Address: "x.test:1", Spec: outside},
		"mcp of host:port":  {Address: "x.test:1", ExpectMcp: true},
	} {
		if got := s.CheckOverview(bad); got.Error == "" {
			t.Errorf("%s was accepted", name)
		}
	}
}
