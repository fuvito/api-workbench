# Say what a finding means for code that calls the API (B-243)

Status: **In progress**: phase 1 built 2026-12-28, not released

## Summary

**How to fix** assumes the spec is yours. With a vendor's spec you cannot change it, and you need to know what to do in your own code. **Copy for the provider** is built; this is the other half.

## Goals / non-goals

- **Goal:** one short sentence on each spec finding, under the heading **If you only call this API**.
- **Non-goal:** asking the user whether the API is theirs, or a switch between two views.

## Requirement review

- **Consistency:** using an API is half of both purposes. The owner's rule "do not make me think" favours one extra line over a mode.
- **Format:** no file changes. The JSON reports gain one field, if the sentence goes into reports.
- **Size:** small in code. The work is the wording: 10 spec checks and 22 Agent Readiness checks.
- **Smaller alternative:** the 10 spec checks only. Agent Readiness findings are mostly for the API's owner.

## Design

1. The sentence is written next to each rule's `why` and `fix` in `packages/core`, so the app and reports share it.
2. **How to fix** shows it after **How to fix it**. **Copy for the provider** leaves it out.
3. It says what to do in calling code, and claims no more than the finding shows. Two examples:
   - Success response without a schema: "Do not rely on fields you have not seen. Assert the ones you use in a scenario."
   - Two operations share an operation id: "Generated client code may keep only one of them. Check that both methods exist."

## Wording for review (phase 1)

| Check | Finding | If you only call this API |
|---|---|---|
| CS-SPEC-001 | Operation without an operationId | Generated client code names this method from the path, and the name may change if the provider adds an id. Keep calls to generated names in one place. |
| CS-SPEC-002 | Required property that is not declared | The spec does not say what this field holds. Look at a real response before you rely on it, and assert it in a scenario. |
| CS-SPEC-003 | Example or default that does not fit its schema | Do not copy this example into your code or test data. Follow the schema, and check against a real response. |
| CS-SPEC-005 | Paths that differ only in a parameter name | Generated client code may mix up the two paths. Check which address each generated method calls. |
| CS-SPEC-006 | Document that breaks the OpenAPI rules | Tools may refuse this spec, so you may not be able to generate code or check against it. Test what you use with scenarios; they need no spec. |
| CS-SPEC-007 | Component nothing refers to | No operation uses this. Do not build on it unless a real response shows it. |
| CS-SPEC-008 | Success response without a schema | The spec promises nothing about this body. Assert the fields you use in a scenario, so a change shows. |
| CS-SPEC-009 | Secured operation without a 401 or 403 | Still handle a refused or expired credential. The spec does not say what that answer looks like. |
| CS-SPEC-011 | Pattern that cannot be checked | Clear Signal does not compare values with this pattern. If your code depends on the format, check it yourself. |
| CS-SPEC-012 | Schema keyword that is not read | Do not rely on the rule this seems to state: nothing checks it. |

## Phasing and acceptance criteria

Phase 1: the 10 spec checks. Phase 2: Agent Readiness, if phase 1 reads well. Accepted when every rule in the phase has a sentence and a test fails for a rule without one.

## Testing

A Go test over the rule catalog; a panel test that the line shows and is not copied.

## Documentation impact

User guide, change log, engineering changelog.

## Risks

General advice can sound empty. A rule with nothing useful to say gets no line rather than a filler.

## Open decisions

1. The wording. **Recommendation:** I draft all 10, you review them in one list before any code.
2. In the HTML and Markdown reports too? **Recommendation: no** in phase 1.

## Decision log

- 2026-12-28: proposed for the next release (owner chose the item); design not yet agreed.
- 2026-12-28: agreed as recommended (owner).
