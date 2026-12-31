package schemacheck_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop/schemacheck"
)

func schema(t *testing.T, text string) map[string]any {
	t.Helper()
	var s map[string]any
	if err := json.Unmarshal([]byte(text), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func found(c *schemacheck.Checker) string {
	var out []string
	for _, s := range c.Steps() {
		out = append(out, s.CheckID+" "+s.Detail)
	}
	return strings.Join(out, "\n")
}

func TestWhatStandsInTheWay(t *testing.T) {
	var c schemacheck.Checker
	s := schema(t, `{"type":"object","anyOf":[{}],"required":["id"],"properties":{
		"id":{"type":"integer"},
		"limit":{"type":"integer","default":"ten"},
		"kind":{"type":"string","enum":[]},
		"size":{"type":"number","minimum":5,"maximum":1},
		"gone":{"$ref":"#/$defs/Missing"},
		"far":{"$ref":"https://example.com/x.json"},
		"createdAt":{"type":"string"}}}`)
	c.Input("find", s, s)
	got := found(&c)
	for _, want := range []string{"CS-SCHEMA-001", "find.limit", "find.kind", "find.size", "CS-SCHEMA-002", "find.gone", "CS-SCHEMA-003", "find.far", "CS-SCHEMA-004", "CS-SCHEMA-005", "find.createdAt", "CS-SCHEMA-006", "find.id"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	deep := strings.Repeat(`{"type":"object","properties":{"a":`, 20) + `{}` + strings.Repeat(`}}`, 20)
	var d schemacheck.Checker
	d.Input("deep", schema(t, deep), nil)
	if !strings.Contains(found(&d), "CS-SCHEMA-008") {
		t.Error(found(&d))
	}
}

func TestSoundSchemasAreNotFaulted(t *testing.T) {
	var c schemacheck.Checker
	s := schema(t, `{"type":"object","required":["orderId"],"properties":{
		"orderId":{"type":"string"},
		"page":{"type":"integer","default":1,"minimum":1},
		"note":{"type":"string","nullable":true,"default":null},
		"tags":{"type":["string","null"],"default":null},
		"createdAt":{"type":"string","format":"date-time"},
		"date":{"type":"string","description":"YYYY-MM-DD"},
		"timeout":{"type":"string"},
		"node":{"$ref":"#/$defs/Node"}},
		"$defs":{"Node":{"type":"object","properties":{"next":{"$ref":"#/$defs/Node"},"state":{"type":"string","enum":["a","b"]}}}}}`)
	c.Input("ok", s, s)
	steps := c.Steps()
	if len(steps) != 1 || steps[0].CheckID != "" {
		t.Errorf("%s", found(&c))
	}
	shape := c.Shapes()[0]
	if len(shape.Fields) != 8 || shape.Fields[2].Name != "node" || shape.Fields[2].Type != "object" || !shape.Fields[4].Required {
		t.Errorf("%+v", shape.Fields)
	}
}
