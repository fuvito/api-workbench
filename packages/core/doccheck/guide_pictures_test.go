package doccheck

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var reGuidePicture = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]*docs/images/([\w-]+)\.png)\)`)

// The pictures in the in-app user guide: each has alt text, exists in docs/images in both themes
// (the app shows the one that matches the user's theme), and has an identical copy in
// apps/desktop/frontend/public/help/, which the app serves. No copy is left that the guide does not
// name. `python scripts/sync_help_images.py` makes the copies.
func TestGuidePicturesExistInBothThemesAndAreCopiedIntoTheApp(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(filepath.Join(root, "apps", "desktop", "wails", "help", "user-guide.md"))
	if err != nil {
		t.Fatal(err)
	}
	pictures := reGuidePicture.FindAllStringSubmatch(string(guide), -1)
	if len(pictures) < 5 {
		t.Fatalf("the guide names only %d pictures; the pictures were removed or the pattern no longer matches", len(pictures))
	}

	want := map[string]bool{}
	for _, m := range pictures {
		alt, name := strings.TrimSpace(m[1]), m[3]
		if alt == "" {
			t.Errorf("the picture %s has no alt text: say what it shows", name)
		}
		for _, theme := range []struct{ source, copy string }{{name + ".png", name + "-dark.png"}, {name + "-light.png", name + "-light.png"}} {
			want[theme.copy] = true
			source, err := os.ReadFile(filepath.Join(root, "docs", "images", theme.source))
			if err != nil {
				t.Errorf("docs/images/%s does not exist: the guide needs %s in both themes", theme.source, name)
				continue
			}
			copied, err := os.ReadFile(filepath.Join(root, "apps", "desktop", "frontend", "public", "help", theme.copy))
			if err != nil || !bytes.Equal(source, copied) {
				t.Errorf("public/help/%s is missing or differs from docs/images/%s: run `python scripts/sync_help_images.py`", theme.copy, theme.source)
			}
		}
	}

	files, err := filepath.Glob(filepath.Join(root, "apps", "desktop", "frontend", "public", "help", "*"))
	if err != nil {
		t.Fatal(err)
	}
	var unused []string
	for _, f := range files {
		if !want[filepath.Base(f)] {
			unused = append(unused, filepath.Base(f))
		}
	}
	sort.Strings(unused)
	if len(unused) > 0 {
		t.Errorf("public/help holds files the guide does not name: %v (run `python scripts/sync_help_images.py`)", unused)
	}
}
