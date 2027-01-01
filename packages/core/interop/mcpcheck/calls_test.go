package mcpcheck_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
)

// orders has a tool that validates, one that does not, and one that is not read-only.
func orders(sent *[]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			ID     any    `json:"id"`
			Method string `json:"method"`
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		reply := func(result string) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%v,"result":%s}`, m.ID, result)
		}
		schema := `"inputSchema":{"type":"object","required":["id"],"properties":{"id":{"type":"string"}}}`
		switch m.Method {
		case "server/discover":
			reply(`{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}},"serverInfo":{"name":"o","version":"1"}}`)
		case "tools/list":
			reply(`{"resultType":"complete","tools":[{"name":"good",` + schema + `,"annotations":{"readOnlyHint":true}},{"name":"sloppy",` + schema + `,"outputSchema":{"type":"object","properties":{"total":{"type":"number"}}},"annotations":{"readOnlyHint":true}},{"name":"write",` + schema + `}]}`)
		case "tools/call":
			*sent = append(*sent, fmt.Sprint(m.Params.Name, m.Params.Arguments))
			if _, ok := m.Params.Arguments["id"].(string); !ok && m.Params.Name != "sloppy" {
				reply(`{"resultType":"complete","isError":true,"content":[{"type":"text","text":"id is required"}]}`)
				return
			}
			reply(`{"resultType":"complete","content":[{"type":"text","text":"order shipped"}],"structuredContent":{"total":"ten"}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func TestNamedCalls(t *testing.T) {
	var sent []string
	s := httptest.NewServer(orders(&sent))
	t.Cleanup(s.Close)
	id := map[string]any{"id": "1"}
	call := func(tool, expect, contains string) agentfile.Call {
		return agentfile.Call{Protocol: "mcp", Tool: tool, Input: id, Expect: expect, Contains: contains}
	}
	r, err := mcpcheck.Run(context.Background(), mcpcheck.Options{URL: s.URL, Calls: []agentfile.Call{
		call("good", "", "shipped"), call("sloppy", "", "lost"), call("write", "refused", ""), call("write", "", ""), call("gone", "", ""),
	}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range r.Calls {
		line := c.Tool + " " + string(c.Status)
		for _, st := range c.Steps {
			if st.CheckID != "" {
				line += " " + st.CheckID
			}
		}
		got = append(got, line)
	}
	want := "good passed; sloppy failed CS-CALL-002 CS-CALL-003 CS-CALL-004; write failed CS-CALL-001; write passed CS-CALL-006; gone failed CS-CALL-001"
	if strings.Join(got, "; ") != want {
		t.Errorf("%s", strings.Join(got, "; "))
	}
	// wrong input goes only where it is safe, and nothing goes that was not named
	if want := "goodmap[id:1]; goodmap[]; sloppymap[id:1]; sloppymap[]; writemap[id:1]; writemap[id:1]"; strings.Join(sent, "; ") != want {
		t.Errorf("%s", strings.Join(sent, "; "))
	}
}
