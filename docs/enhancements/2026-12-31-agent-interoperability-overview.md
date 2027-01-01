# Agent Interoperability: one page that runs every check (IOP-109)

**Status:** Agreed 2026-12-31 with the four recommendations of section 9; phases 1 (core and CLI) and 2 (desktop) built on the feature branch, not released.

## 1. Summary

Today gRPC, MCP and Agent readiness are separate screens, each asking for the agent again. A first screen, **Overview**, asks once, runs every check that applies, and gives one report: a verdict and summary on top, each check's report below.

## 2. Goals / non-goals

Goals: one agent at a time; find out which protocols it answers (IOP-101, for gRPC and MCP); a summary that says how far it reaches; the existing checks reused, not rewritten.

Not in this version: A2A, REST and other protocols; calling a tool or a method; comparing agents or earlier runs; saving the agent's information to a file; a score.

## 3. Requirement review

- Fits `CLAUDE.md`: the logic is in `packages/core/interop`, the CLI and desktop only call it; no new dependency; Contract Validation and Spec Conformance are untouched.
- Size: medium. A new core package, a command and a screen.
- Necessity: with two protocols the saving is small; it grows with each one. **Smaller alternative:** only try to detect the protocol and send you to its screen.

## 4. Design

### What you give

| Field | Needed | Used by |
|---|---|---|
| Address: `https://host/path` or `host:port` | yes | MCP and gRPC |
| Token | no | sent as `Authorization: Bearer …` to that address only, never saved or written |
| Expected protocols (tick) | no | see the verdict |
| OpenAPI spec (file or address) | no | Agent readiness |

Certificates, a `.proto` contract and a saved tool list stay under **More options**.

### What runs

| Address | MCP | gRPC |
|---|---|---|
| `https://host/path` | at the address | at `host:port` of it (443), with TLS |
| `http://host/path` | at the address | at `host:port` of it (80), without TLS |
| `host:port` | not tried: MCP needs a URL | at the address, with TLS |

Agent readiness runs when a spec is given. **Nothing is called.** To call a tool or method, each result has **Open**, which goes to that screen with the fields filled in.

### Spoken, not spoken, broken

One address rarely speaks both protocols, so silence from one is not a fault.

| Result of a protocol | Meaning |
|---|---|
| Answers | its findings count |
| Not found | it did not answer, and you did not expect it: listed, not counted |
| Missing | you ticked it as expected and it did not answer: a failure |
| Could not check | access was refused: give a token |

If the host cannot be reached at all, that is said once, not once for each protocol.

### Verdict

| Verdict | When |
|---|---|
| **Problems found** | a failed step in a protocol that answers, a Missing one, nothing answers, or a failure in Agent readiness |
| **Could not check** | no problem found, but access was refused |
| **Needs attention** | warnings only |
| **No problem found** | none of the above |

"No problem found", not "good": the summary always lists what was not checked, starting with "no tool or method was called".

### The report

1. Verdict, address and time.
2. Summary: in the desktop app a table, one column for each protocol and one row for each question (owner, 2026-12-31: "a matrix view"); in the CLI one line per check. Then the failures and warnings with their check IDs.
3. Not covered.
4. The full report of each check, as its own screen shows it today.

Download as Markdown or JSON. The JSON has its own `schemaVersion` and holds the existing reports unchanged.

### Command line

`clrsig interop <address>`, with `--header-env`, `--expect-protocol mcp|grpc`, `--spec`, `--format`, `--output`, `--fail-on`. Exit codes as the other checks.

## 5. Phasing and acceptance

1. **Core and CLI.** Each sandbox agent gives the expected verdict; a gRPC-only and an MCP-only agent are not failed for the protocol they do not speak.
2. **Desktop.** **Overview** is the first entry in the sidebar; the summary is visible without scrolling; **Open** fills in the protocol's screen.

## 6. Testing

Core tests with local servers for every row of the two tables above; CLI tests; Vitest and Playwright for the screen.

## 7. Documentation

User guide, a CLI guide page, `what-we-check.md` for new check IDs, the engineering changelog.

## 8. Risks

- **A second protocol is probed on the same host, with the token.** It is the host you gave, but a different service may answer there. Mitigation: the gRPC probe sends no token unless gRPC is expected or is the only protocol that can be tried (`host:port`).
- Waiting time adds up when nothing answers. The waiting line names the check that is running.
- A summary invites reading "No problem found" as approval. Hence the list of what was not checked.

## 9. Open decisions

1. **Detect the protocols, or you pick them?** Recommendation: detect, with an optional "expected" tick.
2. **May the overview call anything?** Recommendation: no.
3. **Is Agent readiness part of it?** Recommendation: yes, only when a spec is given.
4. **Name of the screen and command?** Recommendation: **Overview** and `clrsig interop`.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-30 | A main page that runs all checks, with a summary and verdict: later (backlog) | Owner |
| 2026-12-31 | Detect protocols with an optional expected tick; call nothing; Agent readiness only with a spec; names **Overview** and `clrsig interop` ("next") | Owner |
| 2026-12-31 | The desktop summary is a matrix | Owner |
