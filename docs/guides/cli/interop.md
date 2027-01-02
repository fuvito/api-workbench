# clrsig interop

Runs every Agent Interoperability check that applies to one agent and gives one report: a verdict and summary first, then each check's own report. Experimental.

**No tool and no method is called, and no message is sent.** To call one, use [`mcp check`](mcp-check.md), [`a2a check`](a2a-check.md), [`ws check`](ws-check.md) or [`grpc`](grpc.md).

When a gRPC server lists the standard health service (`grpc.health.v1.Health`), the check asks it whether the server is serving. It is the one method called without being named.

For every protocol, a connection without TLS is a warning (`CS-…-007`) unless the address is on your own computer.

## What runs

| Address | REST and MCP | WebSocket | gRPC | A2A |
|---|---|---|---|---|
| `https://host/path` or `wss://…` | at the address | at the address, as `wss` | at its host and port (443), with TLS | the agent card at the address or its host |
| `http://host/path` or `ws://…` | at the address | at the address, as `ws` | at its host and port (80), without TLS | the agent card at the address or its host |
| `host:port` | not tried: they need a URL | not tried: needs a URL | at the address, with TLS | not tried: needs a URL |

Any web server answers HTTP, so **REST** is counted when an OpenAPI spec is found, when JSON is all that answers, or when you expect it.

Agent readiness runs when `--spec` is given.

## Options

| Option | What it does | Without it |
|---|---|---|
| `--expect-protocol <rest\|mcp\|websocket\|grpc\|a2a>` | This protocol must answer. Repeat for more. | A silent protocol is listed and not counted. |
| `--spec <file or URL>` | Also run Agent readiness on this OpenAPI spec. | It does not run. |
| `--header-env <name=VARIABLE>` | A header from an environment variable, such as a token. | None. |
| `--header <name=value>` | A header given on the line. Do not put secrets here. | None. |
| `--timeout <duration>` | How long to wait at each step. | `10s`. |
| `--format <text\|json\|markdown>`, `-f` | The form of the report. | `text`. |
| `--output <file>`, `-o` | Write the report to a file. | The screen. |
| `--fail-on <failure\|warning>` | What makes the command fail. | `failure`. |
| `--agent <file>` | Run the saved agent of this file; the address and the settings above come from it. | The address you type. |
| `--write-baseline` | With `--agent`: record what was found, to compare later runs with. | Nothing is recorded. |
| `--calls` | With `--agent`: make the calls of the agent file. | Nothing is called. |
| `--show-reply` | With `--calls`: put the replies in the report. | Replies are left out. |
| `--allow-writes` | With `--calls`: make the REST calls marked `changesData`. | They are refused. |

Headers go to REST, MCP, WebSocket and A2A. They go to gRPC only when gRPC is expected or the address is `host:port`, because another service may answer a second protocol on the same host. `--ca-cert`, `--client-cert` and `--client-key` work as for other commands; the client certificate is shown only to the scheme and host of the address, not to another that an A2A card or sign-in information names.

## Save an agent and see what changed

A saved agent is a file you commit. It holds no secret: a header names the environment variable that has its value.

```yaml
schemaVersion: "1"
name: Orders agent
address: https://agent.example.com/mcp
expect: [mcp]
headers:
  - name: Authorization
    env: ORDERS_AGENT_TOKEN   # holds the whole value, "Bearer …"
```

<!-- not run: example.com is a placeholder -->
```bash
clrsig interop --agent agents/orders.yaml --write-baseline
clrsig interop --agent agents/orders.yaml
```

A saved agent with no baseline says so under **Not covered**. The first records what the agent is now in `agents/orders.baseline.yaml`. The second says what differs: a protocol that stopped answering, a dropped version, a tool, skill or method that is gone or asks for more, and access that became open are failures; additions, new wording and fixed findings are notes. Findings that were there when you recorded are still reported and still count. Record again only when a change is meant: a run never updates the file by itself. A server that lists different things to different callers looks changed when the token is another.

An agent file names which variables are sent and where: read one you did not write before you run it.

## Calls

```yaml
calls:
  - protocol: mcp
    tool: find
    input: { id: "1" }
    contains: shipped
  - protocol: mcp
    tool: find
    input: {}
    expect: refused
  - protocol: rest
    operation: "GET /orders/{id}"
    input: { id: "1" }
  - protocol: grpc
    operation: grpc.health.v1.Health/Check
    input: { service: "" }
  - protocol: a2a
    input: { text: "Where is order 1?" }
```

<!-- not run: example.com is a placeholder -->
```bash
clrsig interop --agent agents/orders.yaml --calls
```

`--calls` makes the calls in the agent file and no other. A call really runs. A REST path is added to the base path of the spec's first server, or to the address without a spec, always on the agent's host; a REST call other than `GET` or `HEAD` needs `changesData: true` in the file and `--allow-writes`. For MCP and REST, wrong input is also sent where the call only reads, or has `wrongInput: true`. `--show-reply` puts the replies in the report; a reply may hold data you do not want kept.

A call with `again: true` is sent a second time when it succeeds, as a client would after a lost reply, so the agent may do the work twice. `same: order_id` names a field that must not change, and `idempotencyKey: true` sends one `Idempotency-Key` header with both. An A2A call with `cancel: true` cancels the task it starts while it runs.

## Examples

<!-- not run: calls public servers -->
```bash
clrsig interop https://proceptio.com/api/demo/mcp
clrsig interop grpcb.in:443 --expect-protocol grpc
clrsig interop https://example.com/mcp --header-env Authorization=AGENT_TOKEN --spec openapi.yaml -f markdown -o agent.md
```

The first two are public demo servers that are not ours; do not send them real tokens or data.

## The scope line

Under the verdict every report says how it was made: which protocols were tried and answered, with which versions, which headers and client certificate were sent (names only, never values), and when.

## The verdict

| Verdict | Meaning |
|---|---|
| Problems found | a failure in a protocol that answers, an expected protocol that does not, nothing answers, or a failure in Agent readiness |
| Could not check | no problem found, but access was refused (give a token), or an A2A card offers no interface this check speaks |
| Needs attention | warnings only |
| No problem found | none of the above, for what was checked. Read **Not covered** |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | No finding at or above `--fail-on`. |
| 1 | A finding, or it could not be checked; with `--calls`, also a check you asked for that could not be made. |
| 2 | Nothing could be tried: the command, a file or a variable was wrong. |
