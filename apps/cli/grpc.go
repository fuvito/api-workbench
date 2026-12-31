package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

func grpcCmd() *cobra.Command {
	var format, outputFile, failOnFlag string
	var plaintext bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "grpc <host:port>",
		Short: "Check that an address can be reached and answers as gRPC (experimental)",
		Long: `Part of Agent Interoperability (Protocol Contract Validation). It checks, one layer after the
other: the host name, the TCP connection, TLS and the certificate, HTTP/2, and whether the address
answers as gRPC. For the last it calls a method that does not exist, so nothing is run on the server.

It does not look at the contract (services, methods, messages) and calls none of your methods: a
clean report says only that a gRPC server is there.

TLS is used unless --plaintext is given. --ca-cert, --client-cert and --client-key work as for
other commands. No HTTP proxy is used.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command or a certificate file was wrong`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := checks.ParseFailOn(failOnFlag)
			if err != nil {
				return fmt.Errorf("--fail-on %q is not valid for grpc: use failure (the default) or warning", failOnFlag)
			}
			f := strings.ToLower(format)
			if f != "text" && f != "json" {
				return fmt.Errorf("--format %q is not valid for grpc: use text or json", format)
			}
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be more than 0")
			}

			report, err := grpccheck.Run(cmd.Context(), grpccheck.Options{
				Address: args[0], Plaintext: plaintext, TLS: effectiveTLS(), Timeout: timeout,
			})
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if outputFile != "" {
				if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
					return err
				}
				file, err := os.Create(outputFile)
				if err != nil {
					return err
				}
				defer func() { _ = file.Close() }()
				out = file
			}
			if f == "json" {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				err = enc.Encode(report)
			} else {
				err = writeInteropText(out, report)
			}
			if err != nil {
				return err
			}
			if report.Fails(failOn) {
				return &exitError{1}
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "text", "report format: text or json")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "write the report to this file instead of the screen")
	cmd.Flags().StringVar(&failOnFlag, "fail-on", "failure", "the least serious finding that fails the command: failure or warning")
	cmd.Flags().BoolVar(&plaintext, "plaintext", false, "connect without TLS")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	return cmd
}

var interopMarks = map[interop.Status]string{
	interop.Passed: "[ OK ]", interop.Failed: "[FAIL]", interop.Warned: "[WARN]",
	interop.NotChecked: "[ -- ]", interop.NotApplicable: "[ -- ]",
}

func writeInteropText(w io.Writer, r *interop.Report) error {
	var b strings.Builder
	verdict := "did not answer as gRPC"
	if r.Verdict == grpccheck.Answers {
		verdict = "answers as gRPC (contract not checked)"
	}
	fmt.Fprintf(&b, "gRPC check: %s\nVerdict: %s\n\n", r.Target, verdict)
	for _, s := range r.Steps {
		fmt.Fprintf(&b, "  %s %-15s %s", interopMarks[s.Status], s.Name, s.Detail)
		if s.CheckID != "" {
			fmt.Fprintf(&b, "  (%s)", s.CheckID)
		}
		b.WriteByte('\n')
		if s.Why != "" {
			fmt.Fprintf(&b, "         Why: %s\n         Fix: %s\n", s.Why, s.Fix)
		}
	}
	fmt.Fprintf(&b, "\nNot covered: %s.\n", strings.Join(r.NotCovered, "; "))
	_, err := io.WriteString(w, b.String())
	return err
}
