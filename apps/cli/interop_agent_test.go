package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInteropRunsASavedAgentAndSaysWhatChanged(t *testing.T) {
	tools := `{"name":"find","inputSchema":{"type":"object"},"description":"Finds."},{"name":"list","inputSchema":{"type":"object"},"description":"Lists."}`
	var seen string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		if h := r.Header.Get("Authorization"); h != "" {
			seen = h
		}
		body, _ := io.ReadAll(r.Body)
		result := `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`
		if strings.Contains(string(body), `"tools/list"`) {
			result = `{"tools":[` + tools + `]}`
		}
		w.Header().Set("Content-Type", "application/json")
		var req struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.Unmarshal(body, &req)
		_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result)
	}))
	t.Cleanup(s.Close)
	file := filepath.Join(t.TempDir(), "orders.yaml")
	if err := os.WriteFile(file, []byte("schemaVersion: \"1\"\naddress: "+s.URL+"/mcp\nexpect: [mcp]\nheaders:\n  - name: Authorization\n    env: AGENT_TEST_TOKEN\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, int) {
		cmd := interopCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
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

	if out, code := run("--agent", file); code != 2 || !strings.Contains(out, "AGENT_TEST_TOKEN is not set") {
		t.Errorf("%d %s", code, out)
	}
	t.Setenv("AGENT_TEST_TOKEN", "Bearer saved-secret-value")
	out, code := run("--agent", file, "--write-baseline")
	recorded, err := os.ReadFile(strings.TrimSuffix(file, ".yaml") + ".baseline.yaml")
	if code != 0 || err != nil || seen != "Bearer saved-secret-value" || strings.Contains(out+string(recorded), "saved-secret") {
		t.Fatalf("%d %v %q\n%s\n%s", code, err, seen, out, recorded)
	}
	if out, _ := run("--agent", file); !strings.Contains(out, "Changes since the baseline:\n  none") {
		t.Errorf("%s", out)
	}
	tools = `{"name":"find","inputSchema":{"type":"object"},"description":"Finds."}`
	if out, code := run("--agent", file); code != 1 || !strings.Contains(out, "tool list is gone  (CS-INTEROP-005)") {
		t.Errorf("%d %s", code, out)
	}
	for _, args := range [][]string{{"--agent", file, "--spec", "x"}, {"--agent", file, "x.test:1"}, {"x.test:1", "--write-baseline"}, {}} {
		if out, code := run(args...); code != 2 {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
}

func TestInteropRunsAPlainAddress(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(s.Close)
	cmd := interopCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{s.URL, "--header", "X-Test=1"})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	err := cmd.Execute()
	if exit, ok := err.(*exitError); !ok || exit.code != 1 || !strings.Contains(out.String(), "Agent Interoperability: "+s.URL) || !strings.Contains(out.String(), "CS-INTEROP-002") {
		t.Errorf("%v\n%s", err, out.String())
	}
}
