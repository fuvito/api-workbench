package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// The calls of a saved agent: Agent Interoperability, Invocation & Execution.

// AgentCallIO is a call on screen. Input is JSON, as typed.
type AgentCallIO struct {
	Tool       string `json:"tool"`
	Input      string `json:"input"`
	Expect     string `json:"expect"`
	Contains   string `json:"contains"`
	WrongInput bool   `json:"wrongInput"`
}

type AgentCallsOutput struct {
	Address string          `json:"address"`
	Calls   []AgentCallIO   `json:"calls"`
	Report  *interop.Report `json:"report,omitempty"`
	Error   string          `json:"error,omitempty"`
}

func callsOf(calls []agentfile.Call) []AgentCallIO {
	out := []AgentCallIO{}
	for _, c := range calls {
		input := []byte("{}")
		if len(c.Input) > 0 {
			input, _ = json.Marshal(c.Input)
		}
		expect := c.Expect
		if expect == "" {
			expect = agentfile.ExpectSuccess
		}
		out = append(out, AgentCallIO{Tool: c.Tool, Input: string(input), Expect: expect, Contains: c.Contains, WrongInput: c.WrongInput})
	}
	return out
}

// numbers makes whole numbers whole again, so that they are written to the file as numbers.
func numbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return n
		}
		if f, err := t.Float64(); err == nil && !math.IsInf(f, 0) {
			return f
		}
		return t.String()
	case map[string]any:
		for k, item := range t {
			t[k] = numbers(item)
		}
	case []any:
		for i, item := range t {
			t[i] = numbers(item)
		}
	}
	return v
}

func fileCalls(calls []AgentCallIO) ([]agentfile.Call, error) {
	out := []agentfile.Call{}
	for i, c := range calls {
		input := map[string]any{}
		if text := strings.TrimSpace(c.Input); text != "" {
			decoder := json.NewDecoder(bytes.NewReader([]byte(text)))
			decoder.UseNumber()
			if err := decoder.Decode(&input); err != nil || input == nil || decoder.More() {
				return nil, fmt.Errorf(`call %d (%s): the input is not a JSON object, such as {"id": "1"}`, i+1, c.Tool)
			}
			numbers(input)
		}
		out = append(out, agentfile.Call{Protocol: "mcp", Tool: c.Tool, Input: input, Expect: c.Expect, Contains: c.Contains, WrongInput: c.WrongInput})
	}
	return out, agentfile.ValidateCalls(out)
}

func (s *OverviewService) agent(path string) (*agentfile.File, error) {
	if err := s.ownAgent(path); err != nil {
		return nil, err
	}
	return agentfile.Load(path)
}

// LoadAgentCalls gives the calls of a saved agent. It sends nothing.
func (s *OverviewService) LoadAgentCalls(path string) AgentCallsOutput {
	f, err := s.agent(path)
	if err != nil {
		return AgentCallsOutput{Calls: []AgentCallIO{}, Error: err.Error()}
	}
	return AgentCallsOutput{Address: f.Address, Calls: callsOf(f.Calls)}
}

// SaveAgentCalls writes the calls into the agent file.
func (s *OverviewService) SaveAgentCalls(path string, calls []AgentCallIO) AgentCallsOutput {
	f, err := s.agent(path)
	if err == nil {
		f.Calls, err = fileCalls(calls)
	}
	if err == nil {
		// Write, not Save, which would bring back the calls that were all removed
		err = agentfile.Write(path, *f)
	}
	if err != nil {
		return AgentCallsOutput{Calls: []AgentCallIO{}, Error: err.Error()}
	}
	return s.LoadAgentCalls(path)
}

// RunAgentCalls checks the MCP server of a saved agent and makes the calls given; with none, it
// only reads what the server offers. Replies are shown and not kept.
func (s *OverviewService) RunAgentCalls(path, token string, calls []AgentCallIO) AgentCallsOutput {
	out := AgentCallsOutput{Calls: []AgentCallIO{}}
	fail := func(err error) AgentCallsOutput {
		out.Error = redact.Credentials(err.Error())
		return out
	}
	wanted, err := fileCalls(calls)
	if err != nil {
		return fail(err)
	}
	loaded := s.LoadSavedAgent(path)
	if loaded.Error != "" {
		return fail(fmt.Errorf("%s", loaded.Error))
	}
	ctx, done, err := s.runs.start(s.ctx)
	if err != nil {
		return fail(err)
	}
	defer done()
	loaded.Input.Token = token
	opts, err := s.options(ctx, loaded.Input)
	if err != nil {
		return fail(err)
	}
	report, err := mcpcheck.Run(ctx, mcpcheck.Options{URL: opts.Address, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Calls: wanted})
	if ctx.Err() != nil {
		return fail(fmt.Errorf("the check was cancelled"))
	}
	if err != nil {
		return fail(err)
	}
	out.Address, out.Report = opts.Address, report
	return out
}
