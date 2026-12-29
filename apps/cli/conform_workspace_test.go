package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/coverage"
)

const workspaceSpec = `openapi: 3.0.0
info: {title: t, version: "1"}
paths:
  /a:
    get:
      tags: [one]
      responses: {"200": {description: ok}}
  /b:
    get:
      responses: {"200": {description: ok}}
`

func workspaceRun(t *testing.T, args ...string) (string, []coverage.Report) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	t.Cleanup(srv.Close)
	ws := t.TempDir()
	spec := filepath.Join(ws, "api.yaml")
	if err := os.WriteFile(spec, []byte(workspaceSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	all := append([]string{"conform", spec, "--base-url", srv.URL, "--workspace", ws}, args...)
	out, _ := runGuide(t, all...)
	return out, coverage.ListAll(ws)
}

func TestConformWorkspaceAddsAFullRunToCoverage(t *testing.T) {
	stderr, reports := workspaceRun(t)
	if len(reports) != 1 || reports[0].SpecFile != "api.yaml" || len(reports[0].Exercised) != 2 {
		t.Fatalf("reports = %+v\n%s", reports, stderr)
	}
	if !strings.Contains(stderr, "Added to coverage in ") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestConformWorkspaceLeavesOutAFilteredRun(t *testing.T) {
	for _, args := range [][]string{{"--tags", "one"}, {"--paths", "/a"}} {
		stderr, reports := workspaceRun(t, args...)
		if len(reports) != 0 || !strings.Contains(stderr, "Not added to coverage: a run limited by --tags or --paths") {
			t.Fatalf("%v: reports = %+v\n%s", args, reports, stderr)
		}
	}
}
