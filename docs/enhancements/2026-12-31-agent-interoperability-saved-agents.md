# Agent Interoperability: save an agent and see what changed (IOP-117)

**Status:** Done on the branch 2026-12-31 (phases 1 to 3); not released.

## 1. Summary

Today an agent is typed in again for every check, and nothing says what is different from last time. Save the agent once in a file, run it again, and be told what changed: versions, tools and skills, access, and new or fixed findings.

## 2. Goals / non-goals

Goals: one file for one agent; no secret in it; the same result from the app, `clrsig` and CI; only differences reported, in words that say whether a caller can break.

Not now: comparing two different agents, a history of many runs, scheduling, sharing outside your own repository.

## 3. Requirement review

A new file format, so `schemaVersion`, atomic writes and `format-spec.md` apply. It reuses the idea of a baseline that `conform` and `agent-readiness` already have. No new dependency. It stays in `packages/core/interop`. The smaller alternative, keeping only the MCP tool list (`--save-list`), exists and covers one protocol and no settings.

## 4. Design

### The agent file

`agents/<name>.yaml` in the workspace, meant to be committed.

```yaml
schemaVersion: "1"
name: Orders agent
address: https://agent.example.com/mcp
expect: [mcp]
headers:
  - name: Authorization
    env: ORDERS_AGENT_TOKEN   # the variable's name; a value is never written
spec: ../specs/orders.yaml    # optional, as are protos, caFile, clientCertFile, clientKeyFile
timeoutSeconds: 10
```

Unknown keys are errors; `x-` keys are kept. A value for a header is refused, so a token cannot be committed by mistake.

### The baseline

`agents/<name>.baseline.yaml`, written **only when you ask**. It holds what was found, not the report: per protocol whether it answers and its versions; tools with their inputs, skills, gRPC methods; how access is protected; finding IDs. No times and no replies, so the file changes only when the agent does.

### What a later run says

| Change | Counts as |
|---|---|
| a protocol stops answering, a version is dropped, a tool or method is gone or needs more input | failure |
| access became open | failure |
| a new failure or warning | as that finding |
| something added, a description changed, a finding fixed | note |

### Command and screen

`clrsig interop --agent agents/orders.yaml`, with `--write-baseline` to record. With a baseline file beside the agent file, changes are reported and the exit code follows `--fail-on`. **Overview** gets **Saved agents** (open, save, save as baseline) and a **Changes** section above the matrix. A token is read from the named variable, or typed for this run.

## 5. Phasing and acceptance

1. **File.** `clrsig interop --agent` gives the same report as the same options typed out; a secret in the file is refused.
2. **Changes.** Each row of the table above is reproduced with a sandbox agent.
3. **Desktop.**

## 6. Testing

Core tests for reading, writing and each kind of change; CLI, service and browser tests; a sandbox agent that can be changed between two runs.

## 7. Documentation

`format-spec.md`, user guide, `docs/guides/cli/interop.md`, What We Check (`CS-INTEROP-…`), engineering changelog.

## 8. Risks

- Some servers list different things to different callers, so a run with another token can look like a change.
- A file format is a promise. It stays marked experimental with the rest.

## 9. Open decisions

1. **Where does it live?** Recommendation: in the workspace `agents/` folder, committed, so CI can run it.
2. **Write the baseline only when asked?** Recommendation: yes. A run that updates it by itself would hide a change the second time.
3. **May the file hold a header value at all?** Recommendation: no, only the name of a variable, also for headers that are not secret. Simple and safe.
4. **A version that is dropped: failure or warning?** Recommendation: failure; callers of that version stop working.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | Save an agent comes after A2A | Owner |
| 2026-12-31 | Agreed as recommended (section 9) | Owner |
| 2026-12-31 | Findings that were there when the baseline was recorded are still reported and still count; a baseline says what changed, it does not accept findings | Built so; the owner may change it |
