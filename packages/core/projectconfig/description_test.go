package projectconfig_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/projectconfig"
)

func TestSetDescription(t *testing.T) {
	load := func(dir string) (string, string) {
		t.Helper()
		path, err := projectconfig.InFolder(dir)
		if err != nil || path == "" {
			t.Fatal(path, err)
		}
		cfg, err := projectconfig.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(path)
		return cfg.Description, string(data)
	}
	const text = "Orders & payments: the \"new\" API # v2\nSecond line <ok>"
	for name, before := range map[string]string{
		"a new file":  "",
		"clrsig.yaml": "# kept\nschemaVersion: \"1\"\nspec: a.yaml # kept too\n",
		"clrsig.json": "{\"schemaVersion\": \"1\", \"spec\": \"a.yaml\"}\n",
	} {
		dir := t.TempDir()
		if before != "" {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(before), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := projectconfig.SetDescription(dir, " "+text+" "); err != nil {
			t.Fatal(name, err)
		}
		got, data := load(dir)
		if got != text {
			t.Errorf("%s: %q\n%s", name, got, data)
		}
		if strings.HasSuffix(name, ".yaml") && (!strings.Contains(data, "# kept\n") || !strings.Contains(data, "# kept too") || !strings.Contains(data, "& payments")) {
			t.Errorf("%s: comments or text lost:\n%s", name, data)
		}
		if err := projectconfig.SetDescription(dir, ""); err != nil {
			t.Fatal(name, err)
		}
		if got, data := load(dir); got != "" || strings.Contains(data, "description") {
			t.Errorf("%s: not removed:\n%s", name, data)
		}
	}
	if err := projectconfig.SetDescription(t.TempDir(), ""); err != nil {
		t.Error("nothing to remove is not an error:", err)
	}
}
