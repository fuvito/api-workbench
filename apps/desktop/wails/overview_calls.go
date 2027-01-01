package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/invoke"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// The calls of a saved agent: Agent Interoperability, Invocation & Execution.

// AgentCallIO is a call on screen. Input is JSON, as typed.
type AgentCallIO struct {
	Protocol string `json:"protocol"`
	// Name is the tool, operation or method; empty for an A2A message.
	Name       string `json:"name"`
	Input      string `json:"input"`
	Expect     string `json:"expect"`
	Contains   string `json:"contains"`
	WrongInput bool   `json:"wrongInput"`
	// ChangesData marks a REST call that is not GET or HEAD.
	ChangesData bool `json:"changesData"`
	// Again sends a call that succeeded a second time, and Same names the field that must not change.
	Again          bool   `json:"again"`
	Same           string `json:"same"`
	IdempotencyKey bool   `json:"idempotencyKey"`
	// Cancel cancels the task an A2A message starts.
	Cancel bool `json:"cancel"`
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
		out = append(out, AgentCallIO{Protocol: c.Protocol, Name: c.Tool + c.Operation, Input: string(input), Expect: expect, Contains: c.Contains, WrongInput: c.WrongInput, ChangesData: c.ChangesData, Again: c.Again, Same: c.Same, IdempotencyKey: c.IdempotencyKey, Cancel: c.Cancel})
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
				return nil, fmt.Errorf(`call %d (%s): the input is not a JSON object, such as {"id": "1"}`, i+1, c.Name)
			}
			numbers(input)
		}
		call := agentfile.Call{Protocol: c.Protocol, Input: input, Expect: c.Expect, Contains: c.Contains, WrongInput: c.WrongInput, ChangesData: c.ChangesData,
			Again: c.Again, Same: strings.TrimSpace(c.Same), IdempotencyKey: c.IdempotencyKey, Cancel: c.Cancel}
		switch c.Protocol {
		case "mcp":
			call.Tool = c.Name
		case "rest", "grpc":
			call.Operation = c.Name
		}
		out = append(out, call)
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

// RunAgentCalls makes the calls given, and no other. Replies are shown and not kept.
func (s *OverviewService) RunAgentCalls(path, token string, calls []AgentCallIO) AgentCallsOutput {
	wanted, err := fileCalls(calls)
	if err != nil {
		return AgentCallsOutput{Calls: []AgentCallIO{}, Error: redact.Credentials(err.Error())}
	}
	return s.invoke(path, token, func(ctx context.Context, opts invoke.Options) (*interop.Report, error) {
		opts.Calls = wanted
		return invoke.Run(ctx, opts)
	})
}

// ListAgentOperations reads what a protocol of a saved agent offers. Nothing is called.
func (s *OverviewService) ListAgentOperations(path, token, protocol string) AgentCallsOutput {
	return s.invoke(path, token, func(ctx context.Context, opts invoke.Options) (*interop.Report, error) {
		return invoke.List(ctx, opts, protocol)
	})
}

func (s *OverviewService) invoke(path, token string, send func(context.Context, invoke.Options) (*interop.Report, error)) AgentCallsOutput {
	out := AgentCallsOutput{Calls: []AgentCallIO{}}
	fail := func(err error) AgentCallsOutput {
		out.Error = appText(redact.Credentials(err.Error()))
		return out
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
	report, err := send(ctx, invoke.Options{Address: opts.Address, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Contract: opts.Contract})
	if ctx.Err() != nil {
		return fail(fmt.Errorf("the check was cancelled"))
	}
	if err != nil {
		return fail(err)
	}
	appReport(report)
	out.Address, out.Report = opts.Address, report
	return out
}
