package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConformanceReadsAPickedFileOutsideTheWorkspace(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "api.yaml")
	if err := os.WriteFile(outside, []byte("openapi: 3.0.3\ninfo: {title: T, version: '1'}\npaths: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newTestConformanceService(t)
	s.ws.workspacePath = t.TempDir()
	if _, err := s.readConformSpec(outside); err == nil {
		t.Fatal("a file nobody chose was read")
	}
	s.pickFile = func() (string, error) { return outside, nil }
	s.PickSpecFile()
	if _, err := s.readConformSpec(outside); err != nil {
		t.Fatal(err)
	}
}

func TestMainSpec(t *testing.T) {
	ws := t.TempDir()
	spec := filepath.Join(ws, "specs", "api.yaml")
	if err := os.MkdirAll(filepath.Dir(spec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newTestConformanceService(t)
	s.ws.workspacePath = ws

	if m := s.GetMainSpec(); m != (MainSpecIO{}) {
		t.Fatalf("a workspace without one: %+v", m)
	}
	m := s.SetMainSpec(spec)
	if m.Error != "" || m.Written != "specs/api.yaml" || m.Spec != spec || m.Address {
		t.Fatalf("%+v", m)
	}
	if got := s.MainSpecForScenario(filepath.Join(ws, "scenarios", "shop", "a.yaml")); got != "../../specs/api.yaml" {
		t.Errorf("for a scenario: %q", got)
	}
	if d := projectDefaults(ws); d.SpecPath != spec {
		t.Errorf("Conformance does not get it: %+v", d)
	}
	for _, bad := range []string{filepath.Join(t.TempDir(), "other.yaml"), "https://u:p@example.com/a.yaml", filepath.Join(ws, "none.yaml")} {
		if got := s.SetMainSpec(bad); got.Error == "" {
			t.Errorf("%s was accepted", bad)
		}
	}
	if m = s.SetMainSpec("https://example.com/a.yaml"); !m.Address || s.MainSpecForScenario("") != "https://example.com/a.yaml" {
		t.Fatalf("%+v", m)
	}
	if m = s.SetMainSpec(""); m != (MainSpecIO{}) {
		t.Fatalf("after removing: %+v", m)
	}
}
