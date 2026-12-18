package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestImpact_ChecksStepsThatUseRequestRef(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"specs/base.yaml":        impactBaseSpec,
		"specs/rev.yaml":         impactRevisionSpec,
		"requests/users.yaml":    "schemaVersion: \"1\"\ntitle: Create user\nmethod: POST\nurl: \"{{baseUrl}}/users\"\n",
		"scenarios/by-ref.yaml":  "schemaVersion: \"1\"\ntitle: By reference\nsteps:\n  - label: create\n    requestRef: users.yaml\n",
		"scenarios/missing.yaml": "schemaVersion: \"1\"\ntitle: Missing reference\nsteps:\n  - label: create\n    requestRef: nowhere.yaml\n",
	})
	base, rev := filepath.Join(root, "specs", "base.yaml"), filepath.Join(root, "specs", "rev.yaml")

	out, err := execFull(t, "impact", base, rev, filepath.Join(root, "scenarios", "by-ref.yaml"))
	if exitCode(err) != 1 || !strings.Contains(out, "By reference") {
		t.Errorf("a step that uses requestRef is checked like an inline one (exit 1): %v\n%s", err, out)
	}

	out, _ = execFull(t, "impact", base, rev, filepath.Join(root, "scenarios", "missing.yaml"))
	if !strings.Contains(out, `requestRef "nowhere.yaml" could not be loaded`) {
		t.Errorf("a reference that cannot be loaded is reported, not silently passed:\n%s", out)
	}
}
