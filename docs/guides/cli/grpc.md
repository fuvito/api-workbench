# `clrsig grpc`

[← Guide index](README.md)

**Experimental.** The checks and the report may change before they are promised (they are not part of the 1.x promise in the [reference](reference.md#stable-in-1x)).

While it waits, a line on the screen says which step it is on and for how long. It is shown only at a terminal, never in a report, a file or a pipe.

`--arg name=value` is typed the same in every shell. The JSON of `--data` is not: the examples quote it for bash and PowerShell 7; Command Prompt and Windows PowerShell 5.1 need the inner quotes escaped, or give the name of a file.

When a gRPC server lists the standard health service (`grpc.health.v1.Health`), the check asks it whether the server is serving. It is the one method called without being named.

## Purpose

Part of Agent Interoperability, under Protocols: can this address be reached, and does it answer as gRPC? It checks one layer after the other, so you see where it stops: host name, TCP connection, TLS and certificate, HTTP/2, gRPC.

For the last step it calls a method that does not exist. A gRPC server answers that with a gRPC status, so nothing is run on the server.

Then it looks at the contract:

| You give | The server has reflection | What you get |
|---|---|---|
| `.proto` files or a descriptor set | yes | The services and methods, and where the server differs from your files. |
| `.proto` files or a descriptor set | no | The services and methods. Nothing is compared, and the report says so. |
| nothing | yes | The services and methods, as the server describes them. |
| nothing | no | Nothing is known about the contract. This is not a failure. |

The comparison is between your files and the server's **description of itself**, not with what the server does.

Fields are compared by number. Another type is a failure (`CS-GRPC-012`), except for the changes protobuf still reads on the wire, which are a warning (`CS-GRPC-022`): between `int32`, `int64`, `uint32`, `uint64`, `bool` and enum, `sint32` and `sint64`, `fixed` and `sfixed` of one size, and `string` and `bytes`. A value that does not fit both types is still read wrongly, and generated code changes.

To see what one method does, call it with `--call`. Nothing of yours is called otherwise: a method's name does not say whether it changes data, so choose it yourself, and take care on a production system. Only unary methods can be called.

## Synopsis

```text
clrsig grpc <host:port> [flags]
```

## Options

| Option | What it does | Default and limits |
|---|---|---|
| `--proto` | A `.proto` file of the contract; repeat for more. | none |
| `--import-path`, `-I` | A folder that imports are read from; repeat for more. | the folders of the `--proto` files |
| `--descriptor-set` | The contract as a file written by `protoc --descriptor_set_out --include_imports`. Not with `--proto`. | none |
| `--call` | Call this method, written `package.Service/Method`. | nothing is called |
| `--data` | The request: JSON, or a file holding it. | an empty message |
| `--arg <name=value>` | One argument for `--call`, in place of `--data`; repeat for more. A value the target declares as text stays text. | No arguments. |
| `--metadata` | Metadata to send, as `name=value`; repeat for more. Not for secrets. | none |
| `--metadata-env` | Metadata whose value is in an environment variable, as `name=VARIABLE`; for credentials. | none |
| `--show-reply` | Show the reply, with credentials masked. It may hold personal data. | only its size |
| `--plaintext` | Connect without TLS. | TLS is used |
| `--timeout` | How long to wait at each step, such as `5s`. | `10s` |
| `--format`, `-f` | `text`, `json` or `markdown`. | `text` |
| `--output`, `-o` | Writes the report to a file instead of the screen; folders are created. | |
| `--fail-on` | The least serious finding that fails the command: `failure` or `warning`. | `failure` |

The [options every command has](conform.md#options) apply too: `--ca-cert` for your own CA, `--client-cert` and `--client-key` for mutual TLS.

## Examples

<!-- not run: needs a gRPC server -->
```bash
clrsig grpc localhost:50051 --plaintext
clrsig grpc agent.example.com:443
clrsig grpc localhost:50052 --ca-cert ca.pem --format json --output reports/grpc.json
clrsig grpc localhost:50051 --plaintext --proto api/echo.proto
clrsig grpc localhost:50051 --plaintext --proto api/v1/agent.proto -I api
clrsig grpc localhost:50051 --plaintext --call sandbox.echo.v1.EchoAgent/Echo --data request.json --show-reply
AGENT_TOKEN="Bearer …" clrsig grpc agent.example.com:443 --metadata-env authorization=AGENT_TOKEN
```

## Reading the result

| Mark | Meaning |
|---|---|
| `[ OK ]` | The step passed. |
| `[note]` | It passed with something worth knowing, named by its check ID. Judge it yourself. |
| `[FAIL]` | It failed; the lines below say why and how to fix it. |
| `[WARN]` | It passed, with something to act on. |
| `[ -- ]` | Not checked, or this target has no such step. It has **not** passed. |

| Exit code | Meaning |
|---|---|
| 0 | No finding at or above `--fail-on`. |
| 1 | At least one. |
| 2 | Nothing could be tried: the command, a file, a variable or the contract was wrong. |

The check IDs (`CS-GRPC-…`) are listed in [What We Check](../../../apps/desktop/wails/help/what-we-check.md).

## Common mistakes and limits

- Give `host:port`, not a URL.
- A TLS failure that says the server does not speak TLS: add `--plaintext`.
- A clean report does not say the server works: only the method you called was tried, and only that its reply fits the contract.
- A server that protects its reflection needs `--metadata-env`.
- Metadata is sent unencrypted with `--plaintext`.
- No HTTP proxy is used.

## Related commands and the desktop app

[`agent-readiness`](agent-readiness.md) reads an OpenAPI spec. The desktop app does not show this check yet.

## Try it on a public test server

`grpcb.in:443` is a public server made for trying gRPC (grpcbin). It is not ours and may be unavailable; do not send it real tokens or data.

<!-- not run: calls a public server -->
```bash
clrsig grpc grpcb.in:443
clrsig grpc grpcb.in:443 --call grpcbin.GRPCBin/DummyUnary --data '{"f_string":"hello"}' --show-reply
clrsig grpc grpcb.in:443 --call grpcbin.GRPCBin/SpecificError --data '{"code":16,"reason":"test"}'
```

The first lists its services, the second returns `hello`, and the third fails with `UNAUTHENTICATED` (exit code `1`). The quoting is for a POSIX shell and PowerShell 7.
