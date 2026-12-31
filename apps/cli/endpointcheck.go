package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/restcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/wscheck"
)

// endpointFlags are what rest check and ws check share.
type endpointFlags struct {
	out                    interopOutput
	headerFlags, headerEnv []string
	timeout                time.Duration
}

func (f *endpointFlags) add(cmd *cobra.Command) {
	f.out.flags(cmd)
	cmd.Flags().StringArrayVar(&f.headerFlags, "header", nil, "a header to send, as name=value; repeat for more")
	cmd.Flags().StringArrayVar(&f.headerEnv, "header-env", nil, "a header whose value is in an environment variable, as name=VARIABLE")
	cmd.Flags().DurationVar(&f.timeout, "timeout", 10*time.Second, "how long to wait at each step")
}

func (f *endpointFlags) options(address string) (httpcheck.Options, error) {
	if f.timeout <= 0 {
		return httpcheck.Options{}, fmt.Errorf("--timeout must be more than 0")
	}
	headers, err := namedValues("header", "--header", "--header-env", f.headerFlags, f.headerEnv)
	return httpcheck.Options{Address: address, Headers: headers, TLS: effectiveTLS(), Timeout: f.timeout}, err
}

func endpointGroup(use, short string, check *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(check)
	return cmd
}

func restCmd() *cobra.Command {
	var f endpointFlags
	check := &cobra.Command{
		Use:   "check <address>",
		Short: "Check how an agent's endpoint answers over HTTP (experimental)",
		Long: `Part of Agent Interoperability (Protocols). Give an http:// or https:// address. It checks the host
name, the connection and TLS, how the address answers, what happens without a credential, how the
error for a path that does not exist looks, whether headers or errors say how the server is built,
and whether an OpenAPI spec can be found.

Only GET and OPTIONS are sent: to the address, to the usual places of a spec and to one path that
does not exist. Comparing the server with its spec is clrsig conform, not this.

A credential is given with --header-env Authorization=VARIABLE, the variable holding the whole value
("Bearer …"). It goes only to the host you gave, and is never written out. Redirects are not followed.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command, a file or a variable was wrong`,
		Args: oneArgument,
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := f.out.check("rest check")
			if err != nil {
				return err
			}
			opts, err := f.options(args[0])
			if err != nil {
				return err
			}
			wait := startBusy("clrsig rest check")
			opts.Doing = func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, f.timeout)) }
			report, err := restcheck.Run(cmd.Context(), opts)
			wait.stop()
			if err != nil {
				return err
			}
			return f.out.write(cmd, report, failOn)
		},
	}
	f.add(check)
	return endpointGroup("rest", "Check agents that are reached over HTTP (experimental)", check)
}

func wsCmd() *cobra.Command {
	var f endpointFlags
	var subprotocol, send string
	var showReply bool
	check := &cobra.Command{
		Use:   "check <address>",
		Short: "Check an agent's WebSocket endpoint (experimental)",
		Long: `Part of Agent Interoperability (Protocols). Give a ws:// or wss:// address. It checks the host name,
the connection and TLS, the opening handshake, what happens without a credential, whether a foreign
web page is refused, and whether a ping and a close are answered.

No message is sent unless you give one with --send: a message can make an agent act. The reply is
shown only with --show-reply.

A credential is given with --header-env Authorization=VARIABLE, the variable holding the whole value
("Bearer …"). It goes only to the host you gave, and is never written out. No HTTP proxy is used.

This command is experimental: its checks and report may change before they are promised.

Exit codes:
  0  no finding at or above --fail-on
  1  at least one
  2  nothing could be tried: the command, a file or a variable was wrong`,
		Args: oneArgument,
		RunE: func(cmd *cobra.Command, args []string) error {
			failOn, err := f.out.check("ws check")
			if err != nil {
				return err
			}
			common, err := f.options(args[0])
			if err != nil {
				return err
			}
			opts := wscheck.Options{Options: common, Subprotocol: subprotocol}
			switch {
			case cmd.Flags().Changed("send"):
				opts.Send = &wscheck.SendRequest{Text: send, ShowReply: showReply}
			case showReply:
				return fmt.Errorf("--show-reply goes with --send")
			}
			wait := startBusy("clrsig ws check")
			opts.Doing = func(what string) { wait.set(fmt.Sprintf("%s (each step up to %s)", what, f.timeout)) }
			report, err := wscheck.Run(cmd.Context(), opts)
			wait.stop()
			if err != nil {
				return err
			}
			return f.out.write(cmd, report, failOn)
		},
	}
	f.add(check)
	check.Flags().StringVar(&subprotocol, "subprotocol", "", "a subprotocol to offer, which has to be agreed")
	check.Flags().StringVar(&send, "send", "", "send this one message")
	check.Flags().BoolVar(&showReply, "show-reply", false, "put the reply to --send in the report, with credentials masked")
	return endpointGroup("ws", "Check agents that are reached over WebSocket (experimental)", check)
}
