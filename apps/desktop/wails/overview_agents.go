package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
)

// Saved agents of the workspace: agents/<name>.yaml, the same files clrsig interop --agent runs.

// AgentHeaderIO is a header whose value is in an environment variable.
type AgentHeaderIO struct {
	Name string `json:"name"`
	Env  string `json:"env"`
}

type SavedAgentIO struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

type SavedAgentsOutput struct {
	Agents []SavedAgentIO `json:"agents"`
	// Workspace says that one is open, so that agents can be saved.
	Workspace bool   `json:"workspace"`
	Error     string `json:"error,omitempty"`
}

type SavedAgentOutput struct {
	Path  string        `json:"path"`
	Input OverviewInput `json:"input"`
	Error string        `json:"error,omitempty"`
}

func (s *OverviewService) agentsDir() (string, error) {
	if s.ws.workspacePath == "" {
		return "", fmt.Errorf("open a workspace to save agents")
	}
	return filepath.Join(s.ws.workspacePath, "agents"), nil
}

// ownAgent refuses a path that is not an agent file of this workspace.
func (s *OverviewService) ownAgent(path string) error {
	dir, err := s.agentsDir()
	if err != nil {
		return err
	}
	if filepath.Dir(filepath.Clean(path)) != filepath.Clean(dir) || !isAgentFile(filepath.Base(path)) {
		return fmt.Errorf("%s is not an agent file of this workspace", filepath.Base(path))
	}
	return nil
}

func isAgentFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	return slices.Contains([]string{".yaml", ".yml", ".json"}, ext) && !strings.HasSuffix(stem, ".baseline") && !strings.HasPrefix(name, ".")
}

// ListSavedAgents lists the agent files of the workspace.
func (s *OverviewService) ListSavedAgents() SavedAgentsOutput {
	out := SavedAgentsOutput{Agents: []SavedAgentIO{}}
	dir, err := s.agentsDir()
	if err != nil {
		return out
	}
	out.Workspace = true
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		out.Error = err.Error()
	}
	for _, e := range entries {
		if e.IsDir() || !isAgentFile(e.Name()) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if f, err := agentfile.Load(path); err == nil && f.Name != "" {
			name = f.Name
		}
		out.Agents = append(out.Agents, SavedAgentIO{Path: path, Name: name})
	}
	return out
}

// LoadSavedAgent gives the form of an agent file. It sends nothing and reads no variable.
func (s *OverviewService) LoadSavedAgent(path string) SavedAgentOutput {
	if err := s.ownAgent(path); err != nil {
		return SavedAgentOutput{Error: err.Error()}
	}
	f, err := agentfile.Load(path)
	if err != nil {
		return SavedAgentOutput{Error: err.Error()}
	}
	at := func(p string) string { return agentfile.Resolve(path, p) }
	in := OverviewInput{
		Address: f.Address, ExpectRest: slices.Contains(f.Expect, overview.REST), ExpectWebSocket: slices.Contains(f.Expect, overview.WebSocket), ExpectMcp: slices.Contains(f.Expect, overview.MCP), ExpectA2a: slices.Contains(f.Expect, overview.A2A),
		ExpectGrpc: slices.Contains(f.Expect, overview.GRPC), Spec: at(f.Spec), CAFile: at(f.CAFile), ClientCertFile: at(f.ClientCertFile),
		ClientKeyFile: at(f.ClientKeyFile), ExpectFile: at(f.ToolList), Protos: []string{}, HeaderVars: []AgentHeaderIO{}, TimeoutSeconds: f.TimeoutSeconds,
		AgentPath: path, AgentName: f.Name,
	}
	if in.TimeoutSeconds == 0 {
		in.TimeoutSeconds = 10
	}
	for _, p := range f.Protos {
		in.Protos = append(in.Protos, at(p))
	}
	for _, h := range f.Headers {
		in.HeaderVars = append(in.HeaderVars, AgentHeaderIO{Name: h.Name, Env: h.Env})
	}
	return SavedAgentOutput{Path: path, Input: in}
}

// addHeaderVars adds the headers whose values are in environment variables, under lower case names.
// One that was typed stands in for its variable.
func addHeaderVars(headers map[string]string, vars []AgentHeaderIO) error {
	for _, h := range vars {
		name, env := strings.ToLower(strings.TrimSpace(h.Name)), strings.TrimSpace(h.Env)
		if _, typed := headers[name]; typed || (name == "" && env == "") {
			continue
		}
		value := os.Getenv(env)
		if name == "" || value == "" {
			return fmt.Errorf("header %s: the variable %s is not set for this app; set it and start the app again, or type the value", h.Name, env)
		}
		headers[name] = value
	}
	return nil
}

// fileName makes a file name of the name of an agent.
func agentFileName(name string) string {
	slug := strings.Trim(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return '-'
	}, name), "-")
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	return slug
}

// SaveAgent writes the form as an agent file. A typed token is never written. The file of the
// agent that was opened is replaced; another name is another file, which must not be there yet.
func (s *OverviewService) SaveAgent(in OverviewInput) SavedAgentOutput {
	dir, err := s.agentsDir()
	if err != nil {
		return SavedAgentOutput{Error: err.Error()}
	}
	name := strings.TrimSpace(in.AgentName)
	slug := agentFileName(name)
	if slug == "" {
		return SavedAgentOutput{Error: "give the agent a name"}
	}
	path := filepath.Join(dir, slug+".yaml")
	if old, err := agentfile.Load(in.AgentPath); err == nil && s.ownAgent(in.AgentPath) == nil && agentFileName(old.Name) == slug {
		path = in.AgentPath
	} else if _, err := os.Stat(path); err == nil {
		return SavedAgentOutput{Error: fmt.Sprintf("agents/%s.yaml is there already: open it, or choose another name", slug)}
	}
	// a path inside the workspace is written from the agents folder, so the project can be moved
	from := func(p string) string {
		if p == "" || strings.Contains(p, "://") || !filepath.IsAbs(p) {
			return p
		}
		if rel, err := filepath.Rel(s.ws.workspacePath, p); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return p
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return p
		}
		return filepath.ToSlash(rel)
	}
	f := agentfile.File{
		Name: name, Address: strings.TrimSpace(in.Address), Spec: from(strings.TrimSpace(in.Spec)), CAFile: from(in.CAFile),
		ClientCertFile: from(in.ClientCertFile), ClientKeyFile: from(in.ClientKeyFile), ToolList: from(in.ExpectFile), TimeoutSeconds: in.TimeoutSeconds,
	}
	for _, p := range []struct {
		on   bool
		name string
	}{{in.ExpectRest, overview.REST}, {in.ExpectMcp, overview.MCP}, {in.ExpectWebSocket, overview.WebSocket}, {in.ExpectA2a, overview.A2A}, {in.ExpectGrpc, overview.GRPC}} {
		if p.on {
			f.Expect = append(f.Expect, p.name)
		}
	}
	for _, p := range in.Protos {
		f.Protos = append(f.Protos, from(p))
	}
	for _, h := range in.HeaderVars {
		if h.Name != "" || h.Env != "" {
			f.Headers = append(f.Headers, agentfile.Header{Name: strings.TrimSpace(h.Name), Env: strings.TrimSpace(h.Env)})
		}
	}
	if err := agentfile.Save(path, f); err != nil {
		return SavedAgentOutput{Error: err.Error()}
	}
	return s.LoadSavedAgent(path)
}

// compare adds what changed since the baseline of the saved agent. It reports the agent file when
// the run was of that agent, so that a baseline can be recorded.
func (s *OverviewService) compare(in OverviewInput, report *overview.Report) (string, error) {
	if in.AgentPath == "" || s.ownAgent(in.AgentPath) != nil {
		return "", nil
	}
	f, err := agentfile.Load(in.AgentPath)
	// another address is another agent: its differences would mean nothing
	if err != nil || f.Address != strings.TrimSpace(in.Address) {
		return "", nil
	}
	baseline, err := overview.LoadBaseline(agentfile.BaselinePath(in.AgentPath))
	if err != nil {
		return "", err
	}
	if baseline != nil {
		overview.Compare(baseline, report)
	} else {
		overview.NoBaseline(report)
	}
	return in.AgentPath, nil
}

// SaveAgentBaseline records what the last run of a saved agent found.
func (s *OverviewService) SaveAgentBaseline() SavedAgentOutput {
	s.mu.Lock()
	report, path := s.last, s.lastAgent
	s.mu.Unlock()
	if report == nil || path == "" {
		return SavedAgentOutput{Error: "run the checks of a saved agent first"}
	}
	b, err := overview.Snapshot(report)
	if err != nil {
		return SavedAgentOutput{Error: err.Error()}
	}
	if err := overview.SaveBaseline(agentfile.BaselinePath(path), b); err != nil {
		return SavedAgentOutput{Error: err.Error()}
	}
	return SavedAgentOutput{Path: agentfile.BaselinePath(path)}
}
