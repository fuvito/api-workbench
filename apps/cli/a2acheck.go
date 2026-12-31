package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
)

func a2aCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "a2a",
		Short: "Check agents that speak A2A, Agent2Agent (experimental)",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(a2aCheckCmd())
	return cmd
}

func a2aCheckCmd() *cobra.Command {
	var out interopOutput
	var headerFlags, headerEnv []string
	var send string
	var showReply, allowHost bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:   "check <address>",
		Short: "Check that an agent can be reached and speaks A2A (experimental)",
		Long: `Part of Agent Interoperability (Protocols). Give the agent's address, or the URL of its card. It
checks, one layer after the other: the host name, the TCP connection, TLS and the certificate, the
agent card (/.well-known/agent-card.json, or the older agent.json), its required fields and skills,
the interface it names, and whether that answers as A2A: it is asked for a task that does not exist,
which reads and runs nothing. Then how it protects access. A2A 1.0 and 0.3 are spoken, over JSON-RPC
and, for 1.0, HTTP+JSON.

No message is sent unless you give one with --send: a message can make an agent act. The reply is
shown only with --show-reply.

A credential is given with --header-env Authorization=VARIABLE, the variable holding the whole value
("Bearer …"), so that it is not typed on the command line. It goes only to the host you gave, not to
another host the card names; a message goes there only with --allow-host. Redirects are not followed.
The credential is never written out. No HTTP proxy is used. --ca-cert, --client-cert and
--client-key work as for other commands.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command, a file or a variable was wrong`,
		Args: oneArgument,
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := out.check("a2a check")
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
			opts := a2acheck.Options{Address: args[0], Headers: headers, TLS: effectiveTLS(), Timeout: timeout, AllowOtherHost: allowHost}
			switch {
			case cmd.Flags().Changed("send"):
				opts.Send = &a2acheck.SendRequest{Text: send, ShowReply: showReply}
			case showReply || allowHost:
				return fmt.Errorf("--show-reply and --allow-host go with --send")
			}
			wait := startBusy("clrsig a2a check")
			opts.Doing = func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, timeout)) }
			report, err := a2acheck.Run(cmd.Context(), opts)
			wait.stop()
			if err != nil {
				return err
			}
			return out.write(cmd, report, failOn)
		},
	}
	out.flags(cmd)
	cmd.Flags().StringArrayVar(&headerFlags, "header", nil, "a header to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&headerEnv, "header-env", nil, "a header whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().StringVar(&send, "send", "", "send this one message")
	cmd.Flags().BoolVar(&showReply, "show-reply", false, "put the reply to --send in the report, with credentials masked")
	cmd.Flags().BoolVar(&allowHost, "allow-host", false, "let --send go to another host that the card names")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "how long to wait at each step")
	return cmd
}
