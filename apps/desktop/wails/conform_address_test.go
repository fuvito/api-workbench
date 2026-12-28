package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const addressSpec = `openapi: 3.0.3
info: {title: By address, version: "1"}
servers: [{url: "/"}]
paths:
  /things:
    get:
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {type: object, required: [name], properties: {name: {type: string}}}
`

// A spec at an address is read on every run, and nothing is sent when it cannot be read.
func TestConformanceTakesASpecAddress(t *testing.T) {
	served, calls := true, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/openapi.yaml" {
			if !served {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(addressSpec))
			return
		}
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	s := newTestConformanceService(t)
	s.ws.workspacePath = t.TempDir()
	address := srv.URL + "/openapi.yaml"

	info := s.InspectConformSpec(address)
	if info.Error != "" || info.Reads != 1 || info.ServerURL != srv.URL {
		t.Fatalf("%+v", info)
	}
	out := s.RunConformance(ConformRunInput{SpecPath: address, BaseURL: info.ServerURL, RecordCoverage: true})
	if out.Error != "" || out.Failing != 1 || !strings.Contains(out.CoverageNote, address) {
		t.Fatalf("%+v", out)
	}
	op := out.Operations[0]
	v := s.ViewRunSpec(address, SpecPlaceIO{Method: op.Method, Path: op.SpecPath, Status: op.StatusCode, Part: op.Findings[0].Part, Pointer: op.Findings[0].Pointer})
	if v.Error != "" || v.MarkFrom == 0 || v.Note != "" {
		t.Fatalf("the text of the run is not shown: %+v", v)
	}

	served, calls = false, 0
	out = s.RunConformance(ConformRunInput{SpecPath: address, BaseURL: info.ServerURL})
	if !strings.HasPrefix(out.Error, "nothing was sent") || calls != 0 {
		t.Fatalf("%q, %d calls", out.Error, calls)
	}
}

func TestProjectDefaultsOfferASpecAddress(t *testing.T) {
	ws := t.TempDir()
	cfg := "schemaVersion: \"1\"\nspec: https://example.com/openapi.yaml\n"
	if err := os.WriteFile(filepath.Join(ws, "clrsig.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if d := projectDefaults(ws); d.SpecPath != "https://example.com/openapi.yaml" {
		t.Errorf("%+v", d)
	}
}
