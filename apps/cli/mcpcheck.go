package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
)

func mcpCheckCmd() *cobra.Command {
	var out interopOutput
	var headerFlags, headerEnv []string
	var expect, saveList, tool, data string
	var showReply bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "check <url>",
		Short: "Check that a server can be reached and speaks MCP (experimental)",
		Long: `Part of Agent Interoperability (Protocols). The other direction of "clrsig mcp": it
asks an MCP server over Streamable HTTP. It checks, one layer after the other: the host name, the TCP
connection, TLS and the certificate, and whether the address speaks MCP, in the form of 2026-07-28
(no handshake) or with initialize. Then how it refuses a method it does not have, whether it asks for
a credential, and whether it refuses a request from a foreign web page. Then it lists the tools,
resources and prompts, and looks at how the tools are described.

Nothing is called unless you name it with --call: what a server says about a tool is not proof of
what it does. --data is the arguments as a JSON object, or the name of a file holding it. The reply
is shown only with --show-reply.

--save-list keeps the tool list in a file; --expect compares the server with such a file and says
which tools are gone or changed.

A credential is given with --header-env Authorization=VARIABLE, the variable holding the whole value
("Bearer …"), so that it is not typed on the command line. It goes only to the address given:
redirects are not followed. It is never written out. No HTTP proxy is used. --ca-cert, --client-cert
and --client-key work as for other commands.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command, a file or a variable was wrong`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := out.check("mcp check")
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
			opts := mcpcheck.Options{URL: args[0], Headers: headers, TLS: effectiveTLS(), Timeout: timeout}
			if opts.Call, err = mcpCall(tool, data, showReply); err != nil {
				return err
			}
			if expect != "" {
				data, err := os.ReadFile(expect)
				if err != nil {
					return fmt.Errorf("--expect: %w", err)
				}
				if opts.Expect, err = mcpcheck.ParseList(data); err != nil {
					return fmt.Errorf("--expect: %w", err)
				}
			}
			var listed []mcpcheck.ToolDef
			complete := false
			opts.Listed = func(tools []mcpcheck.ToolDef) { listed, complete = tools, true }
			report, err := mcpcheck.Run(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if saveList != "" {
				if !complete {
					fmt.Fprintln(cmd.ErrOrStderr(), "--save-list: nothing was saved, because no complete tool list was read")
				} else if err := saveToolList(saveList, listed, headers); err != nil {
					return fmt.Errorf("--save-list: %w", err)
				}
			}
			return out.write(cmd, report, failOn)
		},
	}
	out.flags(cmd)
	cmd.Flags().StringArrayVar(&headerFlags, "header", nil, "a header to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&headerEnv, "header-env", nil, "a header whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().StringVar(&expect, "expect", "", "compare the tools with this saved list")
	cmd.Flags().StringVar(&saveList, "save-list", "", "save the tool list to this file, to compare with later")
	cmd.Flags().StringVar(&tool, "call", "", "call this one tool")
	cmd.Flags().StringVar(&data, "data", "", "the arguments for --call: a JSON object, or a file holding it (default: none)")
	cmd.Flags().BoolVar(&showReply, "show-reply", false, "put the reply of --call in the report, with credentials masked")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	return cmd
}

// mcpCall reads --call, --data and --show-reply.
func mcpCall(tool, data string, showReply bool) (*mcpcheck.CallRequest, error) {
	if tool == "" {
		if data != "" || showReply {
			return nil, fmt.Errorf("--data and --show-reply go with --call")
		}
		return nil, nil
	}
	call := &mcpcheck.CallRequest{Tool: tool, Arguments: []byte(data), ShowReply: showReply}
	if data != "" && !strings.HasPrefix(strings.TrimSpace(data), "{") {
		content, err := os.ReadFile(data)
		if err != nil {
			return nil, fmt.Errorf("--data: %w", err)
		}
		call.Arguments = content
	}
	if _, err := mcpcheck.Arguments(call.Arguments); err != nil {
		return nil, fmt.Errorf("--data: %w", err)
	}
	return call, nil
}

// saveToolList writes the list whole or not at all. A server may repeat a header's value in what it
// says about a tool, so the values are masked here as in the report.
func saveToolList(path string, tools []mcpcheck.ToolDef, headers map[string]string) error {
	data, err := mcpcheck.MarshalList(tools)
	if err != nil {
		return err
	}
	text := string(data)
	for _, value := range headers {
		if token := value[strings.LastIndex(value, " ")+1:]; len(token) >= 6 {
			text = strings.ReplaceAll(text, token, "***")
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
