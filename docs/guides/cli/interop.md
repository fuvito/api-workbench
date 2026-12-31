# clrsig interop

Runs every Agent Interoperability check that applies to one agent and gives one report: a verdict and summary first, then each check's own report. Experimental.

**No tool and no method is called, and no message is sent.** To call one, use [`mcp check`](mcp-check.md), [`a2a check`](a2a-check.md) or [`grpc`](grpc.md).

When a gRPC server lists the standard health service (`grpc.health.v1.Health`), the check asks it whether the server is serving. It is the one method called without being named.

## What runs

| Address | MCP | A2A | gRPC |
|---|---|---|---|
| `https://host/path` | at the address | the agent card at the address or its host | at its host and port (443), with TLS |
| `http://host/path` | at the address | the agent card at the address or its host | at its host and port (80), without TLS |
| `host:port` | not tried: MCP needs a URL | not tried: needs a URL | at the address, with TLS |

Agent readiness runs when `--spec` is given.

## Options

| Option | What it does | Without it |
|---|---|---|
| `--expect-protocol <mcp\|a2a\|grpc>` | This protocol must answer. Repeat for more. | A silent protocol is listed and not counted. |
| `--spec <file or URL>` | Also run Agent readiness on this OpenAPI spec. | It does not run. |
| `--header-env <name=VARIABLE>` | A header from an environment variable, such as a token. | None. |
| `--header <name=value>` | A header given on the line. Do not put secrets here. | None. |
| `--timeout <duration>` | How long to wait at each step. | `10s`. |
| `--format <text\|json\|markdown>`, `-f` | The form of the report. | `text`. |
| `--output <file>`, `-o` | Write the report to a file. | The screen. |
| `--fail-on <failure\|warning>` | What makes the command fail. | `failure`. |

Headers go to MCP and A2A. They go to gRPC only when gRPC is expected or the address is `host:port`, because another service may answer a second protocol on the same host. `--ca-cert`, `--client-cert` and `--client-key` work as for other commands.

## Examples

<!-- not run: calls public servers -->
```bash
clrsig interop https://proceptio.com/api/demo/mcp
clrsig interop grpcb.in:443 --expect-protocol grpc
clrsig interop https://example.com/mcp --header-env Authorization=AGENT_TOKEN --spec openapi.yaml -f markdown -o agent.md
```

The first two are public demo servers that are not ours; do not send them real tokens or data.

## The verdict

| Verdict | Meaning |
|---|---|
| Problems found | a failure in a protocol that answers, an expected protocol that does not, nothing answers, or a failure in Agent readiness |
| Could not check | no problem found, but access was refused: give a token |
| Needs attention | warnings only |
| No problem found | none of the above, for what was checked. Read **Not covered** |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | No finding at or above `--fail-on`. |
| 1 | A finding, or it could not be checked. |
| 2 | Nothing could be tried: the command, a file or a variable was wrong. |
