package agentready

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// BaselineSchemaVersion is the version of the baseline file.
const BaselineSchemaVersion = "1"

// BaselineEntry is one finding a team has accepted for now. It is named by the rule, the operation
// and the part of the operation, not by the line or the wording, so editing the spec does not make
// an accepted finding come back as new.
type BaselineEntry struct {
	ID        string `yaml:"id" json:"id"`
	Operation string `yaml:"operation" json:"operation"`
	Where     string `yaml:"where,omitempty" json:"where,omitempty"`
}

// Baseline is the saved list of findings a team has accepted for now.
type Baseline struct {
	SchemaVersion string          `yaml:"schemaVersion" json:"schemaVersion"`
	Findings      []BaselineEntry `yaml:"findings" json:"findings"`
}

func (e BaselineEntry) key() string { return e.ID + "\x00" + e.Operation + "\x00" + e.Where }

// NewBaseline records the findings of a report. It carries no timestamp, so writing an unchanged
// baseline again gives an identical file.
func NewBaseline(r *Report) *Baseline {
	b := &Baseline{SchemaVersion: BaselineSchemaVersion, Findings: []BaselineEntry{}}
	seen := map[string]bool{}
	for _, f := range r.Findings {
		e := BaselineEntry{ID: f.ID, Operation: f.Operation, Where: f.Where}
		if !seen[e.key()] {
			seen[e.key()] = true
			b.Findings = append(b.Findings, e)
		}
	}
	sort.SliceStable(b.Findings, func(i, j int) bool { return b.Findings[i].key() < b.Findings[j].key() })
	return b
}

func isJSONFile(name string) bool { return strings.EqualFold(filepath.Ext(name), ".json") }

// ParseBaseline reads a baseline; the format follows the file extension (.json, otherwise YAML).
// Unknown fields and other versions are errors, so a typo is never silently ignored.
func ParseBaseline(data []byte, filename string) (*Baseline, error) {
	var b Baseline
	if isJSONFile(filename) {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&b); err != nil {
			return nil, fmt.Errorf("parsing baseline: %w", err)
		}
	} else {
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(&b); err != nil {
			return nil, fmt.Errorf("parsing baseline: %w", err)
		}
	}
	if b.SchemaVersion != BaselineSchemaVersion {
		return nil, fmt.Errorf("baseline schemaVersion %q is not supported (this version of clrsig reads %q; a newer file needs a newer clrsig)", b.SchemaVersion, BaselineSchemaVersion)
	}
	for i, e := range b.Findings {
		if e.ID == "" || e.Operation == "" {
			return nil, fmt.Errorf("baseline finding %d needs an id and an operation", i+1)
		}
	}
	return &b, nil
}

// Marshal writes the baseline in the format of filename's extension.
func (b *Baseline) Marshal(filename string) ([]byte, error) {
	if isJSONFile(filename) {
		out, err := json.MarshalIndent(b, "", "  ")
		return append(out, '\n'), err
	}
	return yaml.Marshal(b)
}

// WriteFile saves the baseline atomically: a temporary file next to it, then a rename.
func (b *Baseline) WriteFile(path string) error {
	data, err := b.Marshal(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Apply returns the report without the findings the baseline accepts: those are counted in
// Accepted, and the verdict is for the findings that remain. The entries of the baseline that no
// longer match a finding are returned as fixed. The report given is not changed.
func (b *Baseline) Apply(r *Report) (kept *Report, fixed []BaselineEntry) {
	known := map[string]bool{}
	for _, e := range b.Findings {
		known[e.key()] = true
	}
	out := *r
	out.Findings = nil
	out.Operations = append([]Operation(nil), r.Operations...)
	byOp := map[string]int{}
	found := map[string]bool{}
	for _, f := range r.Findings {
		k := BaselineEntry{ID: f.ID, Operation: f.Operation, Where: f.Where}.key()
		found[k] = true
		if known[k] {
			out.Accepted++
			continue
		}
		out.Findings = append(out.Findings, f)
		byOp[f.Operation]++
	}
	for i := range out.Operations {
		out.Operations[i].Findings = byOp[out.Operations[i].Operation]
	}
	out.Baselined = true
	out.Verdict = verdictOf(&out)
	for _, e := range b.Findings {
		if !found[e.key()] {
			fixed = append(fixed, e)
		}
	}
	return &out, fixed
}
