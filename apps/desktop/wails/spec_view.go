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
		Refs: []SpecRefIO{}, Operations: []SpecOperationIO{},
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
	return openapi.Place{Method: p.Method, Path: p.Path, Status: p.Status, Part: p.Part, Where: p.Where, Component: p.Component}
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
		if err := s.insideWorkspace("spec", specPath); err != nil {
			return SpecViewIO{Error: err.Error()}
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

// ViewSpecRef follows a reference in the spec shown last.
func (s *ConformanceService) ViewSpecRef(ref string) SpecViewIO {
	s.mu.Lock()
	text := s.viewed
	s.mu.Unlock()
	return specViewIO(text.name, text.data, openapi.Place{Ref: ref}, "")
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
	return s.show(specText{name: redact.Credentials(specFile), data: data}, openapi.Place{}, "")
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
