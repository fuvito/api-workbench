package invoke_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
)

// shop books an order for every request, unless it knows the request's key or is told to fail.
type shop struct {
	mu     sync.Mutex
	booked map[string]int
	orders int
}

func (s *shop) book(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n, ok := s.booked[key]; ok && key != "" {
		return n
	}
	s.orders++
	s.booked[key] = s.orders
	return s.orders
}

func TestSendAgain(t *testing.T) {
	s := &shop{booked: map[string]int{}}
	once := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/careful":
			_, _ = fmt.Fprintf(w, `{"order_id":%d}`, s.book(r.Header.Get("Idempotency-Key")))
		case "/careless":
			_, _ = fmt.Fprintf(w, `{"data":{"order_id":%d}}`, s.book(""))
		case "/once":
			if once {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			once = true
		case "/refuses":
			if s.book("refuses:"+r.Header.Get("Idempotency-Key")) != s.orders {
				w.WriteHeader(http.StatusConflict)
				return
			}
			s.book("")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	post := func(path, same string, key bool) agentfile.Call {
		return agentfile.Call{Protocol: "rest", Operation: "POST " + path, ChangesData: true, Again: true, Same: same, IdempotencyKey: key}
	}
	r := run(t, server.URL,
		post("/careful", "order_id", true),
		post("/careful", "order_id", false),
		post("/careless", "order_id", true),
		post("/careless", "", false),
		post("/careless", "nothing", false),
		post("/once", "", false),
		post("/refuses", "", true),
	)
	want := "rest passed CS-CALL-006; rest failed CS-LIFE-008 CS-CALL-006; rest failed CS-LIFE-008 CS-CALL-006; " +
		"rest passed CS-LIFE-009 CS-CALL-006; rest not-checked CS-LIFE-009 CS-CALL-006; rest failed CS-LIFE-007 CS-CALL-006; rest passed CS-CALL-006"
	if got := summary(r); got != want {
		t.Errorf("%s\n%+v", got, r.Steps)
	}
}

func TestSendAgainOverMCPAndA2A(t *testing.T) {
	var mu sync.Mutex
	var sent []string
	var base string
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"name":"a","supportedInterfaces":[{"url":"`+base+`/rpc","protocolBinding":"JSONRPC","protocolVersion":"1.0"}]}`)
			return
		}
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Message struct {
					MessageID string `json:"messageId"`
				} `json:"message"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		mu.Lock()
		defer mu.Unlock()
		reply := func(body string) { _, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,%s}`, m.ID, body) }
		switch m.Method {
		case "server/discover":
			w.Header().Set("Content-Type", "application/json")
			reply(`"result":{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`)
		case "tools/list":
			w.Header().Set("Content-Type", "application/json")
			reply(`"result":{"tools":[{"name":"book","inputSchema":{"type":"object"}}]}`)
		case "tools/call":
			count++
			w.Header().Set("Content-Type", "application/json")
			reply(fmt.Sprintf(`"result":{"content":[{"type":"text","text":"{\"order_id\":%d}"}]}`, count))
		case "SendMessage":
			sent = append(sent, m.Params.Message.MessageID+" "+r.Header.Get("Idempotency-Key"))
			reply(`"result":{"message":{"parts":[{"data":{"order_id":7}}]}}`)
		default:
			reply(`"error":{"code":-32001,"message":"task not found"}`)
		}
	}))
	t.Cleanup(server.Close)
	base = server.URL
	again := agentfile.Call{Protocol: "mcp", Tool: "book", Again: true, Same: "order_id"}
	if got := summary(run(t, base+"/rpc", again)); got != "mcp failed CS-LIFE-008 CS-CALL-006" {
		t.Error(got)
	}
	message := agentfile.Call{Protocol: "a2a", Input: map[string]any{"text": "book"}, Again: true, Same: "order_id", IdempotencyKey: true}
	if got := summary(run(t, base, message)); got != "a2a passed CS-CALL-006" {
		t.Error(got)
	}
	if len(sent) != 2 || sent[0] != sent[1] {
		t.Errorf("a retry is the same message: %q", sent)
	}
}

func TestSendAgainOverGRPC(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	healthpb.RegisterHealthServer(s, health.NewServer())
	reflection.Register(s)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	r := run(t, "http://"+l.Addr().String(), agentfile.Call{Protocol: "grpc", Operation: "grpc.health.v1.Health/Check", Again: true, Same: "status", IdempotencyKey: true})
	if got := summary(r); got != "grpc passed CS-CALL-006" {
		t.Errorf("%s\n%+v", got, r.Steps)
	}
}

func TestSendAgainNeedsACallThatSucceeds(t *testing.T) {
	for name, c := range map[string]agentfile.Call{
		"refused":    {Protocol: "mcp", Tool: "x", Expect: "refused", Again: true},
		"same alone": {Protocol: "mcp", Tool: "x", Same: "id"},
		"key alone":  {Protocol: "mcp", Tool: "x", IdempotencyKey: true},
	} {
		if err := agentfile.ValidateCalls([]agentfile.Call{c}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
