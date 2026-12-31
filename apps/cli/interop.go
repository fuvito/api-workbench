package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/interop/overview"
)

func interopCmd() *cobra.Command {
	var out interopOutput
	var headerFlags, headerEnv, expect []string
	var spec string
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "interop <address>",
		Short: "Run every Agent Interoperability check on one agent (experimental)",
		Long: `Part of Agent Interoperability. Give the agent once, as https://host/path or host:port, and every
check that applies runs: MCP at the URL, A2A from the agent card of that host, gRPC at its host and port, and Agent readiness when --spec
names an OpenAPI spec. One report comes back, with a verdict and summary first. No tool and no
method is called.

A protocol that does not answer is listed and not counted, unless --expect-protocol names it.
Headers go to MCP and A2A, and to gRPC only when gRPC is expected or the address is host:port.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  a finding, or access was refused so it could not be checked
  2  nothing could be tried: the command, a file or a variable was wrong`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := out.check("interop")
			if err != nil {
				return err
			}
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be more than 0")
			}
			headers, err := namedValues("header", "--header", "--header-env", headerFlags, headerEnv)
			if err != nil {
				return err
			}
			opts := overview.Options{Address: args[0], Headers: headers, Expect: expect, TLS: effectiveTLS(), Timeout: timeout, ClrsigVersion: version}
			if spec != "" {
				if opts.Spec, opts.SpecFormat, err = fetchSpec(spec); err != nil {
					return fmt.Errorf("--spec: %w", err)
				}
				opts.SpecName = spec
			}
			wait := startBusy("clrsig interop")
			opts.Doing = func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, timeout)) }
			report, err := overview.Run(cmd.Context(), opts)
			wait.stop()
			if err != nil {
				return err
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
			if report.Fails(failOn) {
				return &exitError{1}
			}
			return nil
		},
	}
	out.flags(cmd)
	cmd.Flags().StringArrayVar(&headerFlags, "header", nil, "a header to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&headerEnv, "header-env", nil, "a header whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().StringArrayVar(&expect, "expect-protocol", nil, "a protocol that must answer: mcp, a2a or grpc; repeat for more")
	cmd.Flags().StringVar(&spec, "spec", "", "an OpenAPI spec, a file or an address, for Agent readiness")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	return cmd
}

// writeOverviewText puts the verdict and summary first, then each check's own report.
func writeOverviewText(w io.Writer, r *overview.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Agent Interoperability: %s\nVerdict: %s\n\n", r.Target, r.Words)
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "  %-16s %s", c.Name, c.ResultWords())
		if c.Failures+c.Warnings > 0 {
			fmt.Fprintf(&b, ": %d failure(s), %d warning(s)", c.Failures, c.Warnings)
		}
		b.WriteByte('\n')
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
