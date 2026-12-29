package conformance_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
)

func petSpec(t *testing.T, parameter string) *openapi.Spec {
	t.Helper()
	spec, err := openapi.ParseBytes([]byte(`openapi: 3.0.3
info: {title: Pets, version: "1"}
paths:
  /pets/{id}:
    parameters:
      - `+parameter+`
    get:
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, required: [name], properties: {name: {type: string}}}}}}
        "404": {description: none}
    delete:
      responses:
        "204": {description: gone}
`), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

const withExample = "{name: id, in: path, required: true, example: 7, schema: {type: integer}}"

// run answers every request with status and returns the result and what the server was asked.
func run(t *testing.T, spec *openapi.Spec, status int, env *domain.Environment) (*conformance.ConformResult, []string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"name":"Rex"}`))
	}))
	t.Cleanup(srv.Close)
	return conformance.New(executor.New(executor.Options{})).Run(context.Background(), spec, srv.URL, env, conformance.Options{}), asked
}

func TestReadsUseTheSpecsPathExample(t *testing.T) {
	result, asked := run(t, petSpec(t, withExample), 200, nil)
	if len(asked) != 1 || asked[0] != "GET /pets/7" {
		t.Fatalf("only the read may be sent with an example: %v", asked)
	}
	if get, del := result.Operations[0], result.Operations[1]; !get.Passed() || del.Blocked == "" || del.ExampleNotFound {
		t.Errorf("get %+v\ndelete %+v", get, del)
	}
}

func TestEnvironmentWinsOverThePathExample(t *testing.T) {
	env := &domain.Environment{Variables: []domain.EnvironmentVariable{{Name: "id", Value: "42"}}}
	result, asked := run(t, petSpec(t, withExample), 404, env)
	if len(asked) != 2 || asked[0] != "GET /pets/42" {
		t.Fatalf("%v", asked)
	}
	if get := result.Operations[0]; get.ExampleNotFound || get.StatusCode != 404 {
		t.Errorf("an answer to the user's own value is judged as before: %+v", get)
	}
}

func TestExampleTheServerDoesNotHaveIsNotChecked(t *testing.T) {
	for _, status := range []int{404, 410} {
		result, _ := run(t, petSpec(t, withExample), status, nil)
		get := result.Operations[0]
		if !get.ExampleNotFound || get.Passed() || get.StatusCode != 0 || len(get.Violations) != 0 || strings.Join(get.Missing, ",") != "id" {
			t.Fatalf("%d: %+v", status, get)
		}
		f := conformance.Diagnose(get)
		if len(f) != 1 || f[0].CheckID != "CS-RUN-057" || !strings.Contains(f[0].Got, "id = 7") {
			t.Errorf("%d: %+v", status, f)
		}
		if covered := conformance.ComputeCoverage(result).Covered; covered != 0 {
			t.Errorf("%d: an unchecked operation is not covered", status)
		}
		text := reporting.ConformText(result, nil)
		if !strings.Contains(text, "0 failed  ·  1 not sent  ·  1 not checked") {
			t.Errorf("%d: %s", status, text)
		}
	}
}

func TestOtherAnswersToAnExampleAreJudged(t *testing.T) {
	result, _ := run(t, petSpec(t, withExample), 500, nil)
	if get := result.Operations[0]; get.ExampleNotFound || get.StatusCode != 500 || get.Passed() {
		t.Errorf("%+v", get)
	}
}

func TestPathValuesThatCannotBeUsedAskForAValue(t *testing.T) {
	for name, parameter := range map[string]string{
		"none":         "{name: id, in: path, required: true, schema: {type: integer}}",
		"wrong type":   "{name: id, in: path, required: true, example: abc, schema: {type: integer}}",
		"changes path": "{name: id, in: path, required: true, example: a/b, schema: {type: string}}",
		"a variable":   "{name: id, in: path, required: true, example: \"{{token}}\", schema: {type: string}}",
	} {
		result, asked := run(t, petSpec(t, parameter), 200, nil)
		if len(asked) != 0 || result.Operations[0].Blocked == "" || result.Operations[0].ExampleNotFound {
			t.Errorf("%s: %v %+v", name, asked, result.Operations[0])
		}
	}
}

func TestNeedsListSaysWhichValueComesFromTheSpec(t *testing.T) {
	list, err := conformance.ListNeeds(petSpec(t, withExample), "http://x", nil, conformance.Options{})
	if err != nil {
		t.Fatal(err)
	}
	text := reporting.NeedsText(list)
	if !strings.Contains(text, "READY  GET     /pets/{id}  needs {{id}}  (id = 7, from the spec)") || !strings.Contains(text, "MISS   DELETE  /pets/{id}") {
		t.Error(text)
	}
}
