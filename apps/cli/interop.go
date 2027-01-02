package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
	"github.com/fuvito/api-workbench/packages/core/interop/invoke"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
)

func interopCmd() *cobra.Command {
	var out interopOutput
	var headerFlags, headerEnv, expect []string
	var spec, agent string
	var writeBaseline, calls, showReply, allowWrites bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "interop <address>",
		Short: "Run every Agent Interoperability check on one agent (experimental)",
		Long: `Part of Agent Interoperability. Give the agent once, as https://host/path or host:port, and every
check that applies runs: REST, MCP and WebSocket at the URL, gRPC at its host and port, A2A from the
agent card of that host, and Agent readiness when --spec names an OpenAPI spec. One report comes back, with a verdict and summary first. No tool and no
method is called.

A protocol that does not answer is listed and not counted, unless --expect-protocol names it.
Any web server answers HTTP, so REST is counted when a spec is found, when JSON is all that answers,
or when it is expected. Headers go to REST, MCP, WebSocket and A2A, and to gRPC only when gRPC is expected or the address is host:port.

--calls makes the calls listed in the agent file, and no other: MCP tools, REST operations, gRPC
methods and A2A messages. It does not run the other checks or compare with the baseline: run the
command a second time without it for those. A call can change data: list only what you mean to run. A REST call
other than GET and HEAD needs changesData: true in the file and --allow-writes.

--agent runs a saved agent: a file with the address, what must answer and the names of the
variables that hold its headers, never their values. --write-baseline records what was found beside
the file (orders.yaml gives orders.baseline.yaml); later runs say what changed since. A dropped
version, a tool that is gone or asks for more, or access that became open is a failure. What was
already there when it was recorded is still reported and still counts.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  a finding, or access was refused so it could not be checked
  2  nothing could be tried: the command, a file or a variable was wrong`,
		Args: func(cmd *cobra.Command, args []string) error {
			if agent == "" {
				return cobra.ExactArgs(1)(cmd, args)
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := out.check("interop")
			if err != nil {
				return err
			}
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be more than 0")
			}
			if calls {
				if agent == "" || writeBaseline {
					return fmt.Errorf("--calls goes with --agent, and without --write-baseline")
				}
				return runCalls(cmd, out, failOn, agent, &timeout, showReply, allowWrites)
			}
			if showReply || allowWrites {
				return fmt.Errorf("--show-reply and --allow-writes go with --calls")
			}
			var opts overview.Options
			if agent != "" {
				for _, name := range []string{"header", "header-env", "expect-protocol", "spec"} {
					if cmd.Flags().Changed(name) {
						return fmt.Errorf("--%s goes without --agent: the agent file holds it", name)
					}
				}
				if opts, err = agentOptions(cmd, agent, &timeout); err != nil {
					return fmt.Errorf("--agent: %w", err)
				}
			} else {
				if writeBaseline {
					return fmt.Errorf("--write-baseline goes with --agent")
				}
				headers, err := namedValues("header", "--header", "--header-env", headerFlags, headerEnv)
				if err != nil {
					return err
				}
				opts = overview.Options{Address: args[0], Headers: headers, Expect: expect, TLS: effectiveTLS(), Timeout: timeout, ClrsigVersion: version}
				if spec != "" {
					if opts.Spec, opts.SpecFormat, err = fetchSpec(spec); err != nil {
						return fmt.Errorf("--spec: %w", err)
					}
					opts.SpecName = spec
				}
			}
			var baseline *overview.Baseline
			if agent != "" && !writeBaseline {
				if baseline, err = overview.LoadBaseline(agentfile.BaselinePath(agent)); err != nil {
					return err
				}
			}
			wait := startBusy("clrsig interop")
			opts.Doing = func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, timeout)) }
			report, err := overview.Run(cmd.Context(), opts)
			wait.stop()
			if err != nil {
				return err
			}
			if baseline != nil {
				overview.Compare(baseline, report)
			} else if agent != "" && !writeBaseline {
				overview.NoBaseline(report)
			}
			var text strings.Builder
			switch strings.ToLower(out.format) {
			case "markdown":
				text.WriteString(report.Markdown())
			case "json":
				enc := json.NewEncoder(&text)
				enc.SetIndent("", "  ")
				err = enc.Encode(report)
			default:
				err = writeOverviewText(&text, report)
			}
			if err != nil {
				return err
			}
			if err := writeReport(cmd, out.file, []byte(text.String())); err != nil {
				return err
			}
			if writeBaseline {
				return recordBaseline(cmd, agent, report)
			}
			if report.Fails(failOn) {
				return &exitError{1}
			}
			return nil
		},
	}
	out.flags(cmd)
	cmd.Flags().StringArrayVar(&headerFlags, "header", nil, "a header to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&headerEnv, "header-env", nil, "a header whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().StringArrayVar(&expect, "expect-protocol", nil, "a protocol that must answer: rest, mcp, websocket, grpc or a2a; repeat for more")
	cmd.Flags().StringVar(&spec, "spec", "", "an OpenAPI spec, a file or an address, for Agent readiness")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	cmd.Flags().StringVar(&agent, "agent", "", "run the saved agent of this file")
	cmd.Flags().BoolVar(&writeBaseline, "write-baseline", false, "record what was found, to compare later runs with")
	cmd.Flags().BoolVar(&calls, "calls", false, "make the calls listed in the saved agent, without the other checks or the baseline")
	cmd.Flags().BoolVar(&showReply, "show-reply", false, "put the replies of --calls in the report")
	cmd.Flags().BoolVar(&allowWrites, "allow-writes", false, "let --calls make the REST calls marked changesData")
	return cmd
}

// agentOptions reads a saved agent. Its paths are relative to its folder.
func agentOptions(cmd *cobra.Command, path string, timeout *time.Duration) (overview.Options, error) {
	var opts overview.Options
	f, err := agentfile.Load(path)
	if err != nil {
		return opts, err
	}
	if f.TimeoutSeconds > 0 && !cmd.Flags().Changed("timeout") {
		*timeout = time.Duration(f.TimeoutSeconds) * time.Second
	}
	opts = overview.Options{Address: f.Address, Expect: f.Expect, Timeout: *timeout, ClrsigVersion: version, Headers: map[string]string{}, TLS: effectiveTLS()}
	for _, h := range f.Headers {
		value := os.Getenv(h.Env)
		if value == "" {
			return opts, fmt.Errorf("header %s: the variable %s is not set", h.Name, h.Env)
		}
		opts.Headers[h.Name] = value
	}
	for _, p := range []struct{ from, to *string }{{&f.CAFile, &opts.TLS.CAFile}, {&f.ClientCertFile, &opts.TLS.ClientCertFile}, {&f.ClientKeyFile, &opts.TLS.ClientKeyFile}} {
		if *p.from != "" {
			*p.to = agentfile.Resolve(path, *p.from)
		}
	}
	var protos []string
	for _, p := range f.Protos {
		protos = append(protos, agentfile.Resolve(path, p))
	}
	if opts.Contract, err = grpccheck.LoadContract(cmd.Context(), grpccheck.ContractFiles{Protos: protos}); err != nil {
		return opts, err
	}
	if f.ToolList != "" {
		data, err := os.ReadFile(agentfile.Resolve(path, f.ToolList))
		if err != nil {
			return opts, fmt.Errorf("toolList: %w", err)
		}
		if opts.Tools, err = mcpcheck.ParseList(data); err != nil {
			return opts, fmt.Errorf("toolList: %w", err)
		}
	}
	if f.Spec != "" {
		opts.SpecName = f.Spec
		if opts.Spec, opts.SpecFormat, err = fetchSpec(agentfile.Resolve(path, f.Spec)); err != nil {
			return opts, fmt.Errorf("spec: %w", err)
		}
	}
	return opts, nil
}

// recordBaseline writes what was found beside the agent file. The exit code says whether it was
// written, not whether the agent is good.
func recordBaseline(cmd *cobra.Command, agent string, report *overview.Report) error {
	b, err := overview.Snapshot(report)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "--write-baseline: nothing was recorded: %v\n", err)
		return &exitError{1}
	}
	path := agentfile.BaselinePath(agent)
	if err := overview.SaveBaseline(path, b); err != nil {
		return fmt.Errorf("--write-baseline: %w", err)
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "Recorded in %s\n", path)
	return nil
}

// writeOverviewText puts the verdict and summary first, then each check's own report.
func writeOverviewText(w io.Writer, r *overview.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Agent Interoperability: %s\nVerdict: %s\n", r.Target, r.Words)
	if r.Scope != "" {
		fmt.Fprintf(&b, "Scope: %s\n", r.Scope)
	}
	b.WriteByte('\n')
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "  %-16s %s", c.Name, c.ResultWords())
		if c.Failures+c.Warnings > 0 {
			fmt.Fprintf(&b, ": %d failure(s), %d warning(s)", c.Failures, c.Warnings)
		}
		b.WriteByte('\n')
	}
	if r.Compared {
		b.WriteString("\nChanges since the baseline:\n")
		if len(r.Changes) == 0 {
			b.WriteString("  none\n")
		}
		for _, c := range r.Changes {
			mark := "FAIL"
			if c.Kind != "failure" {
				mark = "note"
			}
			fmt.Fprintf(&b, "  [%s] %s: %s  (%s)\n", mark, c.Check, interop.Clean(c.Text), c.ID)
		}
	}
	if len(r.Findings) > 0 {
		b.WriteString("\nFindings:\n")
		for _, f := range r.Findings {
			mark := "FAIL"
			if f.Status != "failed" {
				mark = "WARN"
			}
			fmt.Fprintf(&b, "  [%s] %s: %s  (%s)\n         Fix: %s\n", mark, f.Check, f.Detail, f.CheckID, f.Fix)
		}
	}
	fmt.Fprintf(&b, "\nNot covered: %s.\n", strings.Join(r.NotCovered, "; "))
	for _, c := range r.Checks {
		b.WriteString("\n" + strings.Repeat("-", 72) + "\n")
		switch {
		case c.Report != nil:
			if err := writeInteropText(&b, c.Report); err != nil {
				return err
			}
		case c.Analysis != nil:
			writeAgentReadinessText(&b, c.Analysis)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// runCalls makes the calls of a saved agent.
func runCalls(cmd *cobra.Command, out interopOutput, failOn checks.Severity, path string, timeout *time.Duration, showReply, allowWrites bool) error {
	f, err := agentfile.Load(path)
	if err != nil {
		return fmt.Errorf("--agent: %w", err)
	}
	if len(f.Calls) == 0 {
		return fmt.Errorf("--calls: %s lists no call", path)
	}
	for _, c := range f.Calls {
		if c.Protocol == "rest" && !c.Reads() && !allowWrites {
			return fmt.Errorf("--calls: %s changes data: add --allow-writes to run it", c.Operation)
		}
	}
	agent, err := agentOptions(cmd, path, timeout)
	if err != nil {
		return fmt.Errorf("--agent: %w", err)
	}
	wait := startBusy("clrsig interop")
	report, err := invoke.Run(cmd.Context(), invoke.Options{
		Address: agent.Address, Headers: agent.Headers, TLS: agent.TLS, Timeout: *timeout, Contract: agent.Contract, Calls: f.Calls,
		Doing: func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, *timeout)) },
	})
	wait.stop()
	if err != nil {
		return err
	}
	// a reply may hold data that must not be kept
	if !showReply {
		for i := range report.Calls {
			report.Calls[i].Reply = ""
		}
	}
	return out.write(cmd, report, failOn)
}
