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
	var files grpccheck.ContractFiles
	var method, data string
	var metadataFlags, metadataEnv []string
	var showReply bool
	var plaintext bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "grpc <host:port>",
		Short: "Check that an address can be reached and answers as gRPC (experimental)",
		Long: `Part of Agent Interoperability (Protocol Contract Validation). It checks, one layer after the
other: the host name, the TCP connection, TLS and the certificate, HTTP/2, and whether the address
answers as gRPC. For the last it calls a method that does not exist, so nothing is run on the server.

It then lists what the agent offers: from --proto files or a --descriptor-set, or else from the
server's reflection. With files and reflection both, it says where the server differs from the
files. Reflection is optional; without it nothing can be compared, and the report says so.

Nothing of yours is called unless you name it with --call: a method's name does not say whether it
changes data. --data is the request as JSON, or the name of a file holding it. A credential is
given with --metadata-env name=VARIABLE, so that it is not typed on the command line; it goes to
reflection and to the call, and is never written out. The reply is shown only with --show-reply.

TLS is used unless --plaintext is given. --ca-cert, --client-cert and --client-key work as for
other commands. No HTTP proxy is used.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command, a file, a variable or the contract was wrong`,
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

			contract, err := grpccheck.LoadContract(cmd.Context(), files)
			if err != nil {
				return err
			}
			call, err := grpcCall(method, data, showReply)
			if err != nil {
				return err
			}
			md, err := grpcMetadata(metadataFlags, metadataEnv)
			if err != nil {
				return err
			}
			report, err := grpccheck.Run(cmd.Context(), grpccheck.Options{
				Contract: contract, Call: call, Metadata: md,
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
	cmd.Flags().StringArrayVar(&files.Protos, "proto", nil, "a .proto file of the contract; repeat for more")
	cmd.Flags().StringArrayVarP(&files.ImportPaths, "import-path", "I", nil, "a folder imports are read from; repeat for more (default: the folders of the --proto files)")
	cmd.Flags().StringVar(&files.DescriptorSet, "descriptor-set", "", "the contract as a file written by protoc --descriptor_set_out --include_imports")
	cmd.Flags().StringVar(&method, "call", "", "call this unary method, written package.Service/Method")
	cmd.Flags().StringVar(&data, "data", "", "the request for --call: JSON, or a file holding it (default: an empty message)")
	cmd.Flags().StringArrayVar(&metadataFlags, "metadata", nil, "metadata to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&metadataEnv, "metadata-env", nil, "metadata whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().BoolVar(&showReply, "show-reply", false, "put the reply of --call in the report, with credentials masked")
	cmd.Flags().BoolVar(&plaintext, "plaintext", false, "connect without TLS")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	return cmd
}

// grpcCall reads --call and --data.
func grpcCall(method, data string, showReply bool) (*grpccheck.CallRequest, error) {
	if method == "" {
		if data != "" || showReply {
			return nil, fmt.Errorf("--data and --show-reply go with --call")
		}
		return nil, nil
	}
	if _, _, err := grpccheck.ParseMethod(method); err != nil {
		return nil, fmt.Errorf("--call: %w", err)
	}
	call := &grpccheck.CallRequest{Method: method, ShowReply: showReply}
	if data == "" {
		return call, nil
	}
	call.Data = []byte(data)
	if !strings.HasPrefix(strings.TrimSpace(data), "{") {
		content, err := os.ReadFile(data)
		if err != nil {
			return nil, fmt.Errorf("--data: %w", err)
		}
		call.Data = content
	}
	if !json.Valid(call.Data) {
		return nil, fmt.Errorf("--data is not JSON")
	}
	return call, nil
}

// grpcMetadata puts --metadata and --metadata-env together. Its messages never quote a value.
func grpcMetadata(plain, fromEnv []string) (map[string]string, error) {
	out := map[string]string{}
	add := func(flag, pair string, value func(string) (string, error)) error {
		name, rest, ok := strings.Cut(pair, "=")
		if !ok || name == "" {
			return fmt.Errorf("%s is written name=…", flag)
		}
		v, err := value(rest)
		if err != nil {
			return err
		}
		name = strings.ToLower(name)
		if _, twice := out[name]; twice {
			return fmt.Errorf("metadata %s is given twice", name)
		}
		out[name] = v
		return nil
	}
	for _, pair := range plain {
		if err := add("--metadata", pair, func(v string) (string, error) { return v, nil }); err != nil {
			return nil, err
		}
	}
	for _, pair := range fromEnv {
		err := add("--metadata-env", pair, func(variable string) (string, error) {
			v := os.Getenv(variable)
			if v == "" {
				return "", fmt.Errorf("--metadata-env: the variable %s is not set", variable)
			}
			return v, nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func streamWord(streams bool) string {
	if streams {
		return "stream "
	}
	return ""
}

var interopMarks = map[interop.Status]string{
	interop.Passed: "[ OK ]", interop.Failed: "[FAIL]", interop.Warned: "[WARN]",
	interop.NotChecked: "[ -- ]", interop.NotApplicable: "[ -- ]",
}

func writeInteropText(w io.Writer, r *interop.Report) error {
	var b strings.Builder
	verdict := "did not answer as gRPC"
	if r.Verdict == grpccheck.Answers {
		switch {
		case r.Contract == nil:
			verdict = "answers as gRPC (contract not known)"
		case r.Contract.Compared:
			verdict = "answers as gRPC (compared with the contract from " + r.Contract.Source + ")"
		case r.Contract.Source == "reflection":
			verdict = "answers as gRPC (contract from its own reflection, nothing to compare with)"
		default:
			verdict = "answers as gRPC (contract read, not compared with the server)"
		}
	}
	fmt.Fprintf(&b, "gRPC check: %s\nVerdict: %s\n\n", r.Target, verdict)
	for _, s := range r.Steps {
		fmt.Fprintf(&b, "  %s %-18s %s", interopMarks[s.Status], s.Name, s.Detail)
		if s.CheckID != "" {
			fmt.Fprintf(&b, "  (%s)", s.CheckID)
		}
		b.WriteByte('\n')
		if s.Why != "" {
			fmt.Fprintf(&b, "         Why: %s\n         Fix: %s\n", s.Why, s.Fix)
		}
	}
	if r.Contract != nil {
		fmt.Fprintf(&b, "\nServices (from %s):\n", r.Contract.Source)
		for _, s := range r.Contract.Services {
			fmt.Fprintf(&b, "  %s\n", interop.Clean(s.Name))
			for _, m := range s.Methods {
				fmt.Fprintf(&b, "    %s(%s%s) returns %s%s\n", m.Name, streamWord(m.ClientStreams), m.Request, streamWord(m.ServerStreams), m.Response)
			}
		}
	}
	if r.Call != nil && r.Call.Reply != "" {
		fmt.Fprintf(&b, "\nReply of %s:\n  %s\n", interop.Clean(r.Call.Method), r.Call.Reply)
	}
	fmt.Fprintf(&b, "\nNot covered: %s.\n", strings.Join(r.NotCovered, "; "))
	_, err := io.WriteString(w, b.String())
	return err
}
