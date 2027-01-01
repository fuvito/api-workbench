package restcheck

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/schemacheck"
)

// schemas reads the spec that was found and checks what its operations take and give. It is read
// without the caller's headers, as it was found.
func (r *run) schemas(address string) {
	started := time.Now()
	unread := func() {
		r.Add(interop.Step{Name: schemacheck.StepSchemas, Status: interop.NotChecked, CheckID: "CS-SCHEMA-008", Detail: "the spec could not be read to its end"}, started)
	}
	u, err := url.Parse(address)
	if err != nil || u.Host != r.URL.Host {
		unread()
		return
	}
	a, err := r.request(http.MethodGet, u, http.Header{"Accept": []string{specAccept + ", */*"}})
	var parsed any
	if err != nil || a.status != http.StatusOK || yaml.Unmarshal(a.body, &parsed) != nil {
		unread()
		return
	}
	doc, ok := stringKeys(parsed).(map[string]any)
	if !ok {
		unread()
		return
	}
	r.document, r.base = a.body, basePath(u, doc)
	var c schemacheck.Checker
	operations(doc, &c)
	r.Report.Shapes = c.Shapes()
	for _, step := range c.Steps() {
		step.Detail = interop.CleanLong(r.Hide(step.Detail))
		r.Report.Steps = append(r.Report.Steps, step)
	}
}

// stringKeys makes maps with other keys, as YAML gives for "200:", into maps by text.
func stringKeys(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, item := range t {
			t[k] = stringKeys(item)
		}
	case map[any]any:
		out := map[string]any{}
		for k, item := range t {
			out[fmt.Sprint(k)] = stringKeys(item)
		}
		return out
	case []any:
		for i, item := range t {
			t[i] = stringKeys(item)
		}
	}
	return v
}

func object(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// named follows a reference to a parameter, body or response of the same document.
func named(v any, doc map[string]any) map[string]any {
	m := object(v)
	ref, ok := m["$ref"].(string)
	if !ok || !strings.HasPrefix(ref, "#/") {
		return m
	}
	at := doc
	for _, part := range strings.Split(ref[2:], "/") {
		at = object(at[part])
	}
	return at
}

func jsonSchema(content any) map[string]any {
	types := object(content)
	for _, name := range slices.Sorted(maps.Keys(types)) {
		if strings.Contains(name, "json") {
			return object(object(types[name])["schema"])
		}
	}
	return nil
}

// operations gives each operation's input and output to the checker, as OpenAPI 3 or Swagger 2
// describes them.
func operations(doc map[string]any, c *schemacheck.Checker) {
	paths := object(doc["paths"])
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		item := object(paths[path])
		for _, method := range []string{"get", "put", "post", "delete", "patch"} {
			op := object(item[method])
			if op == nil {
				continue
			}
			name := strings.ToUpper(method) + " " + path
			fields, required := map[string]any{}, []any{}
			input := map[string]any{"type": "object", "properties": fields}
			var body map[string]any
			shared, _ := item["parameters"].([]any)
			own, _ := op["parameters"].([]any)
			for _, raw := range append(slices.Clone(shared), own...) {
				p := named(raw, doc)
				key, _ := p["name"].(string)
				if p["in"] == "body" {
					body = object(p["schema"])
					continue
				}
				schema := object(p["schema"])
				if schema == nil {
					// Swagger 2 puts the type on the parameter itself
					schema = maps.Clone(p)
					delete(schema, "required")
				}
				if _, ok := schema["description"]; !ok && p["description"] != nil {
					schema = maps.Clone(schema)
					schema["description"] = p["description"]
				}
				fields[key] = schema
				if need, _ := p["required"].(bool); need {
					required = append(required, key)
				}
			}
			if b := named(op["requestBody"], doc); b != nil {
				body = jsonSchema(b["content"])
			}
			if body != nil {
				resolved := named(body, doc)
				if props := object(resolved["properties"]); props != nil {
					maps.Copy(fields, props)
					more, _ := resolved["required"].([]any)
					required = append(required, more...)
				} else {
					fields["body"] = body
				}
				for _, key := range []string{"anyOf", "oneOf"} {
					if v, ok := resolved[key]; ok {
						input[key] = v
					}
				}
			}
			input["required"] = required
			c.Input(name, input, doc)

			responses := object(op["responses"])
			for _, code := range slices.Sorted(maps.Keys(responses)) {
				if !strings.HasPrefix(code, "2") {
					continue
				}
				res := named(responses[code], doc)
				schema := jsonSchema(res["content"])
				if schema == nil {
					schema = object(res["schema"])
				}
				if schema != nil {
					c.Output(name, schema, doc)
				}
				break
			}
		}
	}
}

// basePath is where the spec says its paths are: its first server, read against the address of the
// spec, or the root. Only the path is taken, so that a call stays on the host the user gave.
func basePath(spec *url.URL, doc map[string]any) string {
	address := "/"
	if servers, _ := doc["servers"].([]any); len(servers) > 0 {
		if s, _ := object(servers[0])["url"].(string); s != "" {
			address = s
		}
	}
	at, err := spec.Parse(address)
	// a server with variables cannot be filled in here
	if err != nil || strings.Contains(at.Path, "{") {
		return ""
	}
	return at.EscapedPath()
}
