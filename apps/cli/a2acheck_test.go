package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func runA2ACheck(args ...string) (string, int) {
	cmd := a2aCheckCmd()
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

func TestA2ACheckCommand(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/.well-known/agent-card.json":
			_, _ = io.WriteString(w, `{"name":"a","description":"d","version":"1","capabilities":{},"defaultInputModes":["text/plain"],"defaultOutputModes":["text/plain"],
				"skills":[{"id":"s","name":"Find","description":"Finds."}],"supportedInterfaces":[{"url":"http://`+r.Host+`/a2a","protocolBinding":"JSONRPC","protocolVersion":"1.0"}]}`)
		case r.URL.Path == "/a2a":
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(string(body), "SendMessage") {
				_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"message":{"parts":[{"text":"hi there"}]}}}`)
				return
			}
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"Task not found"}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)

	out, code := runA2ACheck(s.URL)
	if code != 0 || !strings.HasPrefix(out, "A2A check: ") || !strings.Contains(out, "Find — Finds.") || strings.Contains(out, "hi there") {
		t.Errorf("exit %d:\n%s", code, out)
	}
	out, code = runA2ACheck(s.URL, "--send", "hello", "--show-reply")
	if code != 0 || !strings.Contains(out, "hi there") {
		t.Errorf("exit %d:\n%s", code, out)
	}
	for _, args := range [][]string{{"not-a-url"}, {s.URL, "--show-reply"}, {s.URL, "--send", ""}, {s.URL, "--format", "html"}} {
		if out, code := runA2ACheck(args...); code != 2 {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}
