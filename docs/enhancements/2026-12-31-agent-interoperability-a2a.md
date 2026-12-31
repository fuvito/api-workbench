# Agent Interoperability: A2A (IOP-103)

**Status:** Agreed 2026-12-31 (the four recommendations of section 9). Phases 1 to 4 built.

## 1. Summary

The third protocol under **Protocols**: A2A (Agent2Agent), the protocol made for one agent to talk to another. Give it an agent's address; it reads the agent's public card, says whether the agent answers as the card says, what it offers and what is wrong or doubtful, and, only when asked, sends one message.

## 2. Goals / non-goals

Goals: one agent at a time; the same report shape as gRPC and MCP; a third column in **Overview**; nothing runs unless asked.

Not in the first version: streaming, push notifications, following a long task, verifying card signatures, an OAuth sign-in, the extended card, agent registries.

## 3. The protocol now

From a2a-protocol.org and the project's GitHub releases, read 2026-12-31. The release page shows `1.0.1` while the specification page calls `1.0.0` the latest. Parts of the data model and the error table were read only as summaries, so each is to be checked against the specification's own text when built.

| | `1.0` | `0.3` and earlier |
|---|---|---|
| Card | `/.well-known/agent-card.json`, with `supportedInterfaces[]` (URL, binding, version) | `agent-card.json` (before 0.3: `agent.json`), with `url` and `preferredTransport` |
| Methods (JSON-RPC) | `SendMessage`, `GetTask`, … | `message/send`, `tasks/get`, … |
| Version header | `A2A-Version` on every request | none |
| Bindings | JSON-RPC, HTTP+JSON, gRPC | the same three |

`1.0` requires in a card: `name`, `description`, `supportedInterfaces`, `version`, `capabilities`, `defaultInputModes`, `defaultOutputModes`, `skills`.

## 4. Design

### What is checked

| Step | What it does |
|---|---|
| Host name, TCP, TLS | as for the other protocols |
| Agent card | found, readable JSON; which generation |
| Card contents | required fields, at least one interface this check speaks, skills with a description |
| Interface | the card's URL is reachable and is `https`; a URL on **another host** is said plainly |
| Speaks A2A | asks for a task that does not exist (`GetTask`): a correct agent answers "task not found". It reads only and runs nothing |
| Access | what the card says it requires, against what happens without a credential |
| Offers | the skills, listed |
| Signature | says whether the card is signed; it is not verified |
| Message | only with `--send "text"` |

### Command and screen

`clrsig a2a check <address>` with `--header`, `--header-env`, `--send`, `--show-reply`, `--timeout`, `--format`, `--output`, `--fail-on`. The address is a host (`https://agent.example.com`) or the card's own URL.

The screen is **Protocols → A2A**, like MCP: check, then **Send message** as a button of its own. **Overview** gets an **A2A** column, and `clrsig interop` looks for the card at the host of the URL.

### Security

- **The card chooses where requests go.** A credential is sent only to the host you gave. An interface on another host is probed without it, and `--send` to that host needs `--allow-host`.
- A message can make an agent act. It is sent only when asked, once, and the reply is shown only with `--show-reply`, masked.
- Redirects are not followed; no proxy; as in the MCP check.

### Code

`packages/core/interop/a2acheck`, on the shared report and `reach`. No new dependency: `net/http` and the JSON-RPC handling already written. An interface that is gRPC only is reported, and the gRPC check can be opened for it.

## 5. Phasing and acceptance

1. **Card.** Reach, find and read the card; each sandbox agent gives the expected finding.
2. **Speaks and access.** The probe over JSON-RPC and HTTP+JSON, both generations.
3. **One message.** Success, a task left waiting for input or sign-in, a failure and a timeout are told apart.
4. **Desktop and Overview.** The screen, the column, and the help with a **Server** list.

## 6. Testing

Test agents in the sandbox `agents/` folder: a correct 1.0 agent, a 0.3 agent, a protected one, and broken cards. Core tests with local servers; CLI, Vitest and Playwright as for MCP.

## 7. Documentation

User guide, `docs/guides/cli/a2a-check.md`, `what-we-check.md` (`CS-A2A-…`), the engineering changelog.

## 8. Risks

- The protocol changed much between 0.3 and 1.0 and may change again.
- **No public test agent is known to need no sign-in.** Until the owner names one, only our own agents prove the check, and they share our reading of the specification.

## 9. Open decisions

1. **Also speak 0.3?** Recommendation: yes. Agents in use are likely to be on it, as with MCP's older handshake.
2. **May the check call `GetTask` with an invented ID to prove the agent speaks A2A?** Recommendation: yes; it reads nothing real and runs nothing.
3. **Verify card signatures now?** Recommendation: no, only say whether there is one.
4. **A real agent to try (IOP-100)?** Recommendation: you name one; the Server list in the help waits for it.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | Write the proposal; after A2A: save an agent, other MCP servers, gRPC streaming, OAuth | Owner |
| 2026-12-31 | Reports name protocol versions, MCP by trying each; Overview and `clrsig interop` include A2A | Owner (versions), built |
| 2026-12-31 | Agreed as recommended: also 0.3; probe with `GetTask`; say whether signed, do not verify; the owner names a real agent | Owner |
