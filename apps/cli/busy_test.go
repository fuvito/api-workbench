package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func withBusy(t *testing.T, terminal bool) *bytes.Buffer {
	t.Helper()
	out := &bytes.Buffer{}
	oldOut, oldTerm, oldDelay, oldTick := busyOut, busyTerminal, busyDelay, busyTick
	busyOut, busyTerminal, busyDelay, busyTick = out, func() bool { return terminal }, time.Millisecond, time.Millisecond
	t.Cleanup(func() { busyOut, busyTerminal, busyDelay, busyTick = oldOut, oldTerm, oldDelay, oldTick })
	return out
}

func TestBusyShowsWhatIsRunningAndClearsIt(t *testing.T) {
	out := withBusy(t, true)
	b := startBusy("clrsig conform")
	b.set("3 of 12 operations")
	if inner := startBusy("reading the spec"); inner != nil {
		t.Error("a second line would draw over the first")
	}
	time.Sleep(50 * time.Millisecond)
	b.stop()
	text := out.String()
	if !strings.Contains(text, "clrsig conform: 3 of 12 operations  0s") {
		t.Errorf("%q", text)
	}
	if last := strings.Split(strings.TrimSuffix(text, "\r"), "\r"); strings.TrimSpace(last[len(last)-1]) != "" {
		t.Errorf("the line was left on screen: %q", text)
	}
}

func TestBusyIsSilentAwayFromATerminalAndForShortWaits(t *testing.T) {
	out := withBusy(t, false)
	b := startBusy("x")
	b.set("y")
	b.stop()
	busyTerminal = func() bool { return true }
	busyDelay = time.Hour
	startBusy("x").stop()
	if out.Len() != 0 {
		t.Errorf("%q", out.String())
	}
}

func TestBusyLineFitsOneRow(t *testing.T) {
	if line := busyLine('|', strings.Repeat("é", 200), 75*time.Second); len([]rune(line)) != busyWidth || !strings.HasSuffix(line, "...  75s") {
		t.Errorf("%q", line)
	}
}

func TestAgentChecksSayWhatTheyWaitFor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	}))
	t.Cleanup(server.Close)
	address := strings.TrimPrefix(server.URL, "http://")
	for name, c := range map[string]struct {
		run  func() (string, int)
		want string
	}{
		"mcp check": {func() (string, int) { return runMCPCheck(server.URL, "--timeout", "100ms") },
			"clrsig mcp check: asking how it speaks MCP (each step up to 100ms)"},
		"grpc": {func() (string, int) { return runGRPC(address, "--plaintext", "--timeout", "100ms") },
			"clrsig grpc: asking whether it speaks gRPC (each step up to 100ms)"},
	} {
		line := withBusy(t, true)
		report, _ := c.run()
		if !strings.Contains(line.String(), c.want) {
			t.Errorf("%s: %q", name, line.String())
		}
		if strings.Contains(report, "each step up to") {
			t.Errorf("%s: the waiting line is in the report: %s", name, report)
		}
	}
}

func TestMCPServerRefusesAnUnknownSubcommand(t *testing.T) {
	root := newRootCmd()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"mcp", "chek", "http://127.0.0.1:1"})
	if err := root.Execute(); err == nil {
		t.Error("a mistyped subcommand started the server")
	}
}
