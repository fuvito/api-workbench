package doccheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	reHeading    = regexp.MustCompile(`(?m)^#{1,6} (.+?)\s*$`)
	reInPageLink = regexp.MustCompile(`\]\(#([^)\s]+)\)`)
	reNotInID    = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
)

// GitHub and the app's Help window give a heading the same id: lower case, punctuation dropped, a
// hyphen for each space.
func headingID(heading string) string {
	return strings.ReplaceAll(reNotInID.ReplaceAllString(strings.ToLower(heading), ""), " ", "-")
}

func TestLinksWithinAPageFindTheirHeading(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	pages, err := filepath.Glob(filepath.Join(root, "apps", "desktop", "wails", "help", "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatal("no help pages found", err)
	}
	links := 0
	for _, page := range append(pages, filepath.Join(root, "README.md")) {
		data, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		ids := map[string]bool{}
		for _, h := range reHeading.FindAllStringSubmatch(text, -1) {
			ids[headingID(h[1])] = true
		}
		for _, l := range reInPageLink.FindAllStringSubmatch(text, -1) {
			links++
			if !ids[l[1]] {
				t.Errorf("%s: no heading for the link #%s", filepath.Base(page), l[1])
			}
		}
	}
	if links < 20 {
		t.Errorf("only %d links found: the check no longer reads the pages", links)
	}
}
