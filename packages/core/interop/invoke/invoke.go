// Package invoke makes the calls of a saved agent, each through the check of its protocol, and
// gives one report of them.
package invoke

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
	"github.com/fuvito/api-workbench/packages/core/interop/restcheck"
)

// Options says where the calls go. Address is the agent's, as it is saved.
type Options struct {
	Address string
	// Headers go with every protocol; for gRPC they are metadata. Their values are never written.
	Headers  map[string]string
	TLS      executor.TLSFiles
	Timeout  time.Duration
	Contract *grpccheck.Contract
	Calls    []agentfile.Call
	Doing    func(string)
}

// one runs the check of a protocol, with the calls that are its own.
func one(ctx context.Context, opts Options, protocol string, calls []agentfile.Call) (*interop.Report, error) {
	web, grpc, plaintext, err := overview.Endpoints(opts.Address)
	if err != nil {
		return nil, err
	}
	if web == "" && protocol != "grpc" {
		return nil, fmt.Errorf("%s needs a URL, such as https://host/path", protocol)
	}
	switch protocol {
	case "mcp":
		return mcpcheck.Run(ctx, mcpcheck.Options{URL: web, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Calls: calls, Doing: opts.Doing})
	case "rest":
		return restcheck.RunCalls(ctx, httpcheck.Options{Address: web, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Doing: opts.Doing}, calls)
	case "a2a":
		return a2acheck.Run(ctx, a2acheck.Options{Address: web, Headers: opts.Headers, TLS: opts.TLS, Timeout: opts.Timeout, Calls: calls, Doing: opts.Doing})
	case "grpc":
		metadata := map[string]string{}
		for name, value := range opts.Headers {
			metadata[strings.ToLower(name)] = value
		}
		return grpccheck.Run(ctx, grpccheck.Options{Address: grpc, Plaintext: plaintext, TLS: opts.TLS, Timeout: opts.Timeout, Contract: opts.Contract, Metadata: metadata, Calls: calls, Doing: opts.Doing})
	}
	return nil, errors.New("protocol must be mcp, rest, grpc or a2a")
}

// List reads what a protocol of the agent offers. Nothing is called.
func List(ctx context.Context, opts Options, protocol string) (*interop.Report, error) {
	return one(ctx, opts, protocol, nil)
}

// Run makes the calls, and no other. The results are in the order of the calls.
func Run(ctx context.Context, opts Options) (*interop.Report, error) {
	started := time.Now()
	if err := agentfile.ValidateCalls(opts.Calls); err != nil {
		return nil, err
	}
	out := &interop.Report{
		SchemaVersion: interop.SchemaVersion, Target: opts.Address, Protocol: "calls", Encrypted: true,
		NotCovered: []string{"calls you did not name", "whether a reply is right beyond what you expect", "timing and load, and what the agent did inside"},
		Calls:      make([]interop.CallResult, len(opts.Calls)),
	}
	var protocols []string
	for _, c := range opts.Calls {
		if !slices.Contains(protocols, c.Protocol) {
			protocols = append(protocols, c.Protocol)
		}
	}
	steps := make([][]interop.Step, len(opts.Calls))
	for _, protocol := range protocols {
		var calls []agentfile.Call
		var at []int
		for i, c := range opts.Calls {
			if c.Protocol == protocol {
				calls, at = append(calls, c), append(at, i)
			}
		}
		sub, err := one(ctx, opts, protocol, calls)
		if err != nil {
			return nil, err
		}
		out.Encrypted = out.Encrypted && sub.Encrypted
		for n, i := range at {
			if n < len(sub.Calls) {
				out.Calls[i] = sub.Calls[n]
				steps[i] = sub.Calls[n].Steps
				continue
			}
			// the check stopped before the calls: say why for each
			why := sub.Words
			for _, s := range sub.Steps {
				if s.Status == interop.Failed {
					why = s.Detail
					break
				}
			}
			name := opts.Calls[i].Tool + opts.Calls[i].Operation
			if protocol == "a2a" {
				name = "message"
			}
			c := interop.NewCall(&interop.Report{}, protocol, name, opts.Calls[i].Expect, func(s string) string { return s })
			c.Add(interop.Failed, "CS-CALL-001", "not called: "+why, "Nothing is known about this call.", "Run the check of the protocol to see what stops it.")
			out.Calls[i], steps[i] = c.Result, c.Result.Steps
		}
	}
	failed, warned, unchecked := 0, 0, 0
	for i, c := range out.Calls {
		out.Steps = append(out.Steps, steps[i]...)
		switch c.Status {
		case interop.Failed:
			failed++
		case interop.Warned:
			warned++
		case interop.NotChecked:
			unchecked++
		}
	}
	out.Verdict = "called"
	out.Words = fmt.Sprintf("%d call(s): %d passed, %d with warnings, %d failed", len(out.Calls), len(out.Calls)-failed-warned-unchecked, warned, failed)
	if unchecked > 0 {
		out.Words += fmt.Sprintf(", %d not checked", unchecked)
		out.CouldNotCheck = true
	}
	out.Scope = interop.ScopeLine(started, slices.Collect(maps.Keys(opts.Headers)), opts.TLS.ClientCertFile != "", "protocols "+strings.Join(protocols, ", "))
	return out, ctx.Err()
}
