# Agent Interoperability: MCP (IOP-102)

**Status:** Agreed 2026-12-30 with the four suggestions in section 10; phases 1 to 4 built on the feature branch (GitHub's tools not yet listed: needs a token), not released.

## 1. Summary

The second protocol under Agent Interoperability, **Protocols**. Give it the URL of an MCP server; it says whether the server can be reached and speaks MCP, which version, what it offers, what is wrong or doubtful in that, and, only when asked, what one chosen tool returns. GitHub's remote MCP server is the first real agent to try (IOP-100).

`clrsig mcp` already exists and is the other side: it makes `clrsig` an MCP server. This proposal does not change it.

## 2. Goals / non-goals

Goals: one server at a time; the same report shape as gRPC, so a later main page (IOP-109) can combine them; no call of a tool unless it is named.

Not in the first version: the stdio transport, an OAuth sign-in, calling several tools, judging the answers with a language model, comparing servers.

## 3. What the protocol looks like now

From the specification at modelcontextprotocol.io, read 2026-12-30 (the transport, tools, versioning and authorization pages; not yet the stdio, resources or prompts pages):

| | `2026-07-28` (latest found) | `2025-11-25` and earlier |
|---|---|---|
| Start | No handshake; each request carries its version in `_meta` and headers; `server/discover` | `initialize`, then `notifications/initialized` |
| Session | None | `Mcp-Session-Id` |
| Transport | One POST endpoint; the answer is JSON or an event stream | The same, plus a GET stream; `2024-11-05` used HTTP+SSE, now deprecated |

Both generations are in use, so the check must handle both: send the new form first, and fall back to `initialize` as the specification describes. Which one a server speaks is itself a finding.

## 4. Requirement review

- **Scope:** MCP is inside Agent Interoperability; Contract Validation and Spec Conformance are not touched.
- **Dependencies:** none new. JSON-RPC over `net/http` is small. The official Go SDK is not in the locked stack and would hide the protocol errors we want to report.
- **Size:** smaller than gRPC: no new libraries, and the page, sidebar and report exist.
- **Report format:** gains a list of tools, resources and prompts beside gRPC's services. Additive; gRPC is not released yet.

## 5. Design

Code in `packages/core/interop/mcpcheck`. Command: `clrsig mcp check <url>`. Page: **MCP** in the sidebar under **Protocols**.

Steps, one after the other; a step that cannot run is "not checked":

1. **Reach:** host name, TCP, TLS and certificate.
2. **Speaks MCP:** which version and generation; the response type; the status codes for an unknown method and an unsupported version.
3. **Access:** without a credential, is the answer a `401` that says where to sign in (`WWW-Authenticate` with `resource_metadata`)? Is a request with a foreign `Origin` refused with `403`, as the specification requires?
4. **Offer:** tools, resources and prompts, all pages.
5. **Tool definitions:** `inputSchema` present and an object, names unique, descriptions present, safety annotations. Annotations are reported as the server's claim, never as proof.
6. **Contract (optional):** compare the tools with a saved list: removed tool, changed or newly required input, changed output.
7. **Call (optional):** one named tool with JSON arguments. A protocol error, a tool error (`isError`) and a result that does not fit `outputSchema` are different findings.

**Safety:** a credential is read from an environment variable (CLI) or a password field (page), sent only to the host given (not followed to another by a redirect), and never written. Nothing is called without a name. Replies are masked and only in the report when asked for, as with gRPC.

**GitHub:** `https://api.githubcopilot.com/mcp/`, with your own read-only token in an environment variable and the header `X-MCP-Readonly: true`. The token is never pasted into a chat or a file in the repository.

## 6. Phases

| Phase | Content | Done when | Size |
|---|---|---|---|
| 1 | Reach, speaks MCP (both generations), access; `clrsig mcp check`; sandbox agents | Each sandbox agent gives its expected finding | M |
| 2 | Offer and tool definitions; compare with a saved list; try GitHub | GitHub's tools are listed; what we missed is recorded | M |
| 3 | Call one tool | Success, protocol error, tool error and timeout are told apart | S |
| 4 | Desktop page, CLI Command Builder, user guide, help with a test server | Same findings as the CLI; Vitest and Playwright pass | M |

## 7. Testing

Real local servers in Go tests. In the sandbox `agents/` folder: a new-generation server, an old-generation one, one that needs a token, one with poor tool definitions, one whose tools changed, one that answers as an event stream, one that returns errors, one that accepts any `Origin`, and a plain web server.

## 8. Documentation

CLI guide, user guide, What We Check (new `CS-MCP-…` IDs), engineering changelog. Backlog items IOP-111 onwards once this is agreed.

## 9. Risks

- The specification changed much between `2025-11-25` and `2026-07-28`, and many servers may not have moved. Test both, and date what the report assumes.
- A wrong finding about a correct server is worse than a missing one: a check that rests on "should" in the specification is a warning, not a failure.

## 10. Open decisions

| | Question | Recommendation |
|---|---|---|
| 1 | Command name | `clrsig mcp check <url>`, beside the existing `clrsig mcp`. |
| 2 | stdio servers (the check would start a program on your computer) | Later, with its own warning. HTTP first. |
| 3 | OAuth sign-in | Not now: a token from a variable covers GitHub. |
| 4 | Compare with a saved tool list | In the first version: it is what tells you a server changed. |

## 11. Decision log

- 2026-12-30: proposed.
- 2026-12-30: agreed. `clrsig mcp` is also upgraded to the newest version (IOP-115). The owner's demo servers to try and to offer in the app: `https://app.mockmcp.com/servers/fpFnWsRviXla/mcp` and `https://proceptio.com/api/demo/mcp`.
