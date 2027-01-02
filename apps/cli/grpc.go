package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

func grpcCmd() *cobra.Command {
	var output interopOutput
	var files grpccheck.ContractFiles
	var argFlags []string
	var method, data string
	var metadataFlags, metadataEnv []string
	var showReply bool
	var plaintext bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "grpc <host:port>",
		Short: "Check that an address can be reached and answers as gRPC (experimental)",
		Long: `Part of Agent Interoperability (Protocols). It checks, one layer after the
other: the host name, the TCP connection, TLS and the certificate, HTTP/2, and whether the address
answers as gRPC. For the last it calls a method that does not exist, so nothing is run on the server.

It then lists what the agent offers: from --proto files or a --descriptor-set, or else from the
server's reflection. With files and reflection both, it says where the server differs from the
files. Reflection is optional; without it nothing can be compared, and the report says so.

Nothing of yours is called unless you name it with --call: a method's name does not say whether it
changes data. --arg name=value sets one field and
works in every shell; --data is the whole request as JSON, or the name of a file holding it. A credential is
given with --metadata-env name=VARIABLE, so that it is not typed on the command line; it goes to
reflection and to the call, and is never written out. The reply is shown only with --show-reply.

TLS is used unless --plaintext is given. --ca-cert, --client-cert and --client-key work as for
other commands. No HTTP proxy is used.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command, a file, a variable or the contract was wrong`,
		Args: oneArgument,
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := output.check("grpc")
			if err != nil {
				return err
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
			named, err := argValues(argFlags, data, method)
			if err != nil {
				return err
			}
			if call != nil {
				call.Named = named
			}
			md, err := namedValues("metadata", "--metadata", "--metadata-env", metadataFlags, metadataEnv)
			if err != nil {
				return err
			}
			wait := startBusy("clrsig grpc")
			report, err := grpccheck.Run(cmd.Context(), grpccheck.Options{
				Doing:    func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, timeout)) },
				Contract: contract, Call: call, Metadata: md,
				Address: args[0], Plaintext: plaintext, TLS: effectiveTLS(), Timeout: timeout,
			})
			wait.stop()
			if err != nil {
				return err
			}

			return output.write(cmd, report, failOn)
		},
	}
	output.flags(cmd)
	cmd.Flags().StringArrayVar(&files.Protos, "proto", nil, "a .proto file of the contract; repeat for more")
	cmd.Flags().StringArrayVarP(&files.ImportPaths, "import-path", "I", nil, "a folder imports are read from; repeat for more (default: the folders of the --proto files)")
	cmd.Flags().StringVar(&files.DescriptorSet, "descriptor-set", "", "the contract as a file written by protoc --descriptor_set_out --include_imports")
	cmd.Flags().StringVar(&method, "call", "", "call this unary method, written package.Service/Method")
	cmd.Flags().StringVar(&data, "data", "", "the request for --call: JSON, or a file holding it (default: an empty message)")
	cmd.Flags().StringArrayVar(&argFlags, "arg", nil, "one field of the request for --call, as name=value; repeat for more")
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
		return nil, fmt.Errorf("--data is not JSON (%s)", quotingHelp)
	}
	return call, nil
}

var interopMarks = map[interop.Status]string{
	interop.Passed: "[ OK ]", interop.Failed: "[FAIL]", interop.Warned: "[WARN]",
	interop.NotChecked: "[ -- ]", interop.NotApplicable: "[ -- ]",
}

func protocolName(p string) string {
	if p == "grpc" {
		return "gRPC"
	}
	if p == "calls" {
		return "Calls"
	}
	return strings.ToUpper(p)
}

func yesNo(yes bool) string {
	if yes {
		return "yes"
	}
	return "no"
}

func writeInteropText(w io.Writer, r *interop.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s check: %s\nVerdict: %s\n", protocolName(r.Protocol), r.Target, r.Summary())
	if r.Scope != "" {
		fmt.Fprintf(&b, "Scope: %s\n", r.Scope)
	}
	if r.Versions != nil {
		fmt.Fprintf(&b, "Versions: %s\n", r.Versions.Line())
	}
	b.WriteByte('\n')
	for _, s := range r.Steps {
		mark := interopMarks[s.Status]
		if s.Note() {
			mark = "[note]"
		}
		fmt.Fprintf(&b, "  %s %-18s %s", mark, s.Name, s.Detail)
		if s.CheckID != "" {
			fmt.Fprintf(&b, "  (%s)", s.CheckID)
		}
		b.WriteByte('\n')
		if s.Why != "" {
			fmt.Fprintf(&b, "         Why: %s\n         Fix: %s\n", s.Why, s.Fix)
		}
	}
	if len(r.Claims) > 0 {
		b.WriteString("\nClaims:\n")
		for _, c := range r.Claims {
			fmt.Fprintf(&b, "  %-20s claimed: %-4s answers: %s\n", c.Capability, yesNo(c.Claimed), strings.ReplaceAll(c.Answers, "-", " "))
		}
	}
	if r.Contract != nil {
		fmt.Fprintf(&b, "\nServices (from %s):\n", r.Contract.Source)
		for _, s := range r.Contract.Services {
			fmt.Fprintf(&b, "  %s\n", interop.Clean(s.Name))
			for _, m := range s.Methods {
				fmt.Fprintf(&b, "    %s\n", interop.Clean(m.Signature()))
			}
		}
	}
	if r.Offer != nil {
		if len(r.Offer.Tools) > 0 {
			fmt.Fprintf(&b, "\nTools (%d):\n", len(r.Offer.Tools))
			for _, t := range r.Offer.Tools {
				fmt.Fprintf(&b, "  %s\n", t.Line())
			}
		}
		for _, list := range []struct {
			title string
			items []string
		}{{"Resources", r.Offer.Resources}, {"Prompts", r.Offer.Prompts}, {"Skills", r.Offer.Skills}} {
			if len(list.items) > 0 {
				fmt.Fprintf(&b, "\n%s (%d):\n  %s\n", list.title, len(list.items), strings.Join(list.items, "\n  "))
			}
		}
	}
	for _, c := range r.Calls {
		if c.Reply != "" {
			fmt.Fprintf(&b, "\nReply of %s:\n  %s\n", c.Tool, c.Reply)
		}
	}
	if r.Call != nil && r.Call.Reply != "" {
		fmt.Fprintf(&b, "\nReply of %s:\n  %s\n", interop.Clean(r.Call.Method), r.Call.Reply)
	}
	fmt.Fprintf(&b, "\nNot covered: %s.\n", strings.Join(r.NotCovered, "; "))
	_, err := io.WriteString(w, b.String())
	return err
}
