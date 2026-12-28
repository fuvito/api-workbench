package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/startspec"
)

// SpecPlaceIO names the part of a spec a message is about.
type SpecPlaceIO struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	// Part and Where are those of a conformance finding.
	Part  string `json:"part"`
	Where string `json:"where"`
	// Component is a place such as components.schemas.Pet, as the Spec Report writes it.
	Component string `json:"component"`
	// Pointer is the field of a body a finding is about, as a JSON pointer.
	Pointer string `json:"pointer"`
}

type SpecRefIO struct {
	Line   int    `json:"line"`
	Ref    string `json:"ref"`
	Target int    `json:"target"`
}

type SpecOperationIO struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
}

// SpecFieldIO is one row of the structured view.
type SpecFieldIO struct {
	Name     string        `json:"name"`
	Type     string        `json:"type"`
	Required bool          `json:"required"`
	Ref      string        `json:"ref,omitempty"`
	Marked   bool          `json:"marked,omitempty"`
	Children []SpecFieldIO `json:"children,omitempty"`
}

type SpecSectionIO struct {
	Title  string        `json:"title"`
	Marked bool          `json:"marked,omitempty"`
	Open   bool          `json:"open,omitempty"`
	Fields []SpecFieldIO `json:"fields"`
}

func specFieldsIO(fields []openapi.Field) []SpecFieldIO {
	out := make([]SpecFieldIO, len(fields))
	for i, f := range fields {
		out[i] = SpecFieldIO{Name: f.Name, Type: f.Type, Required: f.Required, Ref: f.Ref, Marked: f.Marked}
		if len(f.Children) > 0 {
			out[i].Children = specFieldsIO(f.Children)
		}
	}
	return out
}

// SpecViewIO is what the Spec panel draws.
type SpecViewIO struct {
	Name        string            `json:"name"`
	Title       string            `json:"title"`
	Lines       []string          `json:"lines"`
	First       int               `json:"first"`
	MarkFrom    int               `json:"markFrom"`
	MarkTo      int               `json:"markTo"`
	Note        string            `json:"note"`
	Reformatted bool              `json:"reformatted"`
	Refs        []SpecRefIO       `json:"refs"`
	Operations  []SpecOperationIO `json:"operations"`
	Sections    []SpecSectionIO   `json:"sections"`
	Error       string            `json:"error,omitempty"`
}

const changedSinceRun = "The spec may have changed since this run."

// specText is a spec that was read, kept so that what is shown is what was used.
type specText struct {
	path, name string
	data       []byte
}

func specViewIO(name string, data []byte, place openapi.Place, note string) SpecViewIO {
	v, err := openapi.ViewSource(data, place)
	if err != nil {
		return SpecViewIO{Name: name, Error: err.Error()}
	}
	out := SpecViewIO{
		Name: name, Title: v.Title, Lines: v.Lines, First: v.First, MarkFrom: v.MarkFrom, MarkTo: v.MarkTo,
		Note: strings.TrimSpace(note + " " + v.Note), Reformatted: v.Reformatted,
		Refs: []SpecRefIO{}, Operations: []SpecOperationIO{}, Sections: []SpecSectionIO{},
	}
	for _, sec := range v.Sections {
		out.Sections = append(out.Sections, SpecSectionIO{Title: sec.Title, Marked: sec.Marked, Open: sec.Open, Fields: specFieldsIO(sec.Fields)})
	}
	for _, r := range v.Refs {
		out.Refs = append(out.Refs, SpecRefIO(r))
	}
	for _, o := range v.Operations {
		out.Operations = append(out.Operations, SpecOperationIO(o))
	}
	return out
}

func (p SpecPlaceIO) place() openapi.Place {
	return openapi.Place{Method: p.Method, Path: p.Path, Status: p.Status, Part: p.Part, Where: p.Where, Component: p.Component, Pointer: openapi.PointerSteps(p.Pointer)}
}

// show makes the view and remembers its text, so a reference in it can be followed.
func (s *ConformanceService) show(text specText, place openapi.Place, note string) SpecViewIO {
	s.mu.Lock()
	s.viewed = text
	s.mu.Unlock()
	return specViewIO(text.name, text.data, place, note)
}

// ViewRunSpec shows the part of the spec a failure of a conformance run is about, from the text
// that run used. The file is read again only when that text is no longer held.
func (s *ConformanceService) ViewRunSpec(specPath string, place SpecPlaceIO) SpecViewIO {
	s.mu.Lock()
	text := s.ran
	s.mu.Unlock()
	note := ""
	if text.path != specPath || text.data == nil {
		if isAddress(specPath) {
			return SpecViewIO{Error: "run the check again to see the spec it used"}
		}
		if !s.wasPicked(specPath) {
			if err := s.insideWorkspace("spec", specPath); err != nil {
				return SpecViewIO{Error: err.Error()}
			}
		}
		data, err := os.ReadFile(specPath)
		if err != nil {
			return SpecViewIO{Error: fmt.Sprintf("reading spec: %v", err)}
		}
		text, note = specText{path: specPath, name: filepath.Base(specPath), data: data}, changedSinceRun
	}
	return s.show(text, place.place(), note)
}

// ViewReportSpec shows the part of the spec a finding of the Spec Report shown is about.
func (s *ConformanceService) ViewReportSpec(place SpecPlaceIO) SpecViewIO {
	s.mu.Lock()
	shown := s.shown
	s.mu.Unlock()
	if shown.data == nil {
		return SpecViewIO{Error: "read the report again: the spec it was made from is no longer held"}
	}
	return s.show(specText{name: shown.name, data: shown.data}, place.place(), "")
}

// ViewAgentSpec shows the operation a finding of the Agent Readiness report shown is about.
func (s *ConformanceService) ViewAgentSpec(place SpecPlaceIO) SpecViewIO {
	s.mu.Lock()
	shown := s.shownAgent
	s.mu.Unlock()
	if shown.data == nil {
		return SpecViewIO{Error: "check readiness again: the spec the report was made from is no longer held"}
	}
	return s.show(specText{name: shown.name, data: shown.data}, place.place(), "")
}

// ViewResultSpec shows the part of the spec a failed check of a scenario run is about, from the
// text that run used. A spec at an address is not fetched again for this.
func (s *ConformanceService) ViewResultSpec(scenarioPath, specFile string, place SpecPlaceIO) SpecViewIO {
	if held, ok := s.ws.runSpecs.Load(scenarioPath); ok {
		if text := held.(specText); text.path == specFile {
			return s.show(text, place.place(), "")
		}
	}
	if isAddress(specFile) {
		return SpecViewIO{Error: "run the scenario again to see the spec it was checked against"}
	}
	return s.viewSpecFile(scenarioPath, specFile, place.place(), changedSinceRun)
}

// ViewCoverageSpec shows an operation of the spec file that coverage is counted against.
func (s *ConformanceService) ViewCoverageSpec(specFile string, place SpecPlaceIO) SpecViewIO {
	note := ""
	if isAddress(specFile) {
		// no copy is kept, so it is read when asked for, and the reader is told so
		note = "Read from the address now. It may have changed since the runs."
	}
	return s.viewSpecFile("", specFile, place.place(), note)
}

func isAddress(spec string) bool {
	return strings.HasPrefix(spec, "http://") || strings.HasPrefix(spec, "https://")
}

// ViewSpecRef follows a reference in the spec shown last.
func (s *ConformanceService) ViewSpecRef(ref string) SpecViewIO {
	s.mu.Lock()
	text := s.viewed
	s.mu.Unlock()
	return specViewIO(text.name, text.data, openapi.Place{Ref: ref}, "")
}

// ViewSpecFields gives the fields of a referenced part of the spec shown last, for a reference
// opened in the structured view.
func (s *ConformanceService) ViewSpecFields(ref string) []SpecFieldIO {
	s.mu.Lock()
	text := s.viewed
	s.mu.Unlock()
	return specFieldsIO(openapi.ViewFields(text.data, ref))
}

// ViewCliSpec shows the spec a command built by the CLI Command Builder would read: an address, or
// a file named from the folder the command is run from.
func (s *ConformanceService) ViewCliSpec(value, runFrom string) SpecViewIO {
	value = strings.TrimSpace(value)
	if value != "" && !isAddress(value) && !filepath.IsAbs(value) {
		value = filepath.Join(runFrom, value)
	}
	return s.ViewSpec(SpecSourceIO{SpecPath: value})
}

// ViewSpec shows a whole spec, read under the rules of the Spec Report.
func (s *ConformanceService) ViewSpec(source SpecSourceIO) SpecViewIO {
	name, data, _, err := s.readSource(source)
	if err != nil {
		return SpecViewIO{Error: redact.Credentials(err.Error())}
	}
	return s.show(specText{name: name, data: data}, openapi.Place{}, "")
}

// ViewScenarioSpec shows the spec named in a scenario's spec field, saved or not, read as a run of
// that scenario reads it.
func (s *ConformanceService) ViewScenarioSpec(scenarioPath, specFile string) SpecViewIO {
	return s.viewSpecFile(scenarioPath, specFile, openapi.Place{}, "")
}

// viewSpecFile reads a spec as a scenario names it: an address, or a file beside the scenario.
func (s *ConformanceService) viewSpecFile(scenarioPath, specFile string, place openapi.Place, note string) SpecViewIO {
	dir := ""
	if scenarioPath != "" {
		if err := s.insideWorkspace("scenario", scenarioPath); err != nil {
			return SpecViewIO{Error: err.Error()}
		}
		dir = filepath.Dir(scenarioPath)
	} else if ws := s.ws.GetWorkspacePath(); ws != "" {
		dir = filepath.Join(ws, "scenarios")
	}
	data, _, err := loadSpecBytes(strings.TrimSpace(specFile), dir)
	if err != nil {
		return SpecViewIO{Error: redact.Credentials(fmt.Sprintf("reading specFile %q: %v", specFile, err))}
	}
	return s.show(specText{name: redact.Credentials(specFile), data: data}, place, note)
}

// ViewSpec shows the whole spec a workspace is about to be made from, read as Read spec reads it.
func (s *SpecStartService) ViewSpec(source string) SpecViewIO {
	source = strings.TrimSpace(source)
	read, err := startspec.Read(s.context(), source)
	if err != nil {
		return SpecViewIO{Error: redact.Credentials(fmt.Sprintf("reading spec: %v", err))}
	}
	return specViewIO(redact.Credentials(filepath.Base(source)), read.Data, openapi.Place{}, "")
}
