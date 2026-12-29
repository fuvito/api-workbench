# Use the spec's example for a path parameter in Conformance

Status: **Built** (B-247, 2026-12-28)

## Summary

For `GET /pets/{id}` with `example: 7` in the spec, Conformance says "not sent: no value for {{id}}". It would send `/pets/7` instead, for GET and HEAD only. An example that does not exist on the server must not make a working endpoint fail.

## Goals / non-goals

- **Goal:** check more read operations without asking the user for values the spec already gives.
- **Goal:** a working endpoint never fails because of an example.
- **Non-goal:** POST, PUT, PATCH and DELETE. An example id could name a real record, so they keep asking for a value.
- **Non-goal:** inventing a value the spec does not give.

## Requirement review

- **Consistency:** required query, header and cookie values already come from the spec's example, default or first enum value, and smoke scenarios (`openapi/smoke.go`) already do this for paths. Only Conformance and request generation keep `{{id}}`. The guide describes that, so this is a change of documented behaviour.
- **Compatibility:** a run that was "not sent" can now pass, fail or stay unchecked, so CI results can change. It needs a line in the release note.
- **Format:** no change to any file. The JSON report gets one more reason for an operation that was not checked.
- **Size:** small to medium, in `packages/core/openapi` and `packages/core/conformance`.
- **Need:** found while making the README sample. Not asked for by a user.

## Design

1. The value for `{{id}}` is looked for in this order: `--var` or the page's overrides, the environment, then the spec's example, default or first enum value. The value is written in the parameter's style, with the code smoke scenarios use.
2. Only GET and HEAD use the spec's value. Other methods show "not sent: no value for {{id}}", as now.
3. When a request with a value from the spec gets **404 or 410**, the operation is **not checked**, not failed: "The spec's example id 7 was not found on this server. Give a real one as `id`." This holds also when the spec declares 404, because a declared 404 says nothing about the 200 response.
4. Any other answer is checked as usual. A 500, or a 200 that does not fit the spec, is a real finding.
5. `--list` shows where the value comes from: "id = 7 (from the spec)".
6. Import OpenAPI and `clrsig generate` keep `{{id}}`: a saved request is for the user to fill in.

As built: a value that does not fit its own schema, reads as a variable or cannot go into a path is not used. "Not checked" fails the run with exit 1, as "not sent" always has, so a run that failed for a missing id cannot turn green by itself, and one that passed cannot turn red. Negative probes do not use the spec's value.

## Security

GET and HEAD only, and no new address. The value is public text from the spec.

## Test plan

Core tests with a local server: an example that exists, 404, 410, a declared 404, 500, a wrong body; the environment wins over the example; DELETE is not sent; path styles. A CLI test for the exit code and `--list`. A browser test for the "not checked" reason.

## Documentation impact

User guide, the `conform` guide, `what-we-check.md` (a new ID), engineering changelog, release note.

## Risks

- A server that answers 404 for a route it does not have looks like a missing example. The message has to name both causes, and the operation is counted as not checked, never as passing.
- A run with only such operations checks nothing. It must say so and not pass, as today when nothing was sent.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Use the spec's value for GET and HEAD only? | Yes |
| 2 | 404 or 410 on such a value: not checked instead of failed? | Yes |
| 3 | On by default? | Yes: an option would hide it |
| 4 | Before or after 0.33.0? | After: it can change CI results, and 0.33.0 is ready |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-28 | Proposal written | Claude, asked by the owner |
| 2026-12-28 | Recommendations 1 to 3 accepted; to be built before 0.33.0, not after. Built | Owner |
