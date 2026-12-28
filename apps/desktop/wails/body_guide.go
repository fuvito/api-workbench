package main

import (
	"os"

	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/variables"
)

// BodyFieldIO is one field the spec names for a request body.
type BodyFieldIO struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// BodyGuideIO is what the Body tab says about the request from the workspace's main spec.
type BodyGuideIO struct {
	// Show is false when there is nothing to say: no main spec, or one that is not OpenAPI 3.
	Show     bool          `json:"show"`
	Found    bool          `json:"found"`
	Method   string        `json:"method"`
	Path     string        `json:"path"`
	Declares bool          `json:"declares"`
	Fields   []BodyFieldIO `json:"fields"`
	Shapes   bool          `json:"shapes"`
	Unknown  []string      `json:"unknown"`
	Problems []string      `json:"problems"`
	Unfilled []string      `json:"unfilled"`
	Error    string        `json:"error,omitempty"`
}

// bodySpec is the main spec as last read, so that typing does not read it again.
type bodySpec struct {
	key  string
	spec *openapi.Spec
	text specText
}

// mainBodySpec reads the main spec of the workspace: a file again when it changed, an address once.
func (s *ConformanceService) mainBodySpec() (bodySpec, string) {
	main := s.GetMainSpec()
	if main.Spec == "" || main.Missing || main.Error != "" {
		return bodySpec{}, ""
	}
	key := s.ws.GetWorkspacePath() + "\x00" + main.Spec
	if !main.Address {
		info, err := os.Stat(main.Spec)
		if err != nil {
			return bodySpec{}, ""
		}
		key += "\x00" + info.ModTime().String()
	}
	s.mu.Lock()
	held := s.body
	s.mu.Unlock()
	if held.key == key {
		return held, ""
	}
	if !main.Address {
		if data, err := os.ReadFile(main.Spec); err != nil || openapi.IsSwagger2(data) {
			return bodySpec{}, ""
		}
	}
	got, err := s.readConformSpec(main.Spec)
	if err != nil {
		return bodySpec{}, "The main spec cannot be read: " + errorText(err)
	}
	held = bodySpec{key: key, spec: got.spec, text: got.text}
	s.mu.Lock()
	s.body = held
	s.mu.Unlock()
	return held, ""
}

// CheckBody says what the main spec asks of the body of this request, filled in as it would be sent.
// Nothing is sent.
func (s *ConformanceService) CheckBody(input RequestInput) BodyGuideIO {
	out := BodyGuideIO{Fields: []BodyFieldIO{}, Unknown: []string{}, Problems: []string{}, Unfilled: []string{}}
	held, problem := s.mainBodySpec()
	if problem != "" {
		out.Show, out.Error = true, problem
	}
	if held.spec == nil {
		return out
	}
	req, err := inputToDomain(input)
	if err != nil {
		return out
	}
	env := s.ws.ActiveEnvironment()
	guide := held.spec.GuideBody(variables.NewResolver(env).InterpolateRequest(req))
	out.Show = true
	out.Found, out.Method, out.Path, out.Declares, out.Shapes = guide.Found, guide.Method, guide.Path, guide.Declares, guide.Shapes
	for _, f := range guide.Fields {
		out.Fields = append(out.Fields, BodyFieldIO(f))
	}
	out.Unknown = append(out.Unknown, guide.Unknown...)
	out.Problems = append(out.Problems, guide.Problems...)
	out.Unfilled = append(out.Unfilled, guide.Unfilled...)
	return out
}

// ViewBodySpec shows the operation the Body tab speaks about.
func (s *ConformanceService) ViewBodySpec(method, path string) SpecViewIO {
	held, problem := s.mainBodySpec()
	if held.spec == nil {
		if problem == "" {
			problem = "the workspace has no main spec that can be read"
		}
		return SpecViewIO{Error: problem}
	}
	return s.show(held.text, openapi.Place{Method: method, Path: path}, "")
}
