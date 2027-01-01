# Agent Interoperability: Invocation and Execution (IOP-123)

**Status:** Agreed 2026-12-31. All phases (MCP, REST, gRPC, A2A) built on the feature branch.

## 1. Summary

The fifth validation area: can another agent call this one's operations and get what it expects? It is the first area that makes the agent do real work.

## 2. Goals / non-goals

Goals: run the calls you name, check the replies, check that wrong input is refused clearly, and repeat it later.

Not now: choosing tools or making up input by itself, timing and load, retries and cancellation (the Lifecycle area), and judging whether an answer is correct beyond what you state.

## 3. Requirement review

No new dependency. **Already there:** one call at a time on the protocol screens and CLI (MCP `--call`, gRPC `--call`, A2A `--send`, WebSocket `--send`); MCP checks the result against the tool's `outputSchema`, gRPC checks it against the contract. **Missing:** a call for REST, wrong input, several calls, and saving them.

This changes the saved agent file (a new `calls` list), so `format-spec.md` changes with it.

## 4. Design

**Calls.** A list on a saved agent. Each names the protocol, the tool, method or operation, the input, and what you expect: success or a refusal, and optionally text the reply must contain. The check never adds a call of its own.

| Check (`CS-CALL-001` onwards) | Severity |
|---|---|
| A call expected to succeed fails, or one expected to be refused succeeds | failure |
| The reply does not fit the declared schema (MCP, gRPC, and REST from its OpenAPI spec) | failure |
| The reply lacks the text you expect | failure |
| Wrong input (a required field left out, a wrong type) is accepted | failure |
| Wrong input causes a server error, or a refusal that does not say what is wrong | warning |
| A task is still running when the time is up (A2A) | warning |
| Wrong input was not tried, and why | note |

**What is safe to run.**
- Only your calls run, and only when you press **Run calls**. **Run all checks** on Overview still calls nothing.
- REST: `GET` and `HEAD` run as named. Any other method needs **changes data: yes** on the call (`--allow-writes` in the CLI).
- Wrong input can be carried out by a server that does not validate. It is sent only for `GET`, for MCP tools marked `readOnlyHint`, or when you tick **also try wrong input** on a call that you know is safe.

**Screens.** **Invocation & Execution** in the left panel: the calls of the chosen agent, add one from the listed tools or operations (fields filled from the schema), **Run calls**, and a result for each. Overview gets the row **Calls work** from the last run.

**CLI.** `clrsig interop <agent file> --calls`. Exit code 1 on a failure, as elsewhere.

Replies are not stored; credentials are masked in what is shown.

## 5. Phasing and acceptance

1. MCP: saved calls, results, wrong input, page and CLI.
2. REST, with the method rule above.
3. gRPC and A2A.

Each phase ends with a sandbox agent that fails in the named ways.

## 6. Testing

Core tests, sandbox agents, unit and browser tests.

## 7. Documentation

User guide, What We Check, CLI guide, format spec, engineering changelog.

## 8. Risks

- A call can change data on a live system. Nothing runs unasked, and the page says what will be sent where.
- A `GET` or a tool marked read-only may still change something; that mark is the server's own claim.

## 9. Open decisions

1. **Only calls you name?** Recommendation: yes. Never pick a tool automatically.
2. **Allow calls that change data?** Recommendation: yes, marked one by one.
3. **Start with MCP only and try it before REST, gRPC and A2A?** Recommendation: yes.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | "Go": write the Invocation and Execution proposal | Owner |
| 2026-12-31 | "Yes" to the three recommendations: build MCP first | Owner |
| 2026-12-31 | "I will check later proceed with next items": build REST, gRPC and A2A | Owner |
