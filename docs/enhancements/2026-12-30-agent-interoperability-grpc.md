# From Agent Readiness to Agent Interoperability

**Status:** Agreed and built: phases 0 to 4 (2026-12-30), on the branch `feature/agent-interoperability`, tested locally, not released. What came after is in [the backlog](../planning/agent-interoperability-backlog.md).
**Source:** [the owner's specification](../product/2026-12-30-agent-interoperability-spec.md), copied unchanged.
**The bigger picture:** [validation domains](../product/2026-12-30-agent-interoperability-validation-domains.md), for later.

## 1. Summary

**Agent Readiness grows into Agent Interoperability.**

Today Agent Readiness reads one thing, an OpenAPI schema, and says whether its operations are described well enough to be used by AI agents as tools. It sends no request.

Agent Interoperability goes further: it takes **one agent** (its URL and whatever else is needed to reach it), discovers how that agent communicates with others, tests it, and reports what it found.

The structure:

- **Agent Interoperability**
  - **Protocols**
    - **gRPC** (first), then REST, MCP, A2A, JSON-RPC, GraphQL, WebSocket and any other protocol an agent may use, one at a time.

## 2. Goals / non-goals

**Goals**

- Discover what an agent speaks and exposes.
- Check each protocol it speaks: can it be reached, does it follow the protocol, does it match its contract, do selected calls work.
- One report per agent: what passed, what failed, what was not checked and why. "It connected" is never shown as "it works".

**Not at the start**

- Comparing agents with each other, or testing how two agents work together. To be thought about later.
- Every protocol at once.

**Not touched**

- Contract Validation and Spec Conformance. Their pages, commands, checks and behaviour stay as they are.

## 3. From today to the target

| | Agent Readiness today | Agent Interoperability |
|---|---|---|
| Question | Is this API described well enough for agents to use? | How does this agent communicate, and does it do so correctly? |
| Input | An OpenAPI schema | An agent's URL and connection details |
| Method | Reads the schema | Discovers, connects, checks and calls |
| Protocols | None | gRPC first, then the others |

Today's schema check is kept. It becomes one part of Agent Interoperability: what can be said about an agent's REST interface from its OpenAPI schema alone.

## 4. Requirement review

- `CLAUDE.md` section 9 lists gRPC, GraphQL and WebSockets as out of scope, and section 1 names two purposes only. Both need changing: Agent Interoperability is its own area.
- gRPC needs new dependencies: `google.golang.org/grpc`, `google.golang.org/protobuf` and a `.proto` parser (`github.com/bufbuild/protocompile`).
- The source document calls Agent Readiness "initially focused on A2A". There is no A2A code in the repository today, so A2A is new work.
- The source document says "Protocol Contract Validation". The owner's name for it is **Protocols**, which also cannot be mistaken for Contract Validation.

## 5. Design

**Same project, for now.** Agent Interoperability may later become its own application, because it is quite different from the rest of the product. It starts here, since the desktop app, the CLI and the report formats can be reused, and is built so it can leave:

- its own packages, for example `packages/core/interop`, with one package per protocol;
- it may use shared code, but the rest of the product does not depend on it;
- a shared protocol framework only once a second protocol shows what is really common.

**User experience.** In the desktop app the "Agent Readiness" entry becomes "Agent Interoperability", holding Protocols (with gRPC in it) and the schema check beside it. The `agent-readiness` command keeps working. In the first version you give the address and say it is gRPC; later the tool works out from a URL which protocols the agent speaks.

**Results.** The product's existing failure, warning and note severities, with "not checked" notes for skipped, unsupported and inconclusive checks.

**Safety.** Nothing that can change data is called unless the user chooses it. Credentials are redacted. What an agent says about itself is treated as untrusted text.

## 6. Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 0 | Branch, scope change in `CLAUDE.md`, a test agent that speaks gRPC, in the sandbox project | The test agent runs on localhost |
| 1 | gRPC connection checks (CLI): DNS, TCP, TLS, HTTP/2, does it answer as gRPC | A closed port, a plain web server and a gRPC agent give different, correct reports |
| 2 | Contract from `.proto` files, a descriptor set or server reflection | Services and methods are listed; reflection being off is not a failure |
| 3 | One chosen unary call | Success, error status and timeout are reported as what they are |
| 4 | Agent Interoperability page in the desktop app | It shows the same findings as the CLI, and the schema check still works |

Later, each with its own proposal: protocol detection from one URL, MCP, A2A, REST, the other protocols, and perhaps comparing agents.

## 7. Testing

Real servers on localhost, no mocked clients. Each check has a test that proves it.

**Our own test agents** live in the sandbox project (`api-workbench-sandbox`), one per use case, so that every case we report can be produced on purpose. They start with gRPC (works, TLS, bad certificate, reflection on and off, contract differs, errors, slow) and grow with each protocol.

**A real agent** will be chosen by the owner, to check that the tool works on something we did not write. GitHub is a candidate. As far as I know it offers agents an MCP server and no gRPC one, so it would serve the MCP step; to be checked then. Desktop work gets Vitest and Playwright tests. Existing tests stay green. The branch is not pushed until the owner asks.

## 8. Documentation impact

User guide, What We Check, `CLAUDE.md`, engineering changelog, backlog. The website changes only after a release.

## 9. Risks

- Clear Signal's message blurs. Watch for this when deciding on a separate application.
- New dependencies make the program larger for everyone.
- Test agents we write ourselves may hide problems that real ones have; a real agent is the check on that.
- The sandbox today is one Python program on one port, serving REST. gRPC agents need another port and new dependencies there, so its rules must be extended.

## 10. Open decisions

1. Which real agent do we test against? The owner will find one.
2. None other: the test agents sit in an `agents/` folder in the sandbox, each its own process (agreed 2026-12-30).

## 11. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-30 | Agent Readiness evolves into Agent Interoperability; Protocol Contract Validation first, gRPC first | Owner |
| 2026-12-30 | Structure: Agent Interoperability contains a protocol level, which contains gRPC. This replaces the name "Protocol Contract Validation" | Owner |
| 2026-12-30 | The middle level is named **Protocols** (not "Protocol Interoperability") | Owner |
| 2026-12-30 | One agent at first, no comparing; Contract Validation and Spec Conformance are not touched | Owner |
| 2026-12-30 | Implementation later, in a branch, tested locally | Owner |
| 2026-12-30 | Allow gRPC and add Agent Interoperability to `CLAUDE.md` (done when the branch starts) | Owner |
| 2026-12-30 | Add `google.golang.org/grpc`, `google.golang.org/protobuf`, `github.com/bufbuild/protocompile` | Owner |
| 2026-12-30 | Stay in this project for now; decide again after gRPC and one of MCP or A2A | Owner |
| 2026-12-30 | Our own test agents for the use cases go in the sandbox project; a real agent too | Owner |
