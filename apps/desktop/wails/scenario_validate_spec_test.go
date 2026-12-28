package main

import (
	"os"
	"path/filepath"
	"testing"
)

// the editor saves what it loaded, so what it does not load it removes from the file
func TestLoadScenarioKeepsValidateSpec(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.yaml")
	content := "schemaVersion: \"1\"\ntitle: a\nsteps:\n  - label: a\n    validateSpec: false\n    request: {method: GET, url: http://x}\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got := (&ScenarioService{}).LoadScenario(path)
	if got.Error != "" || got.Steps[0].ValidateSpec == nil || *got.Steps[0].ValidateSpec {
		t.Fatalf("%+v", got)
	}
}
