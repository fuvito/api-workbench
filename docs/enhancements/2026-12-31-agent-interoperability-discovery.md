# Agent Interoperability: Discovery and Capability (IOP-119)

**Status:** Built 2026-12-31 on the feature branch.

## 1. Summary

The second validation area of `docs/product/2026-12-30-agent-interoperability-validation-domains.md`, after Protocols. Can another agent find this one, learn what it can do, and rely on it? Today we read what an agent declares. This checks whether the declarations are **true** and **enough to act on**.

## 2. Goals / non-goals

Goals: compare what is claimed with what answers; say what another agent would be missing; run no tool and send no message.

Not now: whether a skill or tool does what its description says (that is meaning, a later area), comparing two agents, registries, and using a language model to judge descriptions.

## 3. Requirement review

No new dependency, no new file format. It stays in `packages/core/interop`.

**Part of this exists already:** the agent card and its required fields, skills without a description, tools without a description or input schema, a declared list that cannot be read (MCP), reflection and health (gRPC). What is new is the comparison in both directions and a few checks of what is enough to act on.

**A smaller shape than I first suggested.** A separate screen beside Protocols would ask for the same address and token and make the same connection. Recommended instead: the checks run as part of each protocol check, the report groups them under **Claims**, and Overview gets one row, **Claims hold**. If the areas later need their own screens, the grouping is already there.

## 4. Design

### Claimed and answering

| Protocol | Claim | How it is checked without running anything |
|---|---|---|
| MCP | declares `tools`, `resources`, `prompts` | list each (done today for declared ones) |
| MCP | does **not** declare one of them | list it anyway: an answer is something undeclared |
| A2A | `streaming` | subscribe to a task that does not exist: "task not found" supports the claim, "unsupported" contradicts it |
| A2A | `pushNotifications` | ask for the notification settings of a task that does not exist, read the same way |
| A2A | `extendedAgentCard` | ask for the extended card (it only reads) |
| gRPC | none declared beyond reflection and health | nothing to add |

Each A2A answer is to be checked against the specification's text when built. Where a server's answer does not settle it, the result is **not checked**, never passed. Listing real tasks is never done: it would read other callers' data.

### Enough to act on

| Finding | Severity |
|---|---|
| A2A skill without examples or tags | note |
| A2A card says nothing about input or output types a caller can send | warning |
| MCP tool argument without a type or description | warning |
| A gRPC server another agent cannot learn anything about (no reflection) | note, as today |

New check IDs `CS-DISC-001` onwards. Saved agents compare the claims too: a capability no longer declared or no longer true is a change.

## 5. Phasing and acceptance

1. **MCP**, both directions and tool arguments: each case shown with a sandbox agent.
2. **A2A** claims and skills.
3. **Overview** row, saved-agent comparison and help.

## 6. Testing

Sandbox agents that claim what they do not do and do what they do not claim; core, CLI and browser tests.

## 7. Documentation

User guide, the CLI guide pages, What We Check, engineering changelog.

## 8. Risks

- Servers answer unsupported operations in many ways, so some claims will often be "not checked".
- A warning about thin descriptions can be noisy. The severities above are kept low for that.

## 9. Open decisions

1. **Inside the protocol checks, or a screen of its own?** Recommendation: inside, with the one Overview row.
2. **Probe what is not declared?** Recommendation: yes for MCP's three lists, which only read; nothing else.
3. **A claim that turns out false: failure or warning?** Recommendation: failure, because another agent will rely on it. Something undeclared is a note.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | After Protocols comes Discovery and Capability; write the proposal | Owner |
| 2026-12-31 | The three recommendations of section 9 are agreed | Owner |
| 2026-12-31 | A dedicated page as well, which shows the results; it has no form of its own and sends the reader to Overview when there is nothing to show | Owner asked for the page and left the form to us |
