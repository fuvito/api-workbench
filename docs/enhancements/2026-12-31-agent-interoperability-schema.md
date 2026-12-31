# Agent Interoperability: Schema and Data (IOP-120)

**Status:** Built 2026-12-31 on the feature branch.

## 1. Summary

The third validation area: can another agent build data this one accepts, and read what it sends back? Discovery and Capability asks whether something is there; this asks whether its data can be exchanged without errors or guessing.

## 2. Goals / non-goals

Goals: find schemas that are wrong, that many clients cannot handle, or that leave a value open to two readings; say when a change to a saved agent breaks callers; run no tool and send no message.

Not now: comparing two agents with each other, generating test data and calling tools with it, OpenAPI specs (Spec Report and Agent readiness cover those), and judging meaning from descriptions.

## 3. Requirement review

No new dependency. `packages/core/interop` only.

**Already there:** MCP tool schemas that are missing or not an object, arguments without a type, a reply checked against `outputSchema` when you call a tool, and gRPC server against contract.

**One format change:** a saved agent's baseline holds argument names only. To say that a change breaks callers it must hold their types too. `format-spec.md` changes with it; an older baseline still loads and only compares names.

**How far it reaches:** MCP is where nearly all of this applies, because its tools carry schemas. A2A declares media types, not the shape of data. gRPC is typed by its contract. The page says so.

## 4. Design

Checks on the MCP tool schemas (`CS-SCHEMA-001` onwards):

| Finding | Severity |
|---|---|
| A schema that contradicts itself: a default, example or `enum` value that does not fit the type, an empty `enum`, `minimum` above `maximum` | failure |
| A `$ref` that leads nowhere | failure |
| A `$ref` to another document, which a client may not fetch | warning |
| Constructs many clients do not handle: a choice of shapes (`anyOf`, `oneOf`) at the top of the input | warning |
| A date or time argument with no `format` and no time zone in its description | warning |
| A whole number used as an identifier, which some languages round when it is very large | note |

A2A: a skill whose input or output types hold none of the common ones (`text/plain`, `application/json`): note.

**Saved agents:** breaking changes to a tool's input are failures (an argument's type changes, a new argument is required, an `enum` loses a value); additions are notes.

**Page:** **Schema & Data** in the left panel, built like Discovery & Capability: it shows the last results, with **Run again** and **Clear**. For each tool: its arguments with type, required, format, and the findings. Overview gets one row, **Data can be exchanged**.

The date check reads names and descriptions, so it is marked **heuristic**, as Agent readiness does.

## 5. Phasing and acceptance

1. MCP schema checks and the page, each finding shown by a sandbox agent.
2. Types in the baseline and breaking changes.
3. A2A types, Overview row, help.

## 6. Testing

Core tests for each finding, a sandbox agent with faulty schemas, unit and browser tests for the page.

## 7. Documentation

User guide, What We Check, `format-spec.md`, engineering changelog.

## 8. Risks

- JSON Schema is large; a check that cannot read a construct says **not checked**.
- "Constructs many clients do not handle" changes over time. Keep the list short.

## 9. Open decisions

1. **A page of its own, like Discovery?** Recommendation: yes, for the same look and behaviour.
2. **Include the date and time heuristic?** Recommendation: yes, as a warning marked heuristic.
3. **Calling tools with generated data?** Recommendation: not now. It changes things on a real agent.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-31 | "Next": write the Schema and Data proposal | Owner |
| 2026-12-31 | Go ahead, with the three recommendations; REST is covered too, from the OpenAPI spec the REST check finds | Owner |
