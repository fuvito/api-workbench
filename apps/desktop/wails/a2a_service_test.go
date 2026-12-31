package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestA2aServiceSendsOnlyWhenAskedAndExports(t *testing.T) {
	sent := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/agent-card.json":
			_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"http://`+r.Host+`/a2a","protocolBinding":"JSONRPC","protocolVersion":"1.0"}]}`)
		case "/a2a":
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(string(body), "SendMessage") {
				sent++
				_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"message":{"parts":[{"text":"hi there"}]}}}`)
				return
			}
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"no"}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	svc := NewA2aService(NewWorkspaceService())

	if out := svc.ExportA2aReport("markdown"); out.Error == "" {
		t.Error("a report was exported before a check")
	}
	out := svc.CheckA2a(A2aInput{Address: s.URL, ShowReply: true})
	if out.Error != "" || out.Report.Verdict != "answers-a2a" || sent != 0 {
		t.Fatalf("%q %d %+v", out.Error, sent, out.Report)
	}
	out = svc.CheckA2a(A2aInput{Address: s.URL, Message: "hello", ShowReply: true})
	if out.Error != "" || sent != 1 || !strings.Contains(out.Report.Call.Reply, "hi there") {
		t.Fatalf("%q %d %+v", out.Error, sent, out.Report)
	}
	if md := svc.ExportA2aReport("markdown"); !strings.Contains(md.Content, "**Versions:** 1.0") {
		t.Errorf("%+v", md)
	}
	if out := svc.CheckA2a(A2aInput{Address: s.URL, CAFile: "C:/elsewhere/ca.pem"}); !strings.Contains(out.Error, "Browse") {
		t.Errorf("a file that was not chosen was read: %+v", out)
	}
}
