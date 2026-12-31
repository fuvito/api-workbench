# Agent Interoperability: REST and WebSocket under Protocols (IOP-104, IOP-105)

**Status:** Built 2026-12-31 on the feature branch. Comes before [Schema and Data](2026-12-31-agent-interoperability-schema.md).

## 1. Summary

Two more checks under **Protocols**, beside gRPC, MCP and A2A, each with its own screen, `clrsig` command, Overview column and sandbox agents.

## 2. Goals / non-goals

Goals: say how an agent's REST or WebSocket endpoint can be reached and used by another agent, and what is wrong with it.

Not now: calling the operations of a spec, comparing a server with its spec (that is Spec Conformance, unchanged), WebSocket message contracts such as AsyncAPI, and load.

## 3. Requirement review

- **A rule changes:** `CLAUDE.md` lists WebSockets as out of scope. The owner agreed to the same exception as gRPC has: in Agent Interoperability only.
- **No new dependency:** the WebSocket handshake and frames needed here are written on the standard library.
- **REST has no handshake.** Any web server answers HTTP, so the check cannot prove that something is REST. It reports what it saw.

## 4. Design

### REST (`clrsig rest check <address>`, `CS-REST-001` onwards)

Sends `GET` and `OPTIONS` only: to the address, to the usual places of an OpenAPI spec, and to one path that does not exist. A token or header goes only to the host you gave.

| Question | Finding when not |
|---|---|
| Reachable, and encrypted | failure for unreachable or a bad certificate, warning for plain HTTP |
| Without a token: refused, or open | a note that says which; a `401` without `WWW-Authenticate` is a warning |
| Is a path that does not exist a clear error | warning for `200`, or an error with no readable body |
| Does an error give away internals (stack trace, server versions) | warning |
| Can another agent find an OpenAPI spec | note when none is found |

The verdict is **answers over HTTP**, and adds what was seen: JSON, a spec.

### WebSocket (`clrsig ws check <address>`, `CS-WS-001` onwards)

| Question | Finding when not |
|---|---|
| Does the opening handshake answer as the standard says | failure |
| Encrypted (`wss`) | warning |
| Is a connection from a foreign web page refused | warning |
| Is a ping answered, and a close answered | warning |
| Is an offered subprotocol agreed (`--subprotocol`) | failure when asked for and not agreed |

A message is sent only when asked (`--send`), and the first reply is shown with `--show-reply`.

### Screens and Overview

Two screens like the A2A screen, with a **Try it** panel of sandbox agents. Overview gets the columns **REST** and **WebSocket** and two boxes under **Must answer**. Because many servers answer HTTP, the REST column says **answers** only when JSON or a spec was seen. WebSocket is tried for `ws`, `wss`, `http` and `https` addresses.

## 5. Phasing and acceptance

1. REST: core, command, screen, sandbox agents (good, open errors, no spec, token).
2. WebSocket: the same (good, foreign pages accepted, no pong, token).
3. Overview columns, saved agents (`expect` gains both, documented in `format-spec.md`), help.

## 6. Testing

Core tests with local servers, sandbox agents, unit and browser tests.

## 7. Documentation

`CLAUDE.md` exception, user guide, CLI guide pages, What We Check, `format-spec.md`, engineering changelog.

## 8. Risks

- Overview's table grows to five protocol columns and has to stay readable.
- Some servers answer every path with a web page, which the REST check reports as an unclear error answer.

## 9. Open decisions

1. **Order:** REST first, then WebSocket? Recommendation: yes.
2. **GET requests on the given address without asking again?** Recommendation: yes; pressing Check is the request.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | REST and WebSocket are not to be forgotten; one proposal for both, ahead of Schema and Data, with the WebSocket exception in `CLAUDE.md` | Owner |
| 2026-12-31 | Agreed with both recommendations | Owner |
| 2026-12-31 | Protocols are listed from the most to the least common: REST, MCP, WebSocket, gRPC, A2A | Owner asked for the order; the ranking is a judgement |
| 2026-12-31 | In Overview, REST is counted with a spec found, with JSON when no other protocol answered, or when expected, so that an MCP server's HTTP errors are not reported as REST findings | Built so; the owner may change it |
