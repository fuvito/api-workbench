# `clrsig a2a check`

[← Guide index](README.md)

While it waits, a line on the screen says which step it is on and for how long. It is shown only at a terminal, never in a report, a file or a pipe.

## Purpose

Experimental, part of Agent Interoperability (Protocols). It asks an agent whether it can be reached and speaks **A2A** (Agent2Agent), the protocol for one agent to talk to another. A2A 1.0 and 0.3 are spoken, over JSON-RPC and, for 1.0, HTTP+JSON.

It checks, one layer after the other:

1. the host name, the TCP connection, and TLS with its certificate;
2. **Agent card:** the public description at `/.well-known/agent-card.json` (or the older `agent.json`), and whether it has the required fields;
3. **Skills** and **signature:** what the card says the agent can do, and whether the card is signed (the signature is not verified);
4. **Interface:** the address the card names, and whether it is encrypted and on the host you gave;
5. **A2A:** whether it answers as the protocol says. It is asked for a task that does not exist, which reads and runs nothing;
6. **Access:** what happens without a credential, compared with what the card says.

The report names the **versions** the card declares: clients of 1.0 and of 0.3 cannot talk to each other.

**No message is sent unless you give one** with `--send`. A message can make an agent act.

`clrsig a2a` alone only prints help; `check` is its one command.

## Synopsis

```text
clrsig a2a check <address> [flags]
```

The address is the agent's host, such as `https://agent.example.com`, or the URL of its card.

## Options: `clrsig a2a`

None of its own.

## Options: `clrsig a2a check`

| Option | What it does | Default and limits |
|---|---|---|
| `--header name=value` | A header to send. Repeat for more. | Do not type a secret here. |
| `--header-env name=VARIABLE` | A header whose whole value is in an environment variable, such as `Authorization=AGENT_TOKEN` with `AGENT_TOKEN` holding `Bearer …`. Repeat for more. | The value is never written out. |
| `--send <text>` | Send this one message, for real. | Nothing is sent. |
| `--show-reply` | Put the reply in the report, likely credentials masked. It may hold personal data. | Off. |
| `--allow-host` | Let `--send` go to another host that the card names. Your headers are still not sent there. | Off. |
| `--timeout <time>` | How long to wait at each step. | `10s` |
| `--format`, `-f` | `text`, `json` or `markdown`. | `text` |
| `--output`, `-o` | Write the report to this file. | The screen. |
| `--fail-on` | `failure` or `warning`. | `failure` |

The [options every command has](conform.md#options) apply too: certificates for a private CA or mutual TLS.

Your headers go only to the host you gave. The card chooses the address of the interface, so another host gets no credential, and no message unless you add `--allow-host`. A redirect is reported, not followed. No HTTP proxy is used.

## Examples

`example.com` stands for your agent.

<!-- not run: example.com is a placeholder -->
```bash
clrsig a2a check https://agent.example.com
clrsig a2a check https://agent.example.com --header-env Authorization=AGENT_TOKEN
clrsig a2a check https://agent.example.com --send "What can you do?" --show-reply
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | No finding at or above `--fail-on`. |
| `1` | At least one. |
| `2` | Nothing could be tried: the command, a file or a variable was wrong. |

## Reading the result

Each step is `OK`, `FAIL`, `WARN` or `--` (not checked), with why and how to fix a finding. Every check is in [What We Check](../../../apps/desktop/wails/help/what-we-check.md). A clean report says the agent can be talked to, not that its skills do what they say.

A message's task is not followed: one that waits for an answer or is still working is reported as such. The extended card, streaming, push notifications and OAuth sign-in are not part of this check.

## Related commands

[`mcp check`](mcp-check.md), [`grpc`](grpc.md), [`interop`](interop.md).
