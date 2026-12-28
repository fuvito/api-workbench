package main

import (
	"bytes"
	"testing"
)

func TestVersionCommandSaysWhatTheFlagSays(t *testing.T) {
	out := func(arg string) string {
		var buf bytes.Buffer
		root := newRootCmd()
		root.SetOut(&buf)
		root.SetArgs([]string{arg})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	if got, want := out("version"), out("--version"); got != want || got == "" {
		t.Errorf("version: %q, --version: %q", got, want)
	}
}
