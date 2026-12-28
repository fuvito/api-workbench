package scaffold_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/scaffold"
)

func TestCheckName(t *testing.T) {
	for _, ok := range []string{"shop", "Shop API", "shop-v2.1", "café", "console"} {
		if err := scaffold.CheckName(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "a/b", `a\b`, "a:b", "a?", " a", "a ", ".a", "a.", "..", "CON", "com1.txt", "a\tb"} {
		if scaffold.CheckName(bad) == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestNewFolderAndHasContent(t *testing.T) {
	root := t.TempDir()
	folder, err := scaffold.NewFolder(root, "shop")
	if err != nil || folder != filepath.Join(root, "shop") {
		t.Fatalf("%q %v", folder, err)
	}
	if has, err := scaffold.HasContent(folder); has || err != nil {
		t.Fatalf("a folder that is not there holds nothing: %v %v", has, err)
	}
	if _, err := os.Stat(folder); err == nil {
		t.Fatal("NewFolder must create nothing")
	}
	if has, _ := scaffold.HasContent(root); has {
		t.Fatal("an empty folder holds nothing")
	}
	file := filepath.Join(root, "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if has, _ := scaffold.HasContent(root); !has {
		t.Fatal("a folder with a file holds something")
	}
	for _, c := range [][2]string{{"", "a"}, {"relative", "a"}, {file, "a"}, {root, "f"}} {
		if _, err := scaffold.NewFolder(c[0], c[1]); err == nil {
			t.Errorf("%v was accepted", c)
		}
	}
}
