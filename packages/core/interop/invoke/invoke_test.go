package invoke_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/invoke"
)

func summary(r *interop.Report) string {
	var out []string
	for _, c := range r.Calls {
		line := c.Protocol + " " + string(c.Status)
		for _, s := range c.Steps {
			if s.CheckID != "" {
				line += " " + s.CheckID
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "; ")
}

func run(t *testing.T, address string, calls ...agentfile.Call) *interop.Report {
	t.Helper()
	r, err := invoke.Run(context.Background(), invoke.Options{Address: address, Calls: calls, Timeout: 2 * time.Second, Headers: map[string]string{"Authorization": "Bearer secret-token-value"}})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(r)
	if strings.Contains(string(data), "secret-token-value") {
		t.Errorf("the token is written: %s", data)
	}
	return r
}

func TestRESTCalls(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/openapi.json":
			_, _ = io.WriteString(w, `{"openapi":"3.0.3","info":{"title":"t","version":"1"},"servers":[{"url":"https://elsewhere.invalid/api"}],"paths":{
				"/orders/{id}":{"get":{"parameters":[{"name":"id","in":"path","required":true,"schema":{"type":"string"}},{"name":"limit","in":"query","schema":{"type":"integer"}}],
					"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"object","properties":{"total":{"type":"number"}}}}}}}}},
				"/orders":{"post":{"requestBody":{"content":{"application/json":{"schema":{"type":"object","required":["item"],"properties":{"item":{"type":"string"}}}}}},"responses":{"201":{"description":"made"}}}}}}`)
		case strings.HasPrefix(r.URL.Path, "/api/orders/"):
			mu.Lock()
			seen = append(seen, r.Method+" "+r.URL.RequestURI())
			mu.Unlock()
			_, _ = io.WriteString(w, `{"total":"ten","state":"shipped `+r.Header.Get("Authorization")+`"}`)
		case r.URL.Path == "/api/orders":
			mu.Lock()
			seen = append(seen, r.Method+" "+string(body))
			mu.Unlock()
			if !strings.Contains(string(body), `"item":"`) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"item is required"}`)
				return
			}
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(s.Close)
	r := run(t, s.URL+"/api",
		agentfile.Call{Protocol: "rest", Operation: "GET /orders/{id}", Input: map[string]any{"id": "a b", "limit": 5}, Contains: "shipped"},
		agentfile.Call{Protocol: "rest", Operation: "POST /orders", Input: map[string]any{"item": "x"}, ChangesData: true},
		agentfile.Call{Protocol: "rest", Operation: "POST /orders", Input: map[string]any{"item": "x"}, ChangesData: true, WrongInput: true},
		agentfile.Call{Protocol: "rest", Operation: "GET /missing", Expect: "refused"},
	)
	want := "rest failed CS-CALL-002 CS-CALL-004; rest passed CS-CALL-006; rest passed; rest passed"
	if got := summary(r); got != want {
		t.Errorf("%s\n%+v", got, r.Steps)
	}
	all := strings.Join(seen, "; ")
	if want := `GET /api/orders/a%20b?limit=5; GET /api/orders/a%20b?limit=not-a-integer; POST {"item":"x"}; POST {"item":"x"}; POST {}`; all != want {
		t.Errorf("%s", all)
	}
	if _, err := invoke.Run(context.Background(), invoke.Options{Address: s.URL, Calls: []agentfile.Call{{Protocol: "rest", Operation: "DELETE /orders/{id}"}}}); err == nil {
		t.Error("a call that changes data ran unmarked")
	}
}

func TestGRPCCalls(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	healthpb.RegisterHealthServer(s, health.NewServer())
	reflection.Register(s)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	call := func(service, expect, contains string) agentfile.Call {
		return agentfile.Call{Protocol: "grpc", Operation: "grpc.health.v1.Health/Check", Input: map[string]any{"service": service}, Expect: expect, Contains: contains}
	}
	r := run(t, "http://"+l.Addr().String()+"/x", call("", "", "SERVING"), call("nope", "refused", ""), call("nope", "", ""), call("", "refused", ""))
	want := "grpc passed CS-CALL-006; grpc passed; grpc failed CS-CALL-001; grpc failed CS-CALL-001"
	if got := summary(r); got != want {
		t.Errorf("%s\n%+v", got, r.Steps)
	}
}

func TestA2AMessages(t *testing.T) {
	polls := 0
	var base string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"`+base+`/rpc","protocolBinding":"JSONRPC","protocolVersion":"1.0"}]}`)
			return
		}
		var m struct {
			Method string `json:"method"`
			Params struct {
				ID      string `json:"id"`
				Message struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"message"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		reply := func(body string) { _, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,`+body+`}`) }
		switch {
		case m.Method == "GetTask" && m.Params.ID == "slow":
			polls++
			reply(`"result":{"id":"slow","status":{"state":"TASK_STATE_COMPLETED"}}`)
		case m.Method == "GetTask":
			reply(`"error":{"code":-32001,"message":"task not found"}`)
		case m.Params.Message.Parts[0].Text == "work":
			reply(`"result":{"task":{"id":"slow","status":{"state":"TASK_STATE_WORKING"}}}`)
		default:
			reply(`"result":{"message":{"parts":[{"text":"hello there"}]}}`)
		}
	}))
	t.Cleanup(s.Close)
	base = s.URL
	say := func(text, contains string) agentfile.Call {
		return agentfile.Call{Protocol: "a2a", Input: map[string]any{"text": text}, Contains: contains}
	}
	r := run(t, base, say("hi", "hello"), say("work", ""), say("hi", "bye"))
	want := "a2a passed CS-CALL-006; a2a passed CS-CALL-006; a2a failed CS-CALL-003 CS-CALL-006"
	if got := summary(r); got != want || polls == 0 {
		t.Errorf("%s (polls %d)\n%+v", got, polls, r.Steps)
	}
}

func TestACallThatCannotBeMadeSaysWhy(t *testing.T) {
	r := run(t, "http://127.0.0.1:1/x", agentfile.Call{Protocol: "mcp", Tool: "find"})
	if got := summary(r); got != "mcp failed CS-CALL-001" || !strings.Contains(r.Calls[0].Steps[0].Detail, "not called") {
		t.Errorf("%s %+v", got, r.Calls)
	}
}

func TestACheckThatCouldNotBeMadeIsNotAPass(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"total":1}`) }))
	t.Cleanup(s.Close)
	r := run(t, s.URL, agentfile.Call{Protocol: "rest", Operation: "GET /orders", Again: true, Same: "order_id"})
	if r.Calls[0].Status != interop.NotChecked || !r.Fails(checks.Failure) || !strings.Contains(r.Words, "0 passed, 0 with warnings, 0 failed, 1 not checked") {
		t.Errorf("%s: %s", summary(r), r.Words)
	}
}

func TestAServerThatBreaksHasNotRefused(t *testing.T) {
	mcp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		w.Header().Set("Content-Type", "application/json")
		reply := func(body string) { _, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,%s}`, m.ID, body) }
		switch m.Method {
		case "server/discover":
			reply(`"result":{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`)
		case "tools/list":
			reply(`"result":{"tools":[{"name":"find","inputSchema":{"type":"object"}}]}`)
		case "tools/call":
			w.WriteHeader(http.StatusInternalServerError)
			reply(`"error":{"code":-32603,"message":"internal error"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			reply(`"error":{"code":-32601,"message":"no"}`)
		}
	}))
	t.Cleanup(mcp.Close)
	r := run(t, mcp.URL, agentfile.Call{Protocol: "mcp", Tool: "find", Expect: "refused"})
	if r.Calls[0].Status != interop.Failed {
		t.Errorf("mcp: %s %+v", summary(r), r.Calls[0].Steps)
	}
}

func TestA2ARepliesAreJudgedWholeAndFaultsAreNotRefusals(t *testing.T) {
	var base string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"`+base+`/rpc","protocolBinding":"JSONRPC","protocolVersion":"1.0"}]}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		reply := func(text string) { _, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,`+text+`}`) }
		switch {
		case strings.Contains(string(body), `"GetTask"`):
			reply(`"error":{"code":-32001,"message":"task not found"}`)
		case strings.Contains(string(body), `"crash"`):
			reply(`"error":{"code":-32603,"message":"internal error"}`)
		default:
			reply(`"result":{"message":{"parts":[{"text":"` + strings.Repeat("a ", 3000) + `the-needle"}]}}`)
		}
	}))
	t.Cleanup(s.Close)
	base = s.URL
	r := run(t, base,
		agentfile.Call{Protocol: "a2a", Input: map[string]any{"text": "long"}, Contains: "the-needle"},
		agentfile.Call{Protocol: "a2a", Input: map[string]any{"text": "crash"}, Expect: "refused"})
	if r.Calls[0].Status != interop.Passed || r.Calls[1].Status != interop.Failed {
		t.Errorf("%s", summary(r))
	}
}
