package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// names Windows keeps for devices, with or without an extension
var reDeviceName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\..*)?$`)

// CheckName says why name cannot be the name of a workspace folder. The rules are the strictest of
// the systems the app runs on, so a workspace made on one can be cloned on another.
func CheckName(name string) error {
	switch {
	case name == "":
		return errors.New("give the workspace a name")
	case strings.ContainsAny(name, `/\`):
		return errors.New(`a name cannot hold / or \: choose the parent folder under Location`)
	case strings.ContainsAny(name, `<>:"|?*`) || strings.ContainsFunc(name, unicode.IsControl):
		return errors.New(`a name cannot hold any of < > : " | ? *`)
	case strings.TrimSpace(name) != name || strings.HasPrefix(name, ".") || strings.HasSuffix(name, "."):
		return errors.New("a name cannot start or end with a space or a dot")
	case reDeviceName.MatchString(name):
		return fmt.Errorf("%s is a name Windows keeps for itself", name)
	case len(name) > 100:
		return errors.New("the name is too long")
	}
	return nil
}

// NewFolder is the folder a workspace called name gets under location. It creates nothing.
func NewFolder(location, name string) (string, error) {
	if err := CheckName(name); err != nil {
		return "", err
	}
	if location == "" {
		return "", errors.New("choose a location")
	}
	if !filepath.IsAbs(location) {
		return "", fmt.Errorf("%s is not a full folder path", location)
	}
	if info, err := os.Stat(location); err == nil && !info.IsDir() {
		return "", fmt.Errorf("%s is a file, not a folder", location)
	}
	folder := filepath.Join(location, name)
	if info, err := os.Stat(folder); err == nil && !info.IsDir() {
		return "", fmt.Errorf("%s is a file, not a folder", folder)
	}
	return folder, nil
}

// HasContent reports whether folder is there and holds anything.
func HasContent(folder string) (bool, error) {
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return len(entries) > 0, err
}
