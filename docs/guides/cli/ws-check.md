# `clrsig ws check`

[← Guide index](README.md)

While it waits, a line on the screen says which step it is on and for how long. It is shown only at a terminal, never in a report, a file or a pipe.

## Purpose

Experimental, part of Agent Interoperability (Protocols). It asks whether an agent's **WebSocket** endpoint can be opened and behaves as the standard says: the opening handshake, access, foreign web pages, ping and close.

**No message is sent unless you give one** with `--send`. A message can make an agent act. There is no contract for the messages, so what they mean is not checked.

`clrsig ws` alone only prints help; `check` is its one command.

## Synopsis

```text
clrsig ws check <address> [flags]
```

The address starts with `ws://` or `wss://`.

## Options: `clrsig ws`

None of its own.

## Options: `clrsig ws check`

| Option | What it does | Default and limits |
|---|---|---|
| `--subprotocol <name>` | A subprotocol to offer, which has to be agreed. | None is offered. |
| `--send <text>` | Send this one message, for real. | Nothing is sent. |
| `--show-reply` | Put the reply in the report, likely credentials masked. It may hold personal data. | Off. |
| `--header name=value` | A header to send. Repeat for more. | Do not type a secret here. |
| `--header-env name=VARIABLE` | A header whose whole value is in an environment variable, such as `Authorization=AGENT_TOKEN` with `AGENT_TOKEN` holding `Bearer …`. Repeat for more. | The value is never written out. |
| `--timeout <time>` | How long to wait at each step. | `10s` |
| `--format`, `-f` | `text`, `json` or `markdown`. | `text` |
| `--output`, `-o` | Write the report to this file. | The screen. |
| `--fail-on` | `failure` or `warning`. | `failure` |

The [options every command has](conform.md#options) apply too: certificates for a private CA or mutual TLS.

## Examples

`example.com` stands for your agent.

<!-- not run: example.com is a placeholder -->
```bash
clrsig ws check wss://agent.example.com/socket
clrsig ws check wss://agent.example.com/socket --send "hello" --show-reply
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | No finding at or above `--fail-on`. |
| `1` | At least one. |
| `2` | Nothing could be tried: the command, a file or a variable was wrong. |

## Related commands

[`rest check`](rest-check.md), [`interop`](interop.md).
