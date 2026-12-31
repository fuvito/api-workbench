# `clrsig mcp check`

[← Guide index](README.md)

While it waits, a line on the screen says which step it is on and for how long. It is shown only at a terminal, never in a report, a file or a pipe.

`--arg name=value` is typed the same in every shell. The JSON of `--data` is not: the examples quote it for bash and PowerShell 7; Command Prompt and Windows PowerShell 5.1 need the inner quotes escaped, or give the name of a file.

## Purpose

Experimental, part of Agent Interoperability (Protocols). It asks an **MCP server** whether it can be reached and speaks the Model Context Protocol. It is the other direction of [`clrsig mcp`](mcp.md), which makes `clrsig` a server.

It checks, one layer after the other:

1. the host name, the TCP connection, and TLS with its certificate;
2. **MCP:** whether the server answers without a handshake (`2026-07-28`) or with `initialize` (older), and which version;
3. **Errors:** whether a method it does not have is refused as such;
4. **Access:** whether it asks for a credential, and whether it says where to sign in;
5. **Origin:** whether it refuses a request from a foreign web page;
6. **Tools, resources, prompts:** everything the server lists, page by page;
7. **Versions:** each published version is tried (`2026-07-28` without a handshake; `2025-11-25`, `2025-06-18` and `2025-03-26` with `initialize`), and the report says which work, which are refused and which clients cannot connect;
8. **Tool definitions:** names that cannot be told apart, missing or wrong input schemas, missing descriptions and safety hints.

**No tool is called unless you name it** with `--call`. Only Streamable HTTP is spoken: not servers started as a program (stdio).

## Synopsis

```text
clrsig mcp check <url> [flags]
```

## Options

| Option | What it does | Default and limits |
|---|---|---|
| `--header name=value` | A header to send with every request. Repeat for more. | Do not type a secret here. |
| `--header-env name=VARIABLE` | A header whose whole value is in an environment variable, such as `Authorization=MCP_TOKEN` with `MCP_TOKEN` holding `Bearer …`. Repeat for more. | The value is never written out. |
| `--call <tool>` | Call this one tool, for real. | Nothing is called. |
| `--data <JSON or file>` | The arguments for `--call`, a JSON object. Do not put secrets here. | No arguments. |
| `--arg <name=value>` | One argument for `--call`, in place of `--data`; repeat for more. A value the target declares as text stays text. | No arguments. |
| `--show-reply` | Put the reply in the report, likely credentials masked. It may hold personal data. | Off. |
| `--save-list <file>` | Save the tool list (JSON, with `schemaVersion`), to compare with later. Nothing is saved unless the whole list was read. | Not saved. |
| `--expect <file>` | Compare the tools with a saved list: gone, changed so that a caller can break, changed, new. The result of `tools/list` with a `tools` array is read too. | Nothing compared. |
| `--timeout <time>` | How long to wait at each step. | `10s` |
| `--format`, `-f` | `text`, `json` or `markdown`. | `text` |
| `--output`, `-o` | Write the report to this file. | The screen. |
| `--fail-on` | `failure` or `warning`. | `failure` |

The [options every command has](conform.md#options) apply too: certificates for a private CA or mutual TLS.

The credential goes only to the address you give: a redirect is reported, not followed. No HTTP proxy is used.

## Calling a tool

<!-- not run: calls a public server -->
```bash
clrsig mcp check https://app.mockmcp.com/servers/fpFnWsRviXla/mcp --call findOrder --data '{"order_id":"1001"}' --show-reply
```

That is a public demo server. A tool's name and its "only reads" hint are the server's own claims: call only what you are sure of. An error from the server, an error from the tool, no reply in time and a result that does not fit the tool's `outputSchema` are different findings.

## Has the server changed?

<!-- not run: example.com is a placeholder -->
```bash
clrsig mcp check https://example.com/mcp --save-list tools.json
clrsig mcp check https://example.com/mcp --expect tools.json
```

The first keeps what the server offers today; the second, run later or in CI, fails when a tool is gone or a caller could break, and warns when a tool describes itself differently. Keep the file with your project.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | No finding at or above `--fail-on`. |
| `1` | At least one. |
| `2` | Nothing could be tried: the command, a file or a variable was wrong. |

## Reading the result

Each step is `OK`, `FAIL`, `WARN` or `--` (not checked), with why and how to fix a finding. Every check is in [What We Check](../../../apps/desktop/wails/help/what-we-check.md). A clean report says the server can be talked to, not that its tools are right.

Some requests are sent more than once (without your headers, and with a foreign `Origin`). On an older server each may open a session, which is closed again.

## Related commands

[`mcp`](mcp.md), [`grpc`](grpc.md).
