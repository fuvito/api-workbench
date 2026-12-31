# `clrsig rest check`

[← Guide index](README.md)

While it waits, a line on the screen says which step it is on and for how long. It is shown only at a terminal, never in a report, a file or a pipe.

## Purpose

Experimental, part of Agent Interoperability (Protocols). It asks how an agent's endpoint answers over **HTTP**: whether another agent can reach it, what it does without a credential, how its errors look and whether it publishes an OpenAPI spec.

Only `GET` and `OPTIONS` are sent. Comparing the server with its spec is Spec Conformance ([`conform`](conform.md)), not this. Any web server answers HTTP, so the result says **answers over HTTP** and what was seen: JSON, a spec.

`clrsig rest` alone only prints help; `check` is its one command.

## Synopsis

```text
clrsig rest check <address> [flags]
```

## Options: `clrsig rest`

None of its own.

## Options: `clrsig rest check`

| Option | What it does | Default and limits |
|---|---|---|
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
clrsig rest check https://agent.example.com/api
clrsig rest check https://agent.example.com/api --header-env Authorization=AGENT_TOKEN
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | No finding at or above `--fail-on`. |
| `1` | At least one. |
| `2` | Nothing could be tried: the command, a file or a variable was wrong. |

## Related commands

[`ws check`](ws-check.md), [`interop`](interop.md), [`conform`](conform.md).
