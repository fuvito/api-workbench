# Agent Interoperability: Lifecycle and Resilience (IOP-124)

**Status:** Agreed 2026-12-31. Steps 1 (probes that call nothing) and 2 (send it again) built on the feature branch.

## 1. Summary

The sixth validation area: does the agent still behave when a conversation is more than one request and one reply? Sessions that end, tasks that finish or are cancelled, a request sent again after a lost reply, and a request that is broken.

It covers domain 6 (State and Lifecycle) and domain 7 (Error Handling and Resilience) of [the bigger picture](../product/2026-12-30-agent-interoperability-validation-domains.md), as its roadmap groups them.

## 2. Goals / non-goals

Goals: check the lifecycle rules each protocol states, check that a bad request does not break the agent, and check what happens when one of your calls is sent twice or cancelled.

Not now: load, speed and rate limits (Observability and Performance), streaming and push notifications, dropped-network simulation, and an agent that calls another agent (Cross-Agent).

## 3. Requirement review

No new dependency and no new command. **Already there:** each check has a time limit and reports a timeout, MCP sessions are opened and closed, and A2A polls a running task. **Missing:** anything that tests what happens after that.

Retry and cancel add fields to a saved call, so `format-spec.md` changes with them.

An agent seen from outside does not show everything. Whether it really stopped working on a cancelled request, or did a thing twice inside, cannot be seen; the report says so instead of passing it.

## 4. Design

### Asked without calling anything

These run with the protocol's own check, as the Identity and Security probes do.

| Check (`CS-LIFE-001` onwards) | Protocols | Severity |
|---|---|---|
| A made-up session ID is served instead of refused (404) | MCP, where the server gives session IDs | failure |
| A session the client closed is still served | MCP, where the server allows closing | failure |
| Cancelling a made-up task does not get "task not found" | A2A | warning |
| A broken message gets a server error or no reply, instead of a clear refusal | MCP, A2A, WebSocket, JSON-RPC errors | warning |
| The agent does not answer a normal request after the broken one | MCP, A2A, WebSocket, gRPC | failure |

Ping and close of a WebSocket are already checked (`CS-WS-012`, `CS-WS-013`) and are shown with these. The WebSocket broken message is a frame of an undefined type, which the standard says ends the connection.

A protocol version or server without the feature gets a note, not a pass.

### On your calls

Two settings on a saved call. They follow the same safety rules as Invocation: nothing runs until you press **Run calls**.

**Send it again.** The same request is sent a second time, as a client would after a lost reply. You say what must stay the same, for example the field `order_id`, and optionally that an `Idempotency-Key` header goes with both.

| Check | Severity |
|---|---|
| The second send gets a server error | failure |
| The named field differs in the second reply, so the work looks to have been done twice | failure |
| No field was named, so only the two outcomes were compared | note |

A call that changes data is sent twice only when it is marked **changes data** and **send again**.

**Cancel it** (A2A only). The message is sent and its task cancelled while it runs.

| Check | Severity |
|---|---|
| A running task cannot be cancelled and the agent does not say why | warning |
| A cancelled task later reports completed | failure |
| A finished task is "cancelled" without an error | warning |
| The task finished before it could be cancelled | note |

**Screens.** **Lifecycle & Resilience** in the left panel shows the last results and says which check to run on which page. The two settings sit on each call in **Invocation & Execution**. Overview gets the row **Lifecycle**.

**CLI.** Nothing new: the protocol checks and `clrsig interop <agent file> --calls`.

## 5. Phasing and acceptance

1. The probes that call nothing, and the page.
2. Send it again.
3. Cancel (A2A).

Each phase ends with a sandbox agent that fails in the named ways.

## 6. Testing

Core tests, sandbox agents, unit and browser tests.

## 7. Documentation

User guide, What We Check, format spec, engineering changelog.

## 8. Risks

- Sending a call twice can do a thing twice on a live system. That is the fault being looked for, so the page says this before running.
- A server may treat broken messages as an attack and block the caller. Only one is sent in each check.

## 9. Open decisions

1. **Run the probes that call nothing as part of each protocol check?** Recommendation: yes.
2. **Include Send it again, although it repeats real work?** Recommendation: yes, one call at a time, marked by you.
3. **Include A2A cancel?** Recommendation: yes, last; drop it if no agent you care about runs long tasks.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | "Will do that later continue": try a real agent later, carry on | Owner |
| 2026-12-31 | "Yes": build the checks as proposed, starting with step 1 | Owner |
| 2026-12-31 | A2A asks to cancel a made-up task: asking for one is already `CS-A2A-015` | Claude |
