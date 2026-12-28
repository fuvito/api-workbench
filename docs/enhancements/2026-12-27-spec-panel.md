# Spec panel: show the part of the spec a message is about

**Status:** Accepted (2026-12-27). Phases 1 and 2 built 2026-12-27, not released.

## 1. Summary

The app names places in a spec (an operation, a field, a schema, a line) in results, warnings and errors, but never shows the spec. The user has to open the file elsewhere and find the place.

Add a **Spec panel**: a read-only view on the right, opened by a **View in spec** link next to such a message, showing only the part concerned with the place highlighted. A **View spec** button where a spec is chosen opens the whole file in the same panel.

## 2. Goals and non-goals

**Goals**

- From a message to the place in the spec in one click, with the message still on screen.
- The same link and the same panel everywhere.
- Look at a whole spec before using it, to confirm it is the right one.
- Show the spec that was actually checked.

**Non-goals**

- Editing the spec.
- A documentation browser like Swagger UI, or "try it" from the panel.
- Specs split across files (backlog B-170).
- Making a spec required anywhere. Without a spec there is no link and no warning.

## 3. Requirement review

- **Architecture:** the Go core finds the place and resolves references; the page only renders what it is given. No parsing of specs in the frontend.
- **Stack:** no new dependency. Source is monospace text with line numbers, without syntax colouring.
- **Two purposes:** the panel serves Spec Conformance most. It must add nothing to a Contract Validation run that has no spec.
- **Format:** no serialized format changes.
- **Size:** a new UI area across `packages/core/openapi`, the Wails services and several pages. Larger than it looks in one place: field-level location (see 4.4).
- **Smaller alternative:** a link that opens the file in the user's editor at a line. It is much less work, but does not work for a spec read from an address, shows raw text only, and depends on the editor. Not recommended.

## 4. Design

### 4.1 User experience

```
 Conformance failures              │ Spec: petstore.yaml          ✕
                                   │ [Structured]  Source
 ✗ GET /pets/{id} · 200            │ GET /pets/{id} → 200
   age: must be integer            │   id     integer  required
   View in spec ▸                  │   name   string   required
                                   │ ▌ age    integer  ← got "nope"
                                   │   tag    string
```

- **Link:** "View in spec", only when the message has a spec and a place in it.
- **Header:** spec name, operation or component, line, close button. Esc closes.
- **Source view:** the lines of the operation or component, numbered, the place highlighted. A `$ref` can be followed, with a way back.
- **Structured view:** parameters, request body and responses as a field tree with type and required. References are expanded on demand, so recursive schemas stay finite.
- A click on another "View in spec" link replaces the content; panels never stack.
- **Whole spec:** a **View spec** button beside a spec dropdown or field. It opens the whole file in the Source view, with a searchable list of operations to jump to one. There is no Structured view of a whole spec.

### 4.2 Space

The window is at least 900 px wide and starts at 1280 px. The panel does not fit beside everything at every size, so room is made by rule:

- Default width 440 px, draggable from 320 to 720 px, remembered.
- **Beside the page** when the page keeps at least 560 px. Otherwise **over the page**, from the right, closed with ✕ or Esc. The rule uses the real width, so an expanded rail or a wide side panel is counted.
- **Request page:** the response, where the message is, is on the right. The panel therefore takes the **request editor's half**, not the response's, and gives it back on close.

| Page | At 1280 px (rail collapsed, default widths) | At 900 px |
|---|---|---|
| Conformance, Spec Report, Agent Readiness (no side panel) | beside, page keeps about 795 px | over the page |
| Coverage, Scenarios (side panel 224 px) | beside, page keeps about 570 px | over the page |
| Request | in place of the request editor | in place of the request editor |

When phase 2 was built, the Request page turned out to do no spec check: it has no link, so its row above was not built.

The side panel is never closed or resized by the app to make room.

These figures are worked out from the layout code, not tried in the running app. The first step of phase 1 is to try them at 900 and 1280 px.

### 4.3 Where the link appears

| Place | Opens at | Phase |
|---|---|---|
| Conformance failures | operation and response or parameter; field in phase 2 | 1 |
| Spec Report findings | the line already known (operation or component) | 1 |
| Failed response checks (requests, scenarios, Run All) | operation and response | 2 |
| Coverage rows | operation | 2 |
| Agent Readiness findings | operation | 2 |
| Spec that cannot be read | the line in the parser's message, Source only | 2 |
| Where a spec is chosen (Conformance, Spec Report, Agent Readiness, Start from a spec, and any other) | **View spec**: the whole file, from the top | 1 |

### 4.4 Finding the place

What exists: `openapi.OperationLines` gives the line of each operation, and `Inspect` gives Spec Report findings the line of an operation, path or component.

What is missing: a failed check carries the field only inside its message text. `openapi.ValidationError` has no structured pointer. Phase 2 adds one, taken from the validator's schema error rather than read out of the text, and walks the spec along it.

With `oneOf`, `anyOf` or a combined `allOf`, the declaring field is not always certain. The panel then highlights the nearest certain parent and says so. It never guesses.

A new core function takes the spec bytes and a location (operation, status or parameter, pointer) and returns the source excerpt, its first line, the highlighted line and, in phase 2, the field tree.

### 4.5 Which text is shown

The bytes the check used. The service keeps them in memory for the latest result of each page. For an older result, or after a restart, the file is read again and the panel says "The spec may have changed since this run." A **View in spec** link on a result never fetches an address again just to show it. Coverage keeps no copy, so there the link reads the address when pressed and the panel says so.

**View spec** reads what is in the field when it is clicked: the file as it is now, or the address, fetched then and only then. It is off while the field is empty.

### 4.6 Security

- Only files the check could already read (inside the workspace, or chosen by the user). The page passes a result and a location, not a path.
- Spec text is rendered as text, never as HTML or Markdown.
- A spec can hold example credentials. The panel shows the user's own file and stores and reports nothing from it.
- Very large excerpts are cut off with a note. The whole-spec view is not cut off: specs run to tens of thousands of lines, so only the lines on screen are drawn. This is written by hand, without a new dependency.

## 5. Phasing and acceptance criteria

1. **Panel and Source view:** findings on Conformance and Spec Report, and **View spec** wherever a spec is chosen. Done when a finding opens the right lines, highlighted; a whole spec of 50,000 lines opens and scrolls without stalling and the operation list jumps to the right line; the space rules hold at 900 and 1280 px; and the panel is usable with the keyboard in both themes.
2. **Structured view, field highlight, and the other places** in 4.3. Done when a wrong field in a response highlights that field, and an uncertain one says it is uncertain.
3. **Search in the text** (built 2026-12-27): Ctrl+F, or the magnifier, with a match count, all matches marked, Enter and Shift+Enter (F3) to move, and match case, words and regex (Alt+C, Alt+W, Alt+X). It searches what the Source view holds: the whole spec after **View spec**, the lines shown otherwise.

Each phase is useful and releasable by itself.

## 6. Testing

- Go: locations for YAML and JSON specs, OpenAPI 3.0 and 3.1, `$ref`, recursive schemas, `oneOf`, a missing field, a location that does not exist, the list of operations of a whole spec.
- Vitest: panel states, the space rule, the changed-spec note.
- Playwright: from a Conformance failure to the highlighted line, and from **View spec** to an operation in a large spec, at 900 and 1280 px, both themes.

## 7. Documentation impact

User guide and engineering changelog. Screenshots at release. `format-spec.md` is not affected.

## 8. Risks

- **A wrong highlight is worse than none.** Hence the parent rule in 4.4 and no guessing.
- **Narrow windows:** over the page, the message is partly hidden. The header repeats it in one line.
- **Large specs** can stall the page. Hence drawing only the visible lines, and a test with a large file.
- **Scope drift** toward a spec editor or documentation browser. Both are non-goals.

## 9. Open decisions

| # | Question | Recommendation |
|---|---|---|
| D1 | Panel or dialog? | Panel: the message stays visible. |
| D2 | On a narrow window, over the page, or widen the window? | Over the page. The app should not move the user's window. |
| D3 | Release phase 1 alone? | Yes. |
| D4 | Build before or after releasing the waiting UI changes? | After. |

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-27 | Proposal requested | Owner |
| 2026-12-27 | Accepted, with D1 to D4 as recommended: a side panel; over the page on narrow windows; phase 1 can be released alone; built after the waiting UI changes are released | Owner |
| 2026-12-27 | **View spec** for a whole spec (Source view and operation list) added to phase 1 | Owner |
| 2026-12-27 | Search like IntelliJ's before the release; a View in spec link on Coverage for specs at an address too | Owner |
