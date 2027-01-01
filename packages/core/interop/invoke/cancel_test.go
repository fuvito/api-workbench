package invoke_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
)

// The message says how its task behaves.
func TestCancel(t *testing.T) {
	var mu sync.Mutex
	var base, kind, state string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				Configuration struct {
					ReturnImmediately bool `json:"returnImmediately"`
				} `json:"configuration"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		mu.Lock()
		defer mu.Unlock()
		reply := func(body string) { _, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,`+body+`}`) }
		task := func(s string) { reply(fmt.Sprintf(`"result":{"id":"t","status":{"state":"TASK_STATE_%s"}}`, s)) }
		failed := func(code int) { reply(fmt.Sprintf(`"error":{"code":%d,"message":"no"}`, code)) }
		switch {
		case m.Method == "SendMessage":
			kind, state = m.Params.Message.Parts[0].Text, "WORKING"
			if kind == "quick" || kind == "quick-careless" || !m.Params.Configuration.ReturnImmediately {
				state = "COMPLETED"
			}
			reply(`"result":{"task":{"id":"t","status":{"state":"TASK_STATE_` + state + `"}}}`)
		case m.Method == "GetTask" && m.Params.ID == "t":
			task(state)
		case m.Method == "CancelTask" && m.Params.ID == "t":
			switch {
			case kind == "good":
				state = "CANCELED"
				task(state)
			case kind == "lies":
				state = "COMPLETED"
				task("CANCELED")
			case kind == "quick-careless":
				task("CANCELED")
			case kind == "deaf":
				failed(-32601)
			default:
				failed(-32002)
			}
		default:
			failed(-32001)
		}
	}))
	t.Cleanup(server.Close)
	base = server.URL
	say := func(text string) agentfile.Call {
		return agentfile.Call{Protocol: "a2a", Input: map[string]any{"text": text}, Cancel: true}
	}
	r := run(t, base, say("good"), say("lies"), say("deaf"), say("stubborn"), say("quick"), say("quick-careless"))
	want := "a2a passed; a2a failed CS-LIFE-011; a2a warning CS-LIFE-010; a2a passed; a2a passed CS-LIFE-013; a2a warning CS-LIFE-013 CS-LIFE-012"
	if got := summary(r); got != want {
		t.Errorf("%s\n%+v", got, r.Steps)
	}
	if err := agentfile.ValidateCalls([]agentfile.Call{{Protocol: "mcp", Tool: "x", Cancel: true}}); err == nil {
		t.Error("cancel was accepted for a tool")
	}
}
