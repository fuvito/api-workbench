package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestViewCliSpecReadsAsTheCommandWould(t *testing.T) {
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "api.yaml"), []byte("openapi: 3.0.3\ninfo: {title: T, version: '1'}\npaths: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newTestConformanceService(t)
	s.ws.workspacePath = ws
	for _, value := range []string{"api.yaml", filepath.Join(ws, "api.yaml")} {
		if v := s.ViewCliSpec(value, ws); v.Error != "" || len(v.Lines) == 0 {
			t.Errorf("%s: %+v", value, v.Error)
		}
	}
	if v := s.ViewCliSpec("api.yaml", t.TempDir()); v.Error == "" {
		t.Error("a file outside the workspace that nobody chose was read")
	}
}
