package openapi

import (
	"errors"
	"testing"
)

func TestParseBytesNamesSwagger2(t *testing.T) {
	cases := map[string]struct{ data, format string }{
		"yaml": {"swagger: \"2.0\"\ninfo: {title: t, version: \"1\"}\npaths: {}\n", "yaml"},
		"json": {`{"swagger": "2.0", "info": {"title": "t", "version": "1"}, "paths": {}}`, "json"},
	}
	for name, c := range cases {
		if _, err := ParseBytes([]byte(c.data), c.format); !errors.Is(err, ErrSwagger2) {
			t.Errorf("%s: got %v, want ErrSwagger2", name, err)
		}
	}
}
