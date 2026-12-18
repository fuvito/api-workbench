package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/agentready"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

func TestAgentReadinessInTheApp(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()

	dir := t.TempDir()
	text := "openapi: 3.0.3\ninfo: {title: Notes, version: '2'}\nservers: [{url: " + srv.URL + "}]\npaths:\n"
	for i := 0; i < maxAgentItems+5; i++ {
		text += fmt.Sprintf("  /n%d:\n    delete:\n      operationId: removeNote%d\n      summary: Remove note %d\n      description: Deletes it.\n      responses: {'200': {description: ok}}\n", i, i, i)
	}
	spec := filepath.Join(dir, "api.yaml")
	if err := os.WriteFile(spec, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	ws := &WorkspaceService{ctx: context.Background(), workspacePath: dir}
	svc := NewConformanceService(ws, nil)
	source := SpecSourceIO{SpecPath: spec}

	r := svc.AgentReadiness(source)
	if r.Error != "" || r.Source != "api.yaml" || r.Title != "Notes" || r.Operations != maxAgentItems+5 {
		t.Fatalf("%+v", r)
	}

	// the page shows what the command shows: the same report, so the same counts and verdict
	data, _ := os.ReadFile(spec)
	parsed, err := openapi.ParseBytes(data, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	want := agentready.Analyze(parsed, data)
	f, w, n := want.Counts()
	if r.Failures != f || r.Warnings != w || r.Notes != n || r.Verdict != string(want.Verdict) || r.Words == "" {
		t.Fatalf("page %d/%d/%d %s, command %d/%d/%d %s", r.Failures, r.Warnings, r.Notes, r.Verdict, f, w, n, want.Verdict)
	}

	var destructive *AgentReadinessGroup
	for i, g := range r.Groups {
		if g.Title == "" || g.Why == "" || g.Fix == "" || len(g.Items) > maxAgentItems {
			t.Errorf("%s: %+v", g.Check, g)
		}
		if g.Check == "CS-AGENT-017" {
			destructive = &r.Groups[i]
		}
	}
	if destructive == nil || destructive.Total != maxAgentItems+5 || len(destructive.Items) != maxAgentItems || !destructive.Heuristic || destructive.Dimension != "safety" {
		t.Fatalf("%+v", destructive)
	}
	if len(r.Safety) != 1 || r.Safety[0].Class != "destructive" || r.Safety[0].Count != maxAgentItems+5 || len(r.Confirm) != maxAgentItems+5 {
		t.Fatalf("safety %+v, %d to confirm", r.Safety, len(r.Confirm))
	}

	// the download holds every finding, and nothing is read again
	page := svc.ExportAgentReadiness(source, "markdown")
	if page.Error != "" || !strings.Contains(page.Content, fmt.Sprintf("DELETE /n%d", maxAgentItems+4)) {
		t.Errorf("the download holds every finding: %s", page.Error)
	}
	if html := svc.ExportAgentReadiness(source, "html"); html.Error != "" || !strings.Contains(html.Content, "<!DOCTYPE html>") {
		t.Errorf("html: %s", html.Error)
	}
	if bad := svc.ExportAgentReadiness(source, "pdf"); bad.Error == "" {
		t.Error("an unknown format was accepted")
	}
	if hits.Load() != 0 {
		t.Fatalf("the server named in the spec got %d request(s)", hits.Load())
	}
}

func TestAgentReadinessRefusesWhatItMayNotReadOrCannotLoad(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.yaml")
	if err := os.WriteFile(broken, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ws := &WorkspaceService{ctx: context.Background(), workspacePath: dir}
	svc := NewConformanceService(ws, nil)

	if r := svc.AgentReadiness(SpecSourceIO{SpecPath: broken}); !strings.Contains(r.Error, "Spec Report") || r.Groups == nil || r.Safety == nil || r.Confirm == nil {
		t.Errorf("a spec that does not load must point to the Spec Report, with empty lists: %+v", r)
	}
	outside := filepath.Join(t.TempDir(), "o.yaml")
	for _, source := range []SpecSourceIO{{SpecPath: outside}, {ScenarioPath: outside}, {}} {
		if r := svc.AgentReadiness(source); r.Error == "" {
			t.Errorf("%+v was read", source)
		}
	}
}
