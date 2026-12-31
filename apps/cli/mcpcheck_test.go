package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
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
