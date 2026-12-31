# `clrsig grpc`

[← Guide index](README.md)

**Experimental.** The checks and the report may change before they are promised (they are not part of the 1.x promise in the [reference](reference.md#stable-in-1x)).

## Purpose

The first step of Agent Interoperability (Protocol Contract Validation): can this address be reached, and does it answer as gRPC? It checks one layer after the other, so you see where it stops: host name, TCP connection, TLS and certificate, HTTP/2, gRPC.

For the last step it calls a method that does not exist. A gRPC server answers that with a gRPC status, so nothing is run on the server.

## Synopsis

```text
clrsig grpc <host:port> [flags]
```

## Options

| Option | What it does | Default and limits |
|---|---|---|
| `--plaintext` | Connect without TLS. | TLS is used |
| `--timeout` | How long to wait at each step, such as `5s`. | `10s` |
| `--format`, `-f` | `text` or `json`. | `text` |
| `--output`, `-o` | Writes the report to a file instead of the screen; folders are created. | |
| `--fail-on` | The least serious finding that fails the command: `failure` or `warning`. | `failure` |

The [options every command has](conform.md#options) apply too: `--ca-cert` for your own CA, `--client-cert` and `--client-key` for mutual TLS.

## Examples

<!-- not run: needs a gRPC server -->
```bash
clrsig grpc localhost:50051 --plaintext
clrsig grpc agent.example.com:443
clrsig grpc localhost:50052 --ca-cert ca.pem --format json --output reports/grpc.json
```

## Reading the result

| Mark | Meaning |
|---|---|
| `[ OK ]` | The step passed. |
| `[FAIL]` | It failed; the lines below say why and how to fix it. |
| `[WARN]` | It passed, with something to act on. |
| `[ -- ]` | Not checked, or this target has no such step. It has **not** passed. |

| Exit code | Meaning |
|---|---|
| 0 | No finding at or above `--fail-on`. |
| 1 | At least one. |
| 2 | Nothing could be tried: the command or a certificate file was wrong. |

The check IDs (`CS-GRPC-…`) are listed in [What We Check](../../../apps/desktop/wails/help/what-we-check.md).

## Common mistakes and limits

- Give `host:port`, not a URL.
- A TLS failure that says the server does not speak TLS: add `--plaintext`.
- A clean report says a gRPC server is there, nothing more: the contract, your methods and authentication are not checked.
- No HTTP proxy is used.

## Related commands and the desktop app

[`agent-readiness`](agent-readiness.md) reads an OpenAPI spec. The desktop app does not show this check yet.
