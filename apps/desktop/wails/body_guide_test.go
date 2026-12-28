package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckBodyUsesTheMainSpecOfTheWorkspace(t *testing.T) {
	folder := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("shop.yaml", `openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /orders:
    post:
      requestBody:
        content:
          application/json:
            schema: {type: object, required: [quantity], properties: {quantity: {type: integer}}}
      responses: {"200": {description: ok}}
`)
	ws := NewWorkspaceService()
	ws.workspacePath = folder
	s := NewConformanceService(ws, nil)
	input := RequestInput{Method: "POST", URL: "http://localhost:1/orders", Body: &BodyIO{Type: "json", Content: `{}`}}

	if got := s.CheckBody(input); got.Show {
		t.Fatalf("without a main spec there is nothing to say: %+v", got)
	}
	write("clrsig.yaml", "schemaVersion: \"1\"\nspec: shop.yaml\n")
	got := s.CheckBody(input)
	if !got.Show || !got.Found || len(got.Fields) != 1 || len(got.Problems) != 1 {
		t.Fatalf("%+v", got)
	}
	if view := s.ViewBodySpec(got.Method, got.Path); view.Error != "" || !strings.Contains(strings.Join(view.Lines, "\n"), "quantity") {
		t.Fatalf("view: %q %v", view.Error, view.Lines)
	}
}
