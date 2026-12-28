package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/projectconfig"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/scaffold"
	"github.com/fuvito/api-workbench/packages/core/startspec"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// SpecStartService is "Start from a spec": a workspace made from an OpenAPI spec. What is made is decided in
// the core (startspec); this reads the spec the user named and shows the outcome.
type SpecStartService struct {
	ctx context.Context
	ws  *WorkspaceService
}

func NewSpecStartService(ws *WorkspaceService) *SpecStartService {
	return &SpecStartService{ws: ws}
}

func (s *SpecStartService) setContext(ctx context.Context) { s.ctx = ctx }

func (s *SpecStartService) context() context.Context {
	if s.ctx == nil {
		return context.Background()
	}
	return s.ctx
}

// SpecStartInfoIO is what a spec holds, shown before anything is made.
type SpecStartInfoIO struct {
	Title      string   `json:"title"`
	Version    string   `json:"version"`
	Operations int      `json:"operations"`
	Reads      int      `json:"reads"`
	Servers    []string `json:"servers"`
	// MustCopy is set for an address that holds credentials, so it cannot be kept in the project.
	MustCopy bool   `json:"mustCopy,omitempty"`
	Error    string `json:"error,omitempty"`
}

// SpecCandidateIO is a place where the spec behind a documentation page may be.
type SpecCandidateIO struct {
	Address    string `json:"address"`
	From       string `json:"from"`
	Title      string `json:"title"`
	Version    string `json:"version"`
	Operations int    `json:"operations"`
	Checked    bool   `json:"checked"`
	OtherHost  bool   `json:"otherHost"`
	Example    bool   `json:"example"`
}

// SpecAttemptIO is one request of the search and how it ended.
type SpecAttemptIO struct {
	Address string `json:"address"`
	Result  string `json:"result"`
}

// SpecDiscoveryIO is what the search for the spec behind a page found. The candidates are for the person to
// choose from: nothing is picked here.
type SpecDiscoveryIO struct {
	Candidates []SpecCandidateIO `json:"candidates"`
	Tried      []SpecAttemptIO   `json:"tried"`
	Error      string            `json:"error,omitempty"`
}

// SpecStartInputIO is what the user chose.
type SpecStartInputIO struct {
	// Source is a file path or an http(s) address of the spec.
	Source string `json:"source"`
	Folder string `json:"folder"`
	Server string `json:"server"`
	// Smoke asks for read-only smoke scenarios.
	Smoke bool `json:"smoke"`
	// CopySpec keeps a copy of a spec read from an address.
	CopySpec bool `json:"copySpec"`
	// Description is written into the project file when given.
	Description string `json:"description"`
	// Values are needed values the user gave, by name; a credential as a ${NAME} reference.
	Values map[string]string `json:"values"`
}

// SpecStartNeededIO is a value the requests take that the new environment does not have yet.
type SpecStartNeededIO struct {
	Name   string   `json:"name"`
	Secret bool     `json:"secret"`
	UsedBy []string `json:"usedBy"`
	// EnvName is the process environment variable a credential is read from.
	EnvName string `json:"envName"`
	// Given says that the new environment will hold it.
	Given bool `json:"given"`
}

// SpecStartResultIO is what would be made, or what was made.
type SpecStartResultIO struct {
	Folder   string              `json:"folder"`
	Spec     string              `json:"spec"`
	Requests int                 `json:"requests"`
	Created  []string            `json:"created"`
	Kept     []string            `json:"kept"`
	Needed   []SpecStartNeededIO `json:"needed"`
	// Scenarios are the smoke scenario files, SmokeSteps their steps, and LeftOut the operations
	// that got none.
	Scenarios  []string             `json:"scenarios"`
	SmokeSteps int                  `json:"smokeSteps"`
	LeftOut    []SpecStartLeftOutIO `json:"leftOut"`
	Error      string               `json:"error,omitempty"`
}

// SpecStartLeftOutIO is an operation that got no smoke step, and why.
type SpecStartLeftOutIO struct {
	Operation string `json:"operation"`
	Reason    string `json:"reason"`
}

// PickSpecFile opens a file dialog; empty when cancelled.
func (s *SpecStartService) PickSpecFile() (string, error) {
	return runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Select OpenAPI Specification",
		Filters: []runtime.FileFilter{
			{DisplayName: "OpenAPI Spec (*.yaml, *.yml, *.json)", Pattern: "*.yaml;*.yml;*.json"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

// Inspect reads the spec and says what it holds.
func (s *SpecStartService) Inspect(source string) SpecStartInfoIO {
	out := SpecStartInfoIO{Servers: []string{}}
	src, err := startspec.Read(s.context(), source)
	if err == nil {
		var info startspec.Info
		if info, err = startspec.Inspect(src); err == nil {
			out.Title, out.Version, out.Operations, out.Reads = info.Title, info.Version, info.Operations, info.Reads
			out.Servers = append(out.Servers, info.Servers...)
			out.MustCopy = src.URL != "" && !startspec.Keepable(src.URL)
		}
	}
	if err != nil {
		out.Error = err.Error()
	}
	return out
}

// FindSpecBehindPage looks for the spec file behind a documentation page (Swagger UI, ReDoc and the like). It
// lists what it found and picks nothing.
func (s *SpecStartService) FindSpecBehindPage(address string) SpecDiscoveryIO {
	out := SpecDiscoveryIO{Candidates: []SpecCandidateIO{}, Tried: []SpecAttemptIO{}}
	found, err := openapi.FindSpecCandidates(s.context(), nil, address)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	for _, c := range found.Candidates {
		out.Candidates = append(out.Candidates, SpecCandidateIO{
			Address: c.Address, From: c.From, Title: c.Title, Version: c.Version, Operations: c.Operations,
			Checked: c.Checked, OtherHost: c.OtherHost, Example: c.Example,
		})
	}
	for _, a := range found.Tried {
		out.Tried = append(out.Tried, SpecAttemptIO{Address: a.Address, Result: a.Result})
	}
	return out
}

// Preview says what Create would make and keep. It writes nothing.
func (s *SpecStartService) Preview(input SpecStartInputIO) SpecStartResultIO {
	return s.run(input, true)
}

// Create makes the workspace. A file that is there already is kept. The local environment becomes the one
// the app uses when the folder is opened, unless the folder has a remembered choice.
func (s *SpecStartService) Create(input SpecStartInputIO) SpecStartResultIO {
	out := s.run(input, false)
	if out.Error != "" {
		return out
	}
	if input.Description != "" {
		if err := projectconfig.SetDescription(out.Folder, input.Description); err != nil {
			out.Error = redact.Credentials(err.Error())
			return out
		}
	}
	if s.ws == nil || isTempWorkspace(out.Folder) {
		return out
	}
	s.ws.rememberLocation(out.Folder)
	if _, chosen := s.ws.workspaceEnvs[out.Folder]; !chosen {
		if s.ws.workspaceEnvs == nil {
			s.ws.workspaceEnvs = map[string]string{}
		}
		s.ws.workspaceEnvs[out.Folder] = filepath.Join("environments", "local.yaml")
		s.ws.persistConfig()
	}
	return out
}

func (s *SpecStartService) run(input SpecStartInputIO, dryRun bool) SpecStartResultIO {
	out := SpecStartResultIO{Created: []string{}, Kept: []string{}, Needed: []SpecStartNeededIO{}, Scenarios: []string{}, LeftOut: []SpecStartLeftOutIO{}}
	fail := func(err error) SpecStartResultIO {
		out.Error = err.Error()
		return out
	}
	folder := strings.TrimSpace(input.Folder)
	if folder != "" {
		folder = filepath.Clean(folder)
	}
	out.Folder = folder
	if info, err := os.Stat(folder); folder != "" && err == nil && !info.IsDir() {
		return fail(fmt.Errorf("%s is a file, not a folder", folder))
	}
	if folder != "" && !filepath.IsAbs(folder) {
		return fail(fmt.Errorf("%s is not a full folder path", folder))
	}
	src, err := startspec.Read(s.context(), input.Source)
	if err != nil {
		return fail(err)
	}
	plan, err := startspec.Build(src, startspec.Options{Server: input.Server, Smoke: input.Smoke, Folder: folder, CopySpec: input.CopySpec, Values: input.Values})
	if err != nil {
		return fail(err)
	}
	made, err := startspec.Apply(folder, plan, dryRun)
	out.Spec, out.Requests = plan.Spec, plan.Requests
	out.Created = append(out.Created, made.Created...)
	out.Kept = append(out.Kept, made.Kept...)
	out.Scenarios, out.SmokeSteps = append(out.Scenarios, plan.Scenarios...), plan.SmokeSteps
	for _, l := range plan.LeftOut {
		out.LeftOut = append(out.LeftOut, SpecStartLeftOutIO(l))
	}
	for _, v := range plan.Needed {
		out.Needed = append(out.Needed, SpecStartNeededIO{Name: v.Name, Secret: v.Secret, UsedBy: append([]string{}, v.UsedBy...), EnvName: scaffold.ProcessName(v.Name), Given: input.Values[v.Name] != ""})
	}
	if err != nil {
		return fail(err)
	}
	return out
}
