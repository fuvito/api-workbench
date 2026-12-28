package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScenarioMissingValueAdviceFitsTheApp(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	path := filepath.Join(dir, "s.yaml")
	yaml := "schemaVersion: \"1\"\ntitle: T\nsteps:\n  - label: One\n    request:\n      method: GET\n      url: \"{{nowhere}}/x\"\n"
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	ws := NewWorkspaceService()
	ws.enterWorkspace(dir)
	svc := NewScenarioService(ws, NewSettingsService())
	svc.ctx = context.Background()
	out := svc.RunScenario(path, "", 0)
	if len(out.Steps) != 1 {
		t.Fatalf("%+v", out)
	}
	if got := out.Steps[0].Error; !strings.Contains(got, "no value for {{nowhere}}") || !strings.Contains(got, "beside Run") || strings.Contains(got, "--var") {
		t.Errorf("%q", got)
	}
}
