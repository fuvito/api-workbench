package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mcpTestServer(t *testing.T) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		result, id := `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`, "1"
		if strings.Contains(string(body), `"tools/list"`) {
			result, id = `{"tools":[{"name":"get","description":"Echoes secret-token-value","inputSchema":{"type":"object"}}]}`, "100"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":`+id+`,"result":`+result+`}`)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func TestCheckMcpListsSavesAndCompares(t *testing.T) {
	ws := NewWorkspaceService()
	ws.workspacePath = ""
	s := NewMcpService(ws)
	if got := s.ExportMcpToolList(); got.Error == "" {
		t.Error("nothing to save yet")
	}
	in := McpInput{URL: mcpTestServer(t), Headers: []McpHeaderIO{{"Authorization", "Bearer secret-token-value"}}}
	out := s.CheckMcp(in)
	if out.Error != "" || !out.ToolListRead || len(out.Report.Offer.Tools) != 1 || out.Report.Call != nil {
		t.Fatalf("%+v", out)
	}
	list := s.ExportMcpToolList()
	if !strings.Contains(list.Content, `"schemaVersion": 1`) || strings.Contains(list.Content, "secret-token-value") {
		t.Fatalf("%+v", list)
	}
	if got := s.ExportMcpReport("markdown"); !strings.Contains(got.Content, "## Tools (1)") {
		t.Errorf("%+v", got)
	}

	path := filepath.Join(t.TempDir(), "tools.json")
	if err := os.WriteFile(path, []byte(list.Content), 0o600); err != nil {
		t.Fatal(err)
	}
	in.ExpectFile = path
	if got := s.CheckMcp(in); !strings.Contains(got.Error, "Browse") {
		t.Fatalf("a file nobody chose was read: %+v", got)
	}
	s.pick = func(string) ([]string, error) { return []string{path}, nil }
	s.PickMcpFiles("toollist")
	if got := s.CheckMcp(in); got.Error != "" || got.Report.Words != "answers as MCP (compared with the saved list)" {
		t.Fatalf("%+v", got)
	}
	for name, bad := range map[string]McpInput{
		"address":   {URL: "example.com"},
		"arguments": {URL: in.URL, Tool: "get", Arguments: "[1]"},
		"twice":     {URL: in.URL, Headers: []McpHeaderIO{{"a", "1"}, {"A", "2"}}},
	} {
		if got := s.CheckMcp(bad); got.Error == "" {
			t.Errorf("%s was accepted", name)
		}
	}
}
