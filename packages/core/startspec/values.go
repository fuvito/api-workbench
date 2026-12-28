package startspec

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/fuvito/api-workbench/packages/core/scaffold"
)

// reference is a value that only names a process environment variable.
var reference = regexp.MustCompile(`^\$\{[A-Za-z_][A-Za-z0-9_]*\}$`)

// givenValues checks the values the user gave and returns them in the order of needed. A credential
// is never written into a project: it may only be a ${NAME} reference.
func givenValues(needed []scaffold.NeededValue, values map[string]string, folder string) ([]scaffold.GivenValue, error) {
	var out []scaffold.GivenValue
	left := map[string]bool{}
	for name, value := range values {
		if value != "" {
			left[name] = true
		}
	}
	for _, n := range needed {
		if !left[n.Name] {
			continue
		}
		delete(left, n.Name)
		value := values[n.Name]
		switch {
		case n.Secret && !reference.MatchString(value):
			return nil, fmt.Errorf("%s is a credential, which is not written into a project: give it as ${%s} and set that environment variable", n.Name, scaffold.ProcessName(n.Name))
		case strings.ContainsFunc(value, unicode.IsControl):
			return nil, fmt.Errorf("the value of %s holds a line break or another control character", n.Name)
		case strings.Contains(value, "{{"):
			return nil, fmt.Errorf("the value of %s holds {{, which is read as a variable", n.Name)
		}
		out = append(out, scaffold.GivenValue{Name: n.Name, Value: value, Secret: n.Secret})
	}
	if len(left) > 0 {
		names := make([]string, 0, len(left))
		for name := range left {
			names = append(names, name)
		}
		slices.Sort(names)
		return nil, fmt.Errorf("the spec's requests take no value named %s", strings.Join(names, ", "))
	}
	if len(out) > 0 && folder != "" {
		_, err := os.Stat(filepath.Join(folder, filepath.FromSlash(localEnvironment)))
		switch {
		case err == nil:
			return nil, fmt.Errorf("%s is there already and is never changed: add the values to it yourself", localEnvironment)
		case !errors.Is(err, fs.ErrNotExist):
			return nil, fmt.Errorf("%s cannot be read: %w", localEnvironment, err)
		}
	}
	return out, nil
}
