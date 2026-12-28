package projectconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	reCommentedSpec = regexp.MustCompile(`^#\s*spec:`)
	reCopiedFrom    = regexp.MustCompile(`^# The spec is a copy, fetched from `)
	rePlain         = regexp.MustCompile(`^[A-Za-z0-9_./~][A-Za-z0-9_./~:-]*$`)
)

// SetSpec writes spec as the spec: of the project file in folder, or removes it when spec is empty.
// Only that line changes, so comments and order stay. A folder without a project file gets one.
func SetSpec(folder, spec string) error { return setText(folder, "spec", spec) }

// SetDescription does the same for description:.
func SetDescription(folder, description string) error {
	return setText(folder, "description", strings.TrimSpace(strings.ReplaceAll(description, "\r\n", "\n")))
}

func setText(folder, key, value string) error {
	path, err := InFolder(folder)
	if err != nil {
		return err
	}
	if path == "" {
		if value == "" {
			return nil
		}
		path = filepath.Join(folder, FileNames[0])
		return writeChecked(path, []byte("schemaVersion: \"1\"\n"+key+": "+scalar(value)+"\n"))
	}
	// a file that cannot be used is not rewritten: the change could hide what is wrong with it
	if _, err := Load(path); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	var out []byte
	if strings.EqualFold(filepath.Ext(path), ".json") {
		out, err = setJSON(data, key, value)
	} else {
		out, err = setYAML(data, key, value)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return writeChecked(path, out)
}

func scalar(s string) string {
	if rePlain.MatchString(s) && !strings.HasSuffix(s, ":") && !slices.Contains([]string{"true", "false", "null", "~"}, s) {
		return s
	}
	// a JSON string is a YAML one; & < > stay readable
	var quoted bytes.Buffer
	enc := json.NewEncoder(&quoted)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(quoted.String(), "\n")
}

func setJSON(data []byte, key, value string) ([]byte, error) {
	values := map[string]any{}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &values); err != nil {
		return nil, err
	}
	if value == "" {
		delete(values, key)
	} else {
		values[key] = value
	}
	out, err := json.MarshalIndent(values, "", "  ")
	return append(out, '\n'), err
}

func setYAML(data []byte, key, value string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	newline := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		newline = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	byHand := fmt.Errorf("%s is written in a way the app does not change: edit the file by hand", key)

	at, comment, schemaAt := -1, "", -1
	if len(doc.Content) > 0 {
		top := doc.Content[0]
		if top.Style&yaml.FlowStyle != 0 {
			return nil, byHand
		}
		for i := 0; i+1 < len(top.Content); i += 2 {
			k, v := top.Content[i], top.Content[i+1]
			switch k.Value {
			case "schemaVersion":
				schemaAt = k.Line - 1
			case key:
				block := v.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0
				continued := k.Line < len(lines) && strings.HasPrefix(lines[k.Line], " ")
				if v.Kind != yaml.ScalarNode || v.Line != k.Line || block || continued {
					return nil, byHand
				}
				at, comment = k.Line-1, v.LineComment
			}
		}
	}

	line := key + ": " + scalar(value)
	if comment != "" {
		line += "  " + comment
	}
	// the note above the line says where the old spec came from
	dropNote := func() {
		if key == "spec" && at > 0 && reCopiedFrom.MatchString(lines[at-1]) {
			lines = slices.Delete(lines, at-1, at)
			at--
		}
	}
	switch {
	case at >= 0 && value == "":
		dropNote()
		lines = slices.Delete(lines, at, at+1)
	case at >= 0:
		if lines[at] != line {
			dropNote()
			lines[at] = line
		}
	case value == "":
	default:
		if i := slices.IndexFunc(lines, reCommentedSpec.MatchString); key == "spec" && i >= 0 {
			lines[i] = line
		} else {
			lines = slices.Insert(lines, schemaAt+1, line)
		}
	}
	return []byte(strings.Join(lines, newline)), nil
}

// writeChecked replaces the file only when the new content is a project file that can be used.
func writeChecked(path string, data []byte) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := Parse(data, abs); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(abs), ".clrsig-*.tmp")
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o644)
	}
	if err == nil {
		err = os.Rename(tmp.Name(), abs)
	}
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
