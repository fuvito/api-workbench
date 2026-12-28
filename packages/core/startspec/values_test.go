package startspec

import (
	"strings"
	"testing"
)

const valuesSpec = `openapi: 3.0.3
info: {title: Shop, version: "1"}
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
paths:
  /orders/{orderId}:
    get:
      parameters:
        - {name: orderId, in: path, required: true, schema: {type: string}}
      responses: {"200": {description: ok}}
  /me:
    get:
      security: [{bearer: []}]
      responses: {"200": {description: ok}}
`

func buildValues(t *testing.T, folder string, values map[string]string) (Plan, error) {
	t.Helper()
	return Build(Source{Data: []byte(valuesSpec), Format: "yaml", Path: "shop.yaml"},
		Options{Server: "http://localhost:8080", Smoke: true, Folder: folder, Values: values})
}

func content(plan Plan, path string) string {
	for _, e := range plan.Entries {
		if e.Path == path {
			return e.Content
		}
	}
	return ""
}

func TestBuild_GivenValuesAreWrittenAndGiveMoreSteps(t *testing.T) {
	without, err := buildValues(t, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if without.SmokeSteps != 0 || len(without.LeftOut) != 2 {
		t.Fatalf("without values: %d steps, left out %v", without.SmokeSteps, without.LeftOut)
	}
	var token string
	for _, n := range without.Needed {
		if n.Secret {
			token = n.Name
		}
	}

	with, err := buildValues(t, "", map[string]string{"orderId": "A-7", token: "${SHOP_TOKEN}"})
	if err != nil {
		t.Fatal(err)
	}
	if with.SmokeSteps != 2 || len(with.LeftOut) != 0 {
		t.Fatalf("with values: %d steps, left out %v", with.SmokeSteps, with.LeftOut)
	}
	env := content(with, "environments/local.yaml")
	for _, want := range []string{"- name: orderId\n    value: A-7\n", "value: \"${SHOP_TOKEN}\"\n    secret: true\n"} {
		if !strings.Contains(env, want) {
			t.Errorf("local.yaml is missing %q:\n%s", want, env)
		}
	}
	if strings.Contains(env, "#- name: orderId") {
		t.Errorf("a given value is still listed as missing:\n%s", env)
	}
}

func TestBuild_RefusesValuesItMustNotWrite(t *testing.T) {
	plan, err := buildValues(t, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	var token string
	for _, n := range plan.Needed {
		if n.Secret {
			token = n.Name
		}
	}
	for name, values := range map[string]map[string]string{
		"a typed credential":  {token: "s3cret-value"},
		"an unknown name":     {"nosuch": "1"},
		"a line break":        {"orderId": "1\nsecret: x"},
		"a variable":          {"orderId": "{{baseUrl}}"},
		"a partly referenced": {token: "x${SHOP_TOKEN}"},
	} {
		_, err := buildValues(t, "", values)
		if err == nil {
			t.Errorf("%s was accepted", name)
		} else if strings.Contains(err.Error(), "s3cret") {
			t.Errorf("%s: the message repeats the value: %v", name, err)
		}
	}
}

func TestBuild_ValuesForAFolderThatHasAnEnvironmentAreRefused(t *testing.T) {
	folder := t.TempDir()
	plan, err := buildValues(t, folder, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(folder, plan, false); err != nil {
		t.Fatal(err)
	}
	if _, err := buildValues(t, folder, map[string]string{"orderId": "1"}); err == nil || !strings.Contains(err.Error(), "never changed") {
		t.Fatalf("got %v", err)
	}
}

// The fields listed in an otherwise empty body are values the workspace needs, so they are named.
func TestBuild_NamesTheFieldsListedInAnEmptyBody(t *testing.T) {
	spec := `openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /people:
    post:
      requestBody:
        content:
          application/json:
            schema: {type: object, properties: {nickname: {type: string}}}
      responses: {"200": {description: ok}}
`
	plan, err := Build(Source{Data: []byte(spec), Format: "yaml", Path: "t.yaml"}, Options{Server: "http://localhost:8080"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Needed) != 1 || plan.Needed[0].Name != "nickname" || strings.Join(plan.Needed[0].UsedBy, ",") != "POST /people" {
		t.Fatalf("needed: %+v", plan.Needed)
	}
}
