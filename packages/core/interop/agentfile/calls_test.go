package agentfile_test

import (
	"path/filepath"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
)

func TestSavingTheFormKeepsTheCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.yaml")
	f := agentfile.File{Address: "https://x.test/mcp", Calls: []agentfile.Call{{Protocol: "mcp", Tool: "find", Input: map[string]any{"id": "1"}}}}
	if err := agentfile.Save(path, f); err != nil {
		t.Fatal(err)
	}
	if err := agentfile.Save(path, agentfile.File{Address: "https://y.test/mcp"}); err != nil {
		t.Fatal(err)
	}
	got, err := agentfile.Load(path)
	if err != nil || len(got.Calls) != 1 || got.Calls[0].Input["id"] != "1" {
		t.Errorf("%+v %v", got, err)
	}
	for _, bad := range []agentfile.Call{{Tool: "a"}, {Protocol: "mcp"}, {Protocol: "mcp", Tool: "a", Expect: "maybe"}} {
		if agentfile.ValidateCalls([]agentfile.Call{bad}) == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
}
