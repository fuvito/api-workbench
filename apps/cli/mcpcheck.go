package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
)

func mcpCheckCmd() *cobra.Command {
	var out interopOutput
	var headerFlags, headerEnv []string
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "check <url>",
		Short: "Check that a server can be reached and speaks MCP (experimental)",
		Long: `Part of Agent Interoperability (Protocols). The other direction of "clrsig mcp": it
asks an MCP server over Streamable HTTP. It checks, one layer after the other: the host name, the TCP
connection, TLS and the certificate, and whether the address speaks MCP, in the form of 2026-07-28
(no handshake) or with initialize. Then how it refuses a method it does not have, whether it asks for
a credential, and whether it refuses a request from a foreign web page. No tool is called.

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
			report, err := mcpcheck.Run(cmd.Context(), mcpcheck.Options{URL: args[0], Headers: headers, TLS: effectiveTLS(), Timeout: timeout})
			if err != nil {
				return err
			}
			return out.write(cmd, report, failOn)
		},
	}
	out.flags(cmd)
	cmd.Flags().StringArrayVar(&headerFlags, "header", nil, "a header to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&headerEnv, "header-env", nil, "a header whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	return cmd
}
