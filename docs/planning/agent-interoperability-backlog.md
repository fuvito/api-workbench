# Agent Interoperability backlog

The work to grow Agent Readiness into Agent Interoperability. Design: [the proposal](../enhancements/2026-12-30-agent-interoperability-grpc.md). Source: [the owner's specification](../product/2026-12-30-agent-interoperability-spec.md).

**Phases 0 to 4 built 2026-12-30**; what was built after is ticked under **Later**. `☐` open, `☑` done (add the date or commit). Sizes: **S** about a day or less, **M** a few days, **L** a week or more; rough estimates. IDs are never reused.

All work is on the branch `feature/agent-interoperability`, tested locally, pushed to the remote, not merged and not released. Contract Validation and Spec Conformance are not touched.

## Phase 0: ground

| Done | ID | Item | Size |
|---|---|---|---|
| ☑ | IOP-001 | Create the branch; commit the three documents. | S |
| ☑ | IOP-002 | `CLAUDE.md`: allow gRPC, name Agent Interoperability as its own area, add the three dependencies to the stack. | S |
| ☑ | IOP-003 | Sandbox: `agents/` folder and its rules in the sandbox `CLAUDE.md`; each agent its own process, on localhost only. | S |
| ☑ | IOP-004 | Sandbox: first gRPC agent (unary methods, plaintext, reflection on) with its `.proto`. | S |

## Phase 1: can we reach it and is it gRPC (CLI)

| Done | ID | Item | Size |
|---|---|---|---|
| ☑ | IOP-010 | `packages/core/interop`: target, result and report types. | S |
| ☑ | IOP-011 | gRPC connection checks: address, DNS, TCP, TLS and certificate, HTTP/2, answers as gRPC. | M |
| ☑ | IOP-012 | New check IDs in `packages/core/checks` and What We Check, each with an evidence test. | S |
| ☑ | IOP-013 | Experimental `clrsig grpc` command: text and JSON, exit codes, surface snapshot and guide page. | M |
| ☑ | IOP-014 | Sandbox agents: TLS, certificate about to expire, plain web server, silent. | S |

## Phase 2: its contract

| Done | ID | Item | Size |
|---|---|---|---|
| ☑ | IOP-020 | Read `.proto` files and descriptor sets; list services and methods; clear message for a missing import. | M |
| ☑ | IOP-021 | Server reflection (`v1` and `v1alpha`); off is information, not a failure. | M |
| ☑ | IOP-022 | Report where the server differs from the supplied contract. | S-M |
| ☑ | IOP-023 | Sandbox: an agent without reflection, and a contract the echo agent differs from (the others already use the older reflection). | S |

## Phase 3: call it

| Done | ID | Item | Size |
|---|---|---|---|
| ☑ | IOP-030 | Call one chosen unary method with a JSON request and metadata; deadline; redaction. | M |
| ☑ | IOP-031 | Report success, error status and timeout as different results. | S |
| ☑ | IOP-032 | Sandbox agents: error statuses, needs credentials, wrong response. | S |

## Phase 4: desktop

| Done | ID | Item | Size |
|---|---|---|---|
| ☑ | IOP-040 | Rename the Agent Readiness entry to Agent Interoperability; the schema check stays inside it. | S |
| ☑ | IOP-041 | Protocols on the page, with gRPC in it: address, contract, call; same findings as the CLI. | L |
| ☑ | IOP-042 | Report download in the existing formats that fit. | M |
| ☑ | IOP-044 | CLI Command Builder entry for `clrsig grpc`. | S |
| ☑ | IOP-043 | Vitest and Playwright tests, user guide, engineering changelog. | M |

## Later, each with its own proposal

| Done | ID | Item |
|---|---|---|
| ☐ | IOP-100 | Try the tool on a real agent (the owner chooses it) and record what we missed. First trial 2026-12-31 on public demo servers, no tokens and no calls: MockMCP, Proceptio (MCP), Petstore (REST) and echo.websocket.org answered; Proceptio answers a broken message with a 500 web page (confirmed with curl); grpcb.in did not accept a connection on 9000 or 9001; no A2A agent and no protected server tried. 2027-01-01: the official A2A Hello World sample (a2a-sdk 1.1.0, run locally) answered, one message was completed, and it showed IOP-136 and IOP-137. |
| ☑ | IOP-101 | From one URL, work out which protocols the agent speaks. |
| ☐ | IOP-102 | MCP checks (GitHub is a candidate real agent). |
| ☐ | IOP-103 | A2A checks. [Proposal](../enhancements/2026-12-31-agent-interoperability-a2a.md) agreed 2026-12-31; `clrsig a2a check`, the screen and the Overview column built; a real agent still to be tried. Order after it: IOP-117, IOP-116, IOP-106, IOP-118. |
| ☑ | IOP-104 | REST as a protocol under Protocols. Owner, 2026-12-31: do not forget it. [Proposal](../enhancements/2026-12-31-agent-interoperability-rest-websocket.md), built 2026-12-31 on the branch. |
| ☑ | IOP-105 | WebSocket (owner, 2026-12-31: do not forget it), JSON-RPC, GraphQL and other protocols are not built. WebSocket: [Proposal](../enhancements/2026-12-31-agent-interoperability-rest-websocket.md), built 2026-12-31 on the branch. |
| ☐ | IOP-106 | gRPC streaming and comparing contract versions. |
| ☐ | IOP-107 | Check a caller against a provider: what one needs against what the other offers (concept review 2027-01-01; proposal first). |
| ☐ | IOP-108 | Decide: stay in this project or become its own application (after gRPC and one of MCP or A2A). |
| ☑ | IOP-109 | A main page for Agent Interoperability: the owner gives the agent's information once, every check runs together, and the result is a collection of reports that opens with a summary and a verdict from evaluating the results (owner, 2026-12-30: later). [Proposal](../enhancements/2026-12-31-agent-interoperability-overview.md) agreed and built 2026-12-31 (`clrsig interop` and the Overview screen). |
| ☑ | IOP-110 | When a server offers the standard gRPC health service (`grpc.health.v1.Health`), ask it with `Check` and report the answer; today it is only listed. Found on grpcb.in, 2026-12-30. Built 2026-12-31. |
| ☑ | IOP-111 | MCP phase 1: reach, speaks MCP (both generations), access; `clrsig mcp check`; sandbox agents. |
| ☐ | IOP-112 | MCP phase 2: tools, resources and prompts, tool definitions, compare with a saved list. Built 2026-12-30; still to do: list GitHub's tools with the owner's read-only token. |
| ☑ | IOP-113 | MCP phase 3: call one named tool. |
| ☑ | IOP-114 | MCP phase 4: the desktop page and CLI Command Builder. Its help offers two demo servers to try, `https://app.mockmcp.com/servers/fpFnWsRviXla/mcp` and `https://proceptio.com/api/demo/mcp`, with the `clrsig mcp check` commands beside them (owner, 2026-12-30). |
| ☑ | IOP-115 | `clrsig mcp` (our own server) serves MCP `2026-07-28` and keeps the older handshake (owner, 2026-12-30). |
| ☐ | IOP-116 | Check other real MCP servers, starting with GitHub's (`https://api.githubcopilot.com/mcp/`, the owner's own read-only token), and perhaps offer them in the app's **Server** list with what each needs (owner, 2026-12-31). |
| ☑ | IOP-117 | Save an agent: its address and settings (no secrets), to run again later and see what changed. Needs a file format with `schemaVersion`, so a proposal first (owner, 2026-12-31). [Proposal](../enhancements/2026-12-31-agent-interoperability-saved-agents.md) written and agreed 2026-12-31; built on the branch. |
| ☐ | IOP-118 | OAuth sign-in, so a protected agent is checked without pasting a token (owner, 2026-12-31). |
| ☑ | IOP-119 | Discovery and Capability: are an agent's claims true and enough to act on. [Proposal](../enhancements/2026-12-31-agent-interoperability-discovery.md) built 2026-12-31 on the branch. |
| ☑ | IOP-120 | Schema and Data: can data be exchanged with this agent. [Proposal](../enhancements/2026-12-31-agent-interoperability-schema.md) built 2026-12-31 on the branch, REST included. |
| ☐ | IOP-121 | Later (owner, 2026-12-31): documentation that explains the protocols for agents, what each is and how they differ, listed from most to least common (a judgement, not a measurement): REST, OpenAI-compatible chat API, MCP, Server-Sent Events, webhooks, WebSocket, GraphQL, gRPC, Kafka, JSON-RPC, MQTT, AMQP, A2A, SOAP, and ACP (folded into A2A). Of those not checked yet, suggested order for new checks: OpenAI-compatible chat API, Server-Sent Events, GraphQL. |
| ☑ | IOP-122 | Identity and Security. [Proposal](../enhancements/2026-12-31-agent-interoperability-security.md) built 2026-12-31 on the branch. |
| ☑ | IOP-123 | Invocation and Execution. [Proposal](../enhancements/2026-12-31-agent-interoperability-invocation.md) agreed 2026-12-31. MCP, REST, gRPC and A2A built. |
| ☑ | IOP-124 | Lifecycle and Resilience. [Proposal](../enhancements/2026-12-31-agent-interoperability-lifecycle.md) agreed and built 2026-12-31. |
| ☐ | IOP-125 | A finding that names many fields is hard to read: on Petstore the Schemas note (`CS-SCHEMA-006`) lists 42 identifiers on one line. Name a few and count the rest, or group by field. Found in the first trial, 2026-12-31. |

## From the concept review (2027-01-01)

[Review](../reports/check-2027-01-01.md) of the owner's [concept and roadmap](../product/2027-01-01-agent-interoperability-concept-and-roadmap.md). Proposed order: 126, 127, 128, 129, 130, then 107. 126 to 130 done 2027-01-01. The owner took the suggestion on each objection (2027-01-01). Order: IOP-100 and IOP-116 before IOP-107; multi-agent workflow tests are left out and decided with IOP-108. [Gaps and order](../product/2027-01-01-agent-interoperability-roadmap.md).

| Done | ID | Item | Size |
|---|---|---|---|
| ☑ | IOP-126 | What We Check says of `CS-INTEROP-002` that MCP, A2A and gRPC were tried; it is all five protocols. | S |
| ☑ | IOP-127 | gRPC contract comparison: a type change that still reads on the wire (such as `int32` to `int64`) is a warning that says what still changes, not the failure it is today; test each group of types. Correct What We Check and book chapter 10. | S |
| ☑ | IOP-128 | The definition, the twelve domains and a coverage table for each protocol (tested, not tested, not applicable) in the user guide and What We Check. Authorization is shown as not tested. | S |
| ☑ | IOP-129 | Book: chapter on the twelve domains and the testing layers, examples where shape agrees and meaning does not, workflow, resilience, observability and trust as not covered, single-agent or pair labelled, and no claim that every question applies to every protocol. | M |
| ☑ | IOP-130 | A scope line at the top of every report: address, protocols, versions, with or without a credential, time. | S |
| ☐ | IOP-131 | Later: capability negotiation and fallback, once a real agent shows what to look at. | M |
| ☐ | IOP-132 | Later: verify the signature of an A2A agent card. | M |
| ☐ | IOP-133 | Later: send a trace context header and report whether it comes back; it cannot show what happens inside. | S |
| ☐ | IOP-134 | Later, each needing a proposal: authorization checks (scopes, another caller's data) with two identities the user supplies. | L |
| ☑ | IOP-135 | Say whether a rate limit answer that happens to arrive tells the caller when to try again (`CS-LIFE-014`); never provoke one (2027-01-01). | S |
| ☑ | IOP-136 | Warn when the extended agent card is given to a caller with no credential: the A2A specification requires authentication (found on the official sample and built as `CS-A2A-027`, 2027-01-01). | S |
| ☑ | IOP-137 | Wording found on the same run: "a broken message is refused with 200" should say it was answered with an error; our own `messageId` is shown as `***` because it looks like a token. | S |
| ☑ | IOP-138 | Command line and Markdown mark a note as a note, as the app does (book review, 2027-01-01). | S |
| ☑ | IOP-139 | A saved agent with no baseline says that nothing was compared (book review, 2027-01-01). | S |
| ☑ | IOP-140 | The help of `--calls` says what it does, and that it does not compare with the baseline (book review, 2027-01-01). | S |
| ☑ | IOP-141 | Also try a made-up token shaped like a JWT (book review, 2027-01-01). | S |
| ☐ | IOP-142 | A report of `--calls` names every A2A line only `message`: say which message each line is about (found writing the two-agent chapter, 2027-01-01). | S |

## Decisions

- 2026-12-30: gRPC is allowed, three dependencies approved, stays in this project for now.
- 2026-12-30: our test agents live in an `agents/` folder in the sandbox project.
