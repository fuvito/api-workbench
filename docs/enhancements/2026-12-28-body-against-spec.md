# See and check a request body against the spec

Status: **Built** (B-168, 2026-12-28)

## Summary

While writing a request body, the reader sees which fields the spec asks for, and whether what is written fits, before sending. It appears by itself on the **Body** tab when the workspace has a main spec with that operation. Nothing is sent, changed or blocked.

## Goals / non-goals

- **Goal:** know the required and optional fields without opening the spec.
- **Goal:** find a wrong type, a missing field or a misspelled name before sending.
- **Non-goal:** a form builder, or filling in or rewriting a body.
- **Non-goal:** blocking **Send**. Sending a wrong body on purpose is a normal test.
- **Non-goal:** warning when there is no spec. In Contract Validation a spec is not required.
- **Non-goal:** scenario steps, and parameters and headers. Later, if this proves useful.

## Requirement review

- **Architecture:** the field list and the check are in `packages/core/openapi`; the app only shows them. The check reuses `ValidateRequest`.
- **Format:** no change.
- **Security:** local only. Messages never repeat a credential or a value from the body.
- **Calm interface:** B-233 has redesigned the request bar; this adds nothing to it.
- **Size:** medium.
- **Need:** follows from B-047, where imported bodies now list fields the reader has to fill or delete. Not yet asked for by a user.

## Design

Under the body editor, for a JSON body:

```text
From the spec: POST /orders                              View in spec
  customerId  string   required      note      string
  quantity    integer  required      express   boolean

✕ quantity: must be a whole number
! nmae is not in the spec (it may be a spelling mistake)
A body that fits the spec can still be refused by the server.
```

- **Which spec:** the workspace's main spec. No new setting. Without one, or for a Swagger 2.0 file, the tab is as today.
- **Which operation:** method and path of the URL after variables. Not found: one quiet line, "This operation is not in the spec", never a pass.
- **When:** after the reader stops typing. Variables are filled in first; with a `{{name}}` that has no value, the line says "Not checked: no value for …".
- **Fields:** the top level only, with type and required. Nested objects show as `object`; **View in spec** shows the rest. Read-only fields are left out. For `oneOf` or `anyOf` the line says there are several shapes, and only the check is shown.
- **Unknown field:** a note, not an error, unless the schema forbids other fields.
- **Space:** the list scrolls on its own, so the editor keeps its height.

## Phasing and acceptance

One phase. Done when, for a request imported from a spec, the fields show; a wrong type and a missing required field are reported; a misspelled name is noted; no spec shows nothing; and **Send** behaves as before.

## Testing

Core tests for matching, field list, unknown fields, unfilled variables and no secret in a message. Vitest and Playwright (at 900 x 600) for the tab.

## Documentation impact

User guide (request editor), engineering changelog, release note.

## Risks

- A schema the library cannot judge gives a confusing message: the existing messages of `ValidateRequest` are reused, and known limits are already handled there.
- Large specs: the spec is read once and kept until the file changes. For a spec at an address, it is fetched once per workspace opening.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Show by itself, or behind a button? | By itself: nothing hidden |
| 2 | Fetch a main spec that is a web address? | Yes, as other pages that use the main spec do |
| 3 | A command-line counterpart now? | No: `clrsig conform` already reports request problems |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-28 | Proposal written | Claude, asked by the owner |
| 2026-12-28 | Accepted with the three recommendations, and built | Owner |
