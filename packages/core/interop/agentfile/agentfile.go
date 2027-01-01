// Package agentfile reads and writes a saved agent: where it is and how to check it. It holds no
// secret, only the names of the environment variables that do.
package agentfile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// SchemaVersion is the version of the agent file.
const SchemaVersion = "1"

// Header is one header whose whole value is in an environment variable.
type Header struct {
	Name  string         `yaml:"name" json:"name"`
	Env   string         `yaml:"env" json:"env"`
	Extra map[string]any `yaml:",inline" json:"-"`
}

// Expectations of a call.
const (
	ExpectSuccess = "success"
	ExpectRefused = "refused"
)

// maxCalls bounds what one run sends.
const maxCalls = 50

// Call is one call the user wants made, and what should come of it.
type Call struct {
	// Protocol is mcp.
	Protocol string         `yaml:"protocol" json:"protocol"`
	Tool     string         `yaml:"tool" json:"tool"`
	Input    map[string]any `yaml:"input,omitempty" json:"input"`
	// Expect is success (the default) or refused.
	Expect string `yaml:"expect,omitempty" json:"expect"`
	// Contains is text the reply must have.
	Contains string `yaml:"contains,omitempty" json:"contains"`
	// WrongInput says the tool is safe to send wrong input to, although the server does not mark
	// it read-only.
	WrongInput bool           `yaml:"wrongInput,omitempty" json:"wrongInput"`
	Extra      map[string]any `yaml:",inline" json:"-"`
}

// ValidateCalls says why the calls cannot be run.
func ValidateCalls(calls []Call) error {
	if len(calls) > maxCalls {
		return fmt.Errorf("calls: at most %d", maxCalls)
	}
	for i, c := range calls {
		where := fmt.Sprintf("calls[%d]", i)
		if err := unknown(c.Extra, where); err != nil {
			return err
		}
		switch {
		case c.Protocol != "mcp":
			return fmt.Errorf("%s: protocol must be mcp", where)
		case strings.TrimSpace(c.Tool) == "":
			return fmt.Errorf("%s: tool is missing", where)
		case c.Expect != "" && c.Expect != ExpectSuccess && c.Expect != ExpectRefused:
			return fmt.Errorf("%s: expect must be %s or %s", where, ExpectSuccess, ExpectRefused)
		}
	}
	return nil
}

// File is one saved agent. Paths are relative to the folder of the file.
type File struct {
	SchemaVersion  string         `yaml:"schemaVersion" json:"schemaVersion"`
	Name           string         `yaml:"name,omitempty" json:"name"`
	Address        string         `yaml:"address" json:"address"`
	Expect         []string       `yaml:"expect,omitempty" json:"expect"`
	Headers        []Header       `yaml:"headers,omitempty" json:"headers"`
	Spec           string         `yaml:"spec,omitempty" json:"spec"`
	Protos         []string       `yaml:"protos,omitempty" json:"protos"`
	ToolList       string         `yaml:"toolList,omitempty" json:"toolList"`
	CAFile         string         `yaml:"caFile,omitempty" json:"caFile"`
	ClientCertFile string         `yaml:"clientCertFile,omitempty" json:"clientCertFile"`
	ClientKeyFile  string         `yaml:"clientKeyFile,omitempty" json:"clientKeyFile"`
	TimeoutSeconds int            `yaml:"timeoutSeconds,omitempty" json:"timeoutSeconds"`
	Calls          []Call         `yaml:"calls,omitempty" json:"calls"`
	Extra          map[string]any `yaml:",inline" json:"-"`
}

var envName = func(s string) bool {
	for i, r := range s {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return s != ""
}

func unknown(extra map[string]any, where string) error {
	var bad []string
	for key := range extra {
		if !strings.HasPrefix(key, "x-") {
			bad = append(bad, key)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	slices.Sort(bad)
	if slices.Contains(bad, "value") {
		return fmt.Errorf("%s: a value is never written into an agent file: give env, the name of the variable that holds it", where)
	}
	return fmt.Errorf("%s: unknown key %q (your own keys start with x-)", where, bad[0])
}

// Validate says why the file cannot be used.
func (f *File) Validate() error {
	if f.SchemaVersion != SchemaVersion {
		return fmt.Errorf("schemaVersion %q is not supported: write %q", f.SchemaVersion, SchemaVersion)
	}
	if err := unknown(f.Extra, "agent file"); err != nil {
		return err
	}
	if strings.TrimSpace(f.Address) == "" {
		return fmt.Errorf("address is missing")
	}
	// an address is committed with the file, so it must not carry a key
	if strings.ContainsAny(f.Address, "?#@") {
		return fmt.Errorf("address must be https://host/path or host:port, with no credential, query or fragment: a secret goes into a header from a variable")
	}
	seen := map[string]bool{}
	for i, h := range f.Headers {
		where := fmt.Sprintf("headers[%d]", i)
		if err := unknown(h.Extra, where); err != nil {
			return err
		}
		if h.Name == "" || !envName(h.Env) {
			return fmt.Errorf("%s: give name, and env as the name of an environment variable", where)
		}
		if name := strings.ToLower(h.Name); seen[name] {
			return fmt.Errorf("%s: header %s is given twice", where, h.Name)
		} else {
			seen[name] = true
		}
	}
	if f.TimeoutSeconds < 0 || f.TimeoutSeconds > 600 {
		return fmt.Errorf("timeoutSeconds must be between 1 and 600")
	}
	return ValidateCalls(f.Calls)
}

// Parse reads an agent file, YAML or JSON.
func Parse(data []byte) (*File, error) {
	var f File
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("reading the agent file: %w", err)
	}
	return &f, f.Validate()
}

// Load reads the agent file at path.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Save writes the file, whole or not at all. Your own x- keys of a file already there are kept.
func Save(path string, f File) error {
	f.SchemaVersion = SchemaVersion
	if old, err := Load(path); err == nil {
		// the form of an agent does not hold its calls
		if f.Calls == nil {
			f.Calls = old.Calls
		}
		if f.Extra == nil {
			f.Extra = old.Extra
		}
		for i := range f.Headers {
			for _, h := range old.Headers {
				if f.Headers[i].Extra == nil && strings.EqualFold(h.Name, f.Headers[i].Name) {
					f.Headers[i].Extra = h.Extra
				}
			}
		}
	}
	if err := f.Validate(); err != nil {
		return err
	}
	return Write(path, f)
}

// Write marshals v by the extension of path and replaces the file in one step.
func Write(path string, v any) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Ext(path), ".json") {
		var plain any
		if err := yaml.Unmarshal(data, &plain); err != nil {
			return err
		}
		if data, err = json.MarshalIndent(plain, "", "  "); err != nil {
			return err
		}
		data = append(data, '\n')
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// BaselinePath is where the recorded state of the agent of path is kept.
func BaselinePath(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + ".baseline" + ext
}

// Resolve makes a path of the file absolute from the folder of the file.
func Resolve(file, path string) string {
	if path == "" || filepath.IsAbs(path) || strings.Contains(path, "://") {
		return path
	}
	return filepath.Join(filepath.Dir(file), filepath.FromSlash(path))
}
