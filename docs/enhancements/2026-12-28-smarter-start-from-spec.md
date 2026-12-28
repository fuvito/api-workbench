# Smarter Start from a Spec

Status: **Phase 1 built** (2026-12-28); phases 2 and 3 not agreed

## Summary

[Start from a spec](2026-12-02-start-from-a-spec.md) makes one request per operation and read-only smoke scenarios. An operation that needs a value the spec does not give is left out, and a value taken from a spec example may not exist on the server. The idea: get more operations checked, **without ever making a working endpoint fail**.

The rule for every phase: assert only what the spec promises; when unsure, leave the operation out and say why. The tool does not know the business logic behind an API.

## Goals / non-goals

- **Goal:** more `GET` and `HEAD` operations get a smoke step that can pass on a correct server.
- **Goal:** the reader sees what was left out and why, and fills values where they are asked, not in file comments.
- **Non-goal:** generated steps that create, change or delete data.
- **Non-goal:** invented values (a random ID or UUID gives a false "not found").
- **Non-goal:** assertions on values seen in a response. They break when the data changes.
- **Non-goal:** AI-generated tests (out of scope in `CLAUDE.md`). Everything here is a fixed rule with the same output for the same input.
- **Non-goal:** presenting a spec as needed for Contract Validation. This is for people who have one.

## Requirement review

- **Architecture:** all rules live in `packages/core` (`startspec`, `openapi`, `scenario`); the app and `clrsig init` call it.
- **Security:** typed credentials are never written to a file. A secret stays an environment-variable reference.
- **File format:** phases 1 and 2 change none. Phase 3 needs one new key in a scenario file.
- **Consistency:** the earlier proposal excludes data passed between steps and says so in every smoke file. Phase 3 changes that, and the wording with it.
- **Size:** phase 1 small to medium, phase 2 medium, phase 3 medium to large.
- **Need:** not shown by use (there are no users yet). Phase 1 is worth doing on its own; decide on 2 and 3 after trying it on real specs.

## Design

### Today

A required value comes from the spec's example, default or first enum value, else it is `{{name}}` and must be in `environments/local.yaml`. An operation that cannot be sent is listed with the reason. A smoke step checks the declared status and the response against the spec.

In the scenario runner a `{{name}}` with no value **fails** the step ("not sent"), and so does an extraction that finds nothing.

### Phase 1: ask for the values

The dialog shows each missing value with a field and the operations that use it ("`orderId`, used by 3 operations"). After typing, **Preview** shows more operations with a step. Values that are not secret are written to `environments/local.yaml`. For a secret the dialog names the environment variable to set and writes the reference only. `clrsig init` takes the same values with `--var name=value`.

### Phase 2: try before keeping

A button, **Try these calls now**, names the server and sends only the `GET` and `HEAD` calls, once. Nothing is sent without it.

- Passed: kept.
- Did not pass: listed with what, why, where and how to fix, **not ticked**, with a box to include it. It may be a real fault, so it is never dropped silently.
- Could not be sent: left out with the reason, as today.

The summary says how many of each. Assertions stay those of the spec, never what the server answered.

### Phase 3: fill a detail call from a list

For `GET /orders` and `GET /orders/{orderId}`, the first step keeps an ID from the list and the second uses it.

A pair is linked only when all of this holds: the paths differ by one trailing parameter; the list's declared response is an array, or an object with exactly one array; its items have a property named as the parameter or `id`, of the same type. Anything less certain is not linked. A value typed by the reader wins over a link, and a link wins over a spec example, which may not exist on the server.

An **empty list must not fail** anything. That needs new behaviour: an extraction marked optional, and a later step that needs its value reported as skipped, with the reason ("the list at step 1 was empty"). Proposed key: `optional: true` on an extraction. A skipped step counts neither as passed nor as covered.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | Value fields in the dialog, `--var` on `init` | A spec with a required ID gets its step after the value is typed; no secret is in any file |
| 2 | Try before keeping | Against the Conformance Server, the broken operations are listed and unticked, the correct ones kept |
| 3 | List to detail | Filled list: the detail step passes. Empty list: the detail step is skipped, the run passes, and the report says so |

## Testing

Core tests with `httptest` servers: empty list, list without an ID, two arrays in one object, an ID of another type, a secret value, a server that does not answer. CLI tests for the same plan. Vitest and Playwright for the dialog.

## Documentation impact

User guide (Start from a spec), `format-spec.md` (phase 3), the CLI guide for `init`, the engineering changelog.

## Risks

- A linked ID may belong to something the signed-in user may not read. Phase 2 shows that before anything is kept.
- "Not ticked" could hide a real fault from someone who does not read the list: the summary states the count first.
- Releases up to the one that ships phase 3 do not know `optional` and would fail an empty list. To be checked: whether they refuse the file or ignore the key. The release note must say which.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Build phase 1 alone first? | Yes; judge 2 and 3 after trying it on real specs |
| 2 | In phase 2, is a failing call ticked by default? | No |
| 3 | May **Try these calls now** run against any server? | Yes, after naming it; ask again when the active environment is marked production |
| 4 | Accept a new scenario key for phase 3? | Yes: without it an empty list is a false failure |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-28 | Proposal written | Claude, asked by the owner |
| 2026-12-28 | Build phase 1 only | Owner |
