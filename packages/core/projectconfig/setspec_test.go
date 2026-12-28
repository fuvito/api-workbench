package projectconfig_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/projectconfig"
)

func TestSetSpec(t *testing.T) {
	cases := []struct {
		name, file, before, spec, after string
	}{
		{"replaces the line and keeps the rest", "clrsig.yaml",
			"# mine\nschemaVersion: \"1\"\n\nspec: specs/old.yaml  # agreed\nbaseUrl: http://x\n", "specs/new.yaml",
			"# mine\nschemaVersion: \"1\"\n\nspec: specs/new.yaml  # agreed\nbaseUrl: http://x\n"},
		{"drops the note about the old copy", "clrsig.yaml",
			"schemaVersion: \"1\"\n# The spec is a copy, fetched from https://x/a.yaml\nspec: specs/a.yaml\n", "https://x/b.yaml",
			"schemaVersion: \"1\"\nspec: https://x/b.yaml\n"},
		{"takes the place of the commented line", "clrsig.yaml",
			"schemaVersion: \"1\"\n# spec: specs/openapi.yaml\n", "specs/my api.yaml",
			"schemaVersion: \"1\"\nspec: \"specs/my api.yaml\"\n"},
		{"is added after the version", "clrsig.yaml",
			"schemaVersion: \"1\"\r\nbaseUrl: http://x\r\n", "a.yaml",
			"schemaVersion: \"1\"\r\nspec: a.yaml\r\nbaseUrl: http://x\r\n"},
		{"is removed", "clrsig.yaml",
			"schemaVersion: \"1\"\nspec: a.yaml\nbaseUrl: http://x\n", "",
			"schemaVersion: \"1\"\nbaseUrl: http://x\n"},
		{"in JSON", "clrsig.json",
			`{"schemaVersion":"1","baseUrl":"http://x"}`, "a.yaml",
			"{\n  \"baseUrl\": \"http://x\",\n  \"schemaVersion\": \"1\",\n  \"spec\": \"a.yaml\"\n}\n"},
		{"makes a project file", "clrsig.yaml", "", "a.yaml", "schemaVersion: \"1\"\nspec: a.yaml\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, c.file)
			if c.before != "" {
				if err := os.WriteFile(path, []byte(c.before), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := projectconfig.SetSpec(dir, c.spec); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(path)
			if string(got) != c.after {
				t.Errorf("got %q\nwant %q", got, c.after)
			}
		})
	}
}

func TestSetSpecLeavesAFileItCannotChange(t *testing.T) {
	for name, content := range map[string]string{
		"over two lines":  "schemaVersion: \"1\"\nspec: >\n  a.yaml\n",
		"in braces":       "{schemaVersion: \"1\", spec: a.yaml}\n",
		"does not load":   "schemaVersion: \"1\"\nspek: a.yaml\n",
		"no file to take": "",
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "clrsig.yaml")
		spec := "b.yaml"
		if content == "" {
			spec = ""
		} else if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		err := projectconfig.SetSpec(dir, spec)
		got, _ := os.ReadFile(path)
		if string(got) != content || (content != "" && err == nil) {
			t.Errorf("%s: err %v, content %q", name, err, got)
		}
	}
}
