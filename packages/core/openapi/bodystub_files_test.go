package openapi

import "testing"

const optionalSpec = `openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /people:
    post:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                id: {type: string, readOnly: true}
                name: {type: string}
                age: {type: integer}
      responses: {"200": {description: ok}}
    put:
      requestBody:
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              properties: {nick: {type: string}}
      responses: {"200": {description: ok}}
    patch:
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [name]
              properties: {name: {type: string}, age: {type: integer}}
      responses: {"200": {description: ok}}
`

// A body that would be empty shows its fields in a request file; what is sent as it is stays empty.
func TestGenerateRequestFiles_ListsTheFieldsOfAnEmptyBody(t *testing.T) {
	spec, err := ParseBytes([]byte(optionalSpec), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		generate func(*Spec, string) ([]GeneratedRequest, error)
		want     map[string]string
	}{
		{"files", GenerateRequestFiles, map[string]string{
			"POST":  "{\n  \"age\": {{age}},\n  \"name\": \"{{name}}\"\n}",
			"PUT":   "nick={{nick}}",
			"PATCH": "{\n  \"name\": \"{{name}}\"\n}",
		}},
		{"sent", GenerateRequests, map[string]string{"POST": "{}", "PUT": "", "PATCH": "{\n  \"name\": \"{{name}}\"\n}"}},
	} {
		requests, err := c.generate(spec, "http://x")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range requests {
			method := string(r.Request.Method)
			got := r.Request.Body.Content
			if got != c.want[method] {
				t.Errorf("%s %s: got %q, want %q", c.name, method, got, c.want[method])
			}
		}
	}
}
