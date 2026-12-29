package scenario

import (
	"path/filepath"
	"regexp"
	"strings"
)

// NameFilter selects scenarios by file name or title. In a pattern, * stands for any text and ?
// for one character; everything else is itself. Case is ignored.
type NameFilter []*regexp.Regexp

func NewNameFilter(patterns []string) NameFilter {
	f := make(NameFilter, len(patterns))
	for i, p := range patterns {
		q := strings.NewReplacer(`\*`, `.*`, `\?`, `.`).Replace(regexp.QuoteMeta(p))
		f[i] = regexp.MustCompile(`(?is)^` + q + `$`)
	}
	return f
}

// Matches reports whether any pattern matches the whole file name, without its extension, or the
// whole title. An empty filter matches everything.
func (f NameFilter) Matches(path, title string) bool {
	if len(f) == 0 {
		return true
	}
	base := filepath.Base(path)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	for _, re := range f {
		if re.MatchString(name) || re.MatchString(strings.TrimSpace(title)) {
			return true
		}
	}
	return false
}
