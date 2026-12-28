package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestImpact_WhatCannotBeReadIsNeverACleanResult(t *testing.T) {
	root := t.TempDir()
	step := func(url string) string {
		return "schemaVersion: \"1\"\ntitle: T\nsteps:\n  - label: s\n    request: {method: POST, url: \"" + url + "\"}\n"
	}
	writeFiles(t, root, map[string]string{
		"specs/base.yaml":  impactBaseSpec,
		"specs/rev.yaml":   impactRevisionSpec,
		"ok/other.yaml":    step("{{baseUrl}}/elsewhere"),
		"ok/hit.yaml":      step("{{baseUrl}}/users"),
		"bad/broken.yaml":  "schemaVersion: \"1\"\ntitle: [\nsteps:\n",
		"ref/missing.yaml": "schemaVersion: \"1\"\ntitle: M\nsteps:\n  - label: s\n    requestRef: nowhere.yaml\n",
		"empty/readme.txt": "nothing here",
	})
	at := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	run := func(paths ...string) (string, int) {
		args := []string{"impact", at("specs/base.yaml"), at("specs/rev.yaml")}
		for _, p := range paths {
			args = append(args, at(p))
		}
		out, err := execFull(t, args...)
		if err != nil {
			out += err.Error()
		}
		code := exitCodeOf(err)
		if code == -1 {
			code = 2 // main exits 2 on any other error
		}
		return out, code
	}

	for _, c := range []struct {
		name  string
		paths []string
		want  int
	}{
		{"a path that does not exist", []string{"nope"}, 2},
		{"a missing path beside a real one", []string{"ok/other.yaml", "nope.yaml"}, 2},
		{"a scenario that does not parse", []string{"bad/broken.yaml"}, 2},
		{"a requestRef that cannot be loaded", []string{"ref/missing.yaml"}, 2},
		{"a folder without scenarios", []string{"empty"}, 2},
		{"everything read, nothing affected", []string{"ok/other.yaml"}, 0},
		{"affected steps win over an unread file", []string{"ok/hit.yaml", "ref/missing.yaml"}, 1},
	} {
		out, code := run(c.paths...)
		if code != c.want {
			t.Errorf("%s: exit %d, want %d\n%s", c.name, code, c.want, out)
		}
		if c.want == 2 && strings.Contains(out, "No scenario steps match the breaking change paths.\n") {
			t.Errorf("%s: an incomplete result must not read as clean\n%s", c.name, out)
		}
	}
}
