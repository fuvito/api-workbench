package agentfile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
)

const good = `schemaVersion: "1"
address: https://agent.example.com/mcp
x-owner: payments
headers:
  - name: Authorization
    env: ORDERS_TOKEN
    x-note: ask the team
`

func TestAFileIsReadAndSavedWithItsOwnKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.yaml")
	if err := os.WriteFile(path, []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := agentfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	f.Extra, f.Headers[0].Extra, f.Name = nil, nil, "Orders"
	if err := agentfile.Save(path, *f); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"x-owner: payments", "x-note: ask the team", "name: Orders"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("%q is missing:\n%s", want, data)
		}
	}
	asJSON := filepath.Join(t.TempDir(), "orders.json")
	if err := agentfile.Save(asJSON, *f); err != nil {
		t.Fatal(err)
	}
	if back, err := agentfile.Load(asJSON); err != nil || back.Headers[0].Env != "ORDERS_TOKEN" {
		t.Errorf("%v %+v", err, back)
	}
	if got := agentfile.BaselinePath(path); !strings.HasSuffix(got, "orders.baseline.yaml") {
		t.Error(got)
	}
}

func TestWhatDoesNotBelongInAFileIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ text, says string }{
		"a value":       {"schemaVersion: \"1\"\naddress: h:1\nheaders: [{name: Authorization, value: Bearer x}]\n", "never written"},
		"a key in URL":  {"schemaVersion: \"1\"\naddress: https://h/mcp?key=x\n", "no credential"},
		"a user in URL": {"schemaVersion: \"1\"\naddress: https://u:p@h/mcp\n", "no credential"},
		"a typo":        {"schemaVersion: \"1\"\naddres: h:1\n", "unknown key"},
		"no version":    {"address: h:1\n", "schemaVersion"},
		"not a name":    {"schemaVersion: \"1\"\naddress: h:1\nheaders: [{name: A, env: \"Bearer x\"}]\n", "environment variable"},
	} {
		if _, err := agentfile.Parse([]byte(c.text)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
