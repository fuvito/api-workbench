package openapi

import (
	"slices"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

const guideSpec = `openapi: 3.0.3
info: {title: T, version: "1"}
servers: [{url: "https://shop.test/v1"}]
paths:
  /orders/{shopId}:
    post:
      parameters:
        - {name: shopId, in: path, required: true, schema: {type: string}}
        - {name: must, in: query, required: true, schema: {type: string}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [quantity, customerId]
              properties:
                id: {type: string, readOnly: true}
                note: {type: string}
                customerId: {type: string}
                quantity: {type: integer}
                password: {type: string, minLength: 20}
      responses: {"200": {description: ok}}
    get:
      parameters:
        - {name: shopId, in: path, required: true, schema: {type: string}}
      responses: {"200": {description: ok}}
`

func guide(t *testing.T, method, url, body string) BodyGuide {
	t.Helper()
	spec, err := ParseBytes([]byte(guideSpec), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	req := &domain.Request{Method: domain.HTTPMethod(method), URL: url}
	if body != "" {
		req.Body = &domain.RequestBody{Type: domain.BodyJSON, Content: body}
	}
	return spec.GuideBody(req)
}

func TestGuideBody(t *testing.T) {
	good := guide(t, "POST", "https://shop.test/v1/orders/7", `{"customerId":"c","quantity":2}`)
	if !good.Found || good.Path != "/orders/{shopId}" || !good.Declares || len(good.Problems)+len(good.Unknown) > 0 {
		t.Fatalf("good body: %+v", good)
	}
	var names []string
	for _, f := range good.Fields {
		names = append(names, f.Name)
	}
	if strings.Join(names, " ") != "customerId quantity note password" {
		t.Errorf("fields: %v", names)
	}

	// a missing query parameter and a server still a variable do not hide the body's faults
	bad := guide(t, "POST", "{{baseUrl}}/orders/7", `{"quantity":"two","nmae":1,"password":"hunter2"}`)
	text := strings.Join(bad.Problems, "\n")
	for _, want := range []string{"customerId", "quantity"} {
		if !strings.Contains(text, want) {
			t.Errorf("problems miss %q: %s", want, text)
		}
	}
	if strings.Contains(text, "hunter2") {
		t.Errorf("a message repeats a credential: %s", text)
	}
	if !slices.Equal(bad.Unknown, []string{"nmae"}) {
		t.Errorf("unknown: %v", bad.Unknown)
	}

	unfilled := guide(t, "POST", "{{baseUrl}}/orders/{{shopId}}", `{"customerId":"{{customerId}}","quantity":{{quantity}}}`)
	if !unfilled.Found || len(unfilled.Problems) > 0 || !slices.Equal(unfilled.Unfilled, []string{"customerId", "quantity"}) {
		t.Errorf("unfilled: %+v", unfilled)
	}
	if empty := guide(t, "POST", "https://shop.test/v1/orders/7", ""); !slices.Equal(empty.Problems, []string{"a body is required"}) {
		t.Errorf("empty: %+v", empty)
	}
	if g := guide(t, "GET", "https://shop.test/v1/orders/7", ""); !g.Found || g.Declares {
		t.Errorf("no body: %+v", g)
	}
	if g := guide(t, "POST", "https://shop.test/v1/elsewhere", `{}`); g.Found {
		t.Errorf("not in the spec: %+v", g)
	}
}
