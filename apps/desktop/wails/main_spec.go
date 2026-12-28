package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/projectconfig"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/startspec"
)

// MainSpecIO is the spec a workspace names as its main one: spec: of its project file.
type MainSpecIO struct {
	// Written is the value as the project file has it, "" when the workspace names none.
	Written string `json:"written"`
	// Spec is what the pages choose: the full path of the file, or the address.
	Spec    string `json:"spec"`
	Address bool   `json:"address"`
	// Missing is set for a file that is not there.
	Missing bool   `json:"missing,omitempty"`
	Error   string `json:"error,omitempty"`
}

// GetMainSpec reads the main spec of the open workspace. Having none is not an error.
func (s *ConformanceService) GetMainSpec() MainSpecIO {
	ws := s.ws.GetWorkspacePath()
	if ws == "" {
		return MainSpecIO{}
	}
	path, err := projectconfig.InFolder(ws)
	if err != nil || path == "" {
		return MainSpecIO{Error: errorText(err)}
	}
	cfg, err := projectconfig.Load(path)
	if err != nil {
		return MainSpecIO{Error: redact.Credentials(err.Error())}
	}
	out := MainSpecIO{Written: cfg.Spec, Spec: cfg.Spec, Address: isAddress(cfg.Spec)}
	if cfg.Spec == "" || out.Address {
		return out
	}
	if !filepath.IsAbs(out.Spec) {
		out.Spec = filepath.Join(cfg.Dir(), filepath.FromSlash(cfg.Spec))
	}
	if !pathInside(ws, out.Spec) {
		return MainSpecIO{Written: cfg.Spec, Error: "it is outside the workspace, so the app does not read it"}
	}
	if _, err := os.Stat(out.Spec); err != nil {
		out.Missing = true
	}
	return out
}

// SetMainSpec names spec, a file inside the workspace or an address, as the main spec, or removes
// the name when spec is empty.
func (s *ConformanceService) SetMainSpec(spec string) MainSpecIO {
	ws := s.ws.GetWorkspacePath()
	if ws == "" {
		return MainSpecIO{Error: "open a workspace first"}
	}
	value := strings.TrimSpace(spec)
	switch {
	case value == "":
	case isAddress(value):
		if !startspec.Keepable(value) {
			return MainSpecIO{Error: "the address holds credentials, which are not written into a project file"}
		}
	default:
		if !pathInside(ws, value) {
			return MainSpecIO{Error: "the main spec must be a file inside the workspace: copy it there first"}
		}
		if info, err := os.Stat(value); err != nil || info.IsDir() {
			return MainSpecIO{Error: fmt.Sprintf("there is no file %s", value)}
		}
		rel, err := filepath.Rel(ws, value)
		if err != nil {
			return MainSpecIO{Error: err.Error()}
		}
		value = filepath.ToSlash(rel)
	}
	if err := projectconfig.SetSpec(ws, value); err != nil {
		return MainSpecIO{Error: redact.Credentials(err.Error())}
	}
	return s.GetMainSpec()
}

// MainSpecForScenario is the main spec as a scenario names it: the address, or the file relative to
// the scenario. It is "" when the workspace has none.
func (s *ConformanceService) MainSpecForScenario(scenarioPath string) string {
	main := s.GetMainSpec()
	if main.Spec == "" || main.Address || main.Missing {
		if main.Address {
			return main.Spec
		}
		return ""
	}
	dir := filepath.Join(s.ws.GetWorkspacePath(), "scenarios")
	if scenarioPath != "" {
		dir = filepath.Dir(scenarioPath)
	}
	rel, err := filepath.Rel(dir, main.Spec)
	if err != nil {
		return filepath.ToSlash(main.Spec)
	}
	return filepath.ToSlash(rel)
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return redact.Credentials(err.Error())
}
