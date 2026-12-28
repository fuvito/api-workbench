package main

import (
	"strings"
	"testing"
)

func TestConformRefusesABaseURLWithoutScheme(t *testing.T) {
	err := runQuietly(t, "conform", "no-such-spec.yaml", "--no-config", "--base-url", "localhost:8090")
	if err == nil || !strings.Contains(err.Error(), `the base URL "localhost:8090" must be a full http or https address`) {
		t.Errorf("%v", err)
	}
}
