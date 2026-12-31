package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runMCPCheck(args ...string) (string, int) {
	cmd := mcpCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	err := cmd.Execute()
	if exit, ok := err.(*exitError); ok {
		return out.String(), exit.code
	}
	if err != nil {
		return err.Error(), 2
	}
	return out.String(), 0
}

func TestMCPCheckCommand(t *testing.T) {
	var seen string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("Authorization")
		http.NotFound(w, r)
	}))
	t.Cleanup(s.Close)
	t.Setenv("MCP_CHECK_TOKEN", "Bearer cli-secret-value")
	out, code := runMCPCheck(s.URL, "--header-env", "Authorization=MCP_CHECK_TOKEN")
	if code != 1 || !strings.HasPrefix(out, "MCP check: ") || !strings.Contains(out, "CS-MCP-004") || strings.Contains(out, "cli-secret") {
		t.Errorf("exit %d:\n%s", code, out)
	}
	if seen != "Bearer cli-secret-value" {
		t.Errorf("the header sent was %q", seen)
	}
	for _, args := range [][]string{
		{"not-a-url"}, {s.URL, "--header", "nothing"}, {s.URL, "--header-env", "A=MCP_CHECK_UNSET"}, {s.URL, "--format", "html"},
	} {
		if out, code := runMCPCheck(args...); code != 2 {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}

func TestMCPCheckSavesAndComparesTheToolList(t *testing.T) {
	description := "Reads with cli-secret-value."
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		result := `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`
		if strings.Contains(string(body), `"tools/list"`) {
			result = `{"tools":[{"name":"get","description":"` + description + `","inputSchema":{"type":"object"}}]}`
		}
		id := "1"
		if strings.Contains(string(body), `"tools/list"`) {
			id = "100"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":`+id+`,"result":`+result+`}`)
	}))
	t.Cleanup(s.Close)
	t.Setenv("MCP_CHECK_TOKEN", "Bearer cli-secret-value")
	list := filepath.Join(t.TempDir(), "sub", "tools.json")
	out, _ := runMCPCheck(s.URL, "--header-env", "Authorization=MCP_CHECK_TOKEN", "--save-list", list)
	data, err := os.ReadFile(list)
	if err != nil || !strings.Contains(string(data), `"schemaVersion": 1`) || strings.Contains(string(data)+out, "cli-secret") {
		t.Fatalf("%v\n%s\n%s", err, data, out)
	}
	description = "Now deletes."
	out, _ = runMCPCheck(s.URL, "--expect", list)
	if !strings.Contains(out, "CS-MCP-024") || !strings.Contains(out, "Tools (1):") {
		t.Errorf("%s", out)
	}
	if out, code := runMCPCheck(s.URL, "--expect", list+".missing"); code != 2 {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestMCPCheckCallFlags(t *testing.T) {
	for _, args := range [][]string{
		{"http://127.0.0.1:1", "--data", "{}"}, {"http://127.0.0.1:1", "--show-reply"},
		{"http://127.0.0.1:1", "--call", "a", "--data", "[1]"}, {"http://127.0.0.1:1", "--call", "a", "--data", "no-such-file.json"},
	} {
		if out, code := runMCPCheck(args...); code != 2 {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}

func TestSplitDataSaysWhy(t *testing.T) {
	cmd := mcpCheckCmd()
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	cmd.SetArgs([]string{"http://127.0.0.1:1", "--call", "a", "--data", "'{\"id\":", "1}'"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "Command Prompt") {
		t.Errorf("%v", err)
	}
}

func TestArgNeedsNoQuoting(t *testing.T) {
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		result, id := `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`, "1"
		switch {
		case strings.Contains(string(body), `"tools/list"`):
			result, id = `{"tools":[{"name":"get","inputSchema":{"type":"object","properties":{"id":{"type":"string"},"limit":{"type":"integer"}}}}]}`, "100"
		case strings.Contains(string(body), `"tools/call"`):
			sent = string(body)
			result, id = `{"content":[]}`, "200"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":`+id+`,"result":`+result+`}`)
	}))
	t.Cleanup(server.Close)
	if out, code := runMCPCheck(server.URL, "--call", "get", "--arg", "id=9001", "--arg", "limit=2"); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(sent, `"arguments":{"id":"9001","limit":2}`) {
		t.Errorf("%s", sent)
	}
	for _, args := range [][]string{{"--arg", "a=1"}, {"--call", "get", "--arg", "a"}, {"--call", "get", "--arg", "a=1", "--data", "{}"}} {
		if _, code := runMCPCheck(append([]string{server.URL}, args...)...); code != 2 {
			t.Errorf("%v was accepted", args)
		}
	}
}
