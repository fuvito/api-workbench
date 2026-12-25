# A calmer interface: one thing in focus, details one step away

**Status:** Direction accepted by the owner on 2026-12-25 after seeing the mock-up ("better"); phases 1a onward still need their own go-ahead. Decisions in section 10. Nothing built; no app code changed. Work is on branch `calm-ui-proposal`.
**Date:** 2026-12-25
**Author:** Claude Code, written from a UX point of view for the project owner; reviewed by Devin (comments marked **Devin:**)
**Backlog:** overlaps B-199 (one header pattern, one accent) and B-200 (the Workspace page says things once); both said "after the new-user test", see decision 9

## 1. Summary

The owner finds the interface crowded and cannot say exactly why. Their reference points are Apple's and Google's pages: wide, quiet, and every screen has one clear thing to look at. They want to keep the structure (**rail, side panel, content**) but remove the feeling of complexity, perhaps by moving details to another screen.

My reading, after going through the committed screenshots (`docs/images/01, 04, 07, 15, 17`) and the layout components: **the app is not crowded because it has too many features. It is crowded because everything on screen speaks at the same volume.** There is no focal point, so the eye has to read everything to find out what matters. Apple's pages are not emptier because they do less; they decide for you what the one important thing is, make it large, and push the rest out of sight until you ask.

The idea, in one sentence: **every screen gets one headline and one main action; everything else is quieter, smaller, or one click away in a detail panel.** We keep the rail and the side panel. We change how loud each layer is, and we add one consistent place where details live.

**Devin:** Agree with the diagnosis (hierarchy, not feature count) and with the one-sentence idea. Two additions:

- **The screenshots named here are the dark set, but the app starts in light** (`DefaultSettings()` in `packages/core/domain/settings.go`: theme `light`, font 13 px). Light already has a pale stage and visible cards, so part of the "everything is near-black" impression does not apply to what a new user sees. Which theme does the owner use when it feels crowded? That should be the first question, because it changes the priorities.
- "One main action" needs a rule for choosing it: **the most likely safe next step**, which changes with the page's state (before a run, after a pass, after a failure). See my note in 5.4.

## 2. What makes it feel crowded (diagnosis)

This is the part I would argue with, so it is concrete.

**2.1 Too many horizontal bands before the content starts.** On the Requests screen, from the top of the window down to the first thing the user types, there are: menu bar, tab strip, a title row with five icon buttons (open, save, new, copy, code), the method/URL/Send row, a second row with timeout and "No redirects", and then the Query Params / Headers / Body / Auth tabs. On the left, the side panel has its own tab strip (Requests | History) and its own row of icons (new folder, import, refresh, open) before the first file. That is eight or nine layers, each with its own border or background, each trying to be useful.

**2.2 Nothing recedes.** The rail, the side panel, the tab strip and the editor are all near-black with thin borders. The structure is drawn with **lines** rather than with **depth**, so the chrome (navigation) and the content (your work) have the same visual weight. Apple's pages separate things with space and a change of surface, almost never with a rule.

**2.3 One type size, one weight.** Most text is 11-12 px with the same muted grey. A verdict like "6 of 10 operations break the spec" is only a little bigger than a header name in a table. The tiny letter-spaced capitals (`NEEDS ATTENTION 2`, `ENVIRONMENT`, `CONTENTS`, `LAST RESULT`, `STEPS`) appear on almost every panel; each one is small, together they are noise.

**2.4 Detail is shown first, summary second.** The Conformance page shows, for every failure, seven rows at once (Expected, Got, Where, In the spec, Check, Why, Fix) inside a red-tinted card. For ten failures that is seventy rows. The honest-failure-report rule (what, why, where, how to fix) is right and stays; the problem is that it is all expanded, all the time. A reader wants "which ones, how bad", then opens one.

**2.5 The same fact in three places.** On the Workspace screen the environment appears in the side panel, in a banner, in a card on the page, and in the status bar. "Needs attention" appears in the side panel, the banner ("2 things need attention") and the page. Repetition reads as more content than there is.

**2.6 Controls that are rarely used are always visible.** Timeout and "No redirects" sit next to Send on every request. Response header icons (search, format, copy, open, collapse, clear) and the timing bar are always on. Most requests touch none of them.

**2.7 Nine rail entries of equal rank.** Workspace, Requests, Scenarios, Check Conformance, Contracts, Spec Report, Agent Readiness, CLI Command Builder, plus Settings and Help. The product's two equal purposes (Contract Validation, Spec Conformance) are not visibly more important than a utility. The user has to read the whole list to learn what the product is.

**2.8 Colour does too many jobs.** Each rail icon has its own accent (sky, violet, orange, emerald, amber), plus blue for actions, plus green/red/amber for status, plus violet for steps. Colour should mean *status* or *the one action*; here it also means *place*.

**Devin:** I checked this against the code and the screenshots. 2.1, 2.4, 2.5 and 2.6 hold. Corrections to the rest:

- **2.2 is partly out of date.** Separate surfaces already exist (`--color-rail`, `--color-chrome`, `--color-section` in `index.css`, commented "so no line is needed"). The real problem is their *order*: in dark, the stage is the darkest surface (lightness 0.098) and the side panel is lighter (0.19), so the navigation is lifted and the work sinks.
- **2.3:** the main text is 13 px, not 11-12, but the small text is worse than described: 283 fixed sizes of 9, 10 or 11 px across 57 component files, plus 75 uses of `uppercase`. The fixed sizes also ignore the user's font-size setting.
- **2.7:** the list has ten entries, not nine (eight destinations plus Settings and Help).
- **2.8 is overstated for the rail.** Only the active item is coloured; the others are grey. One accent is still better, but I would not expect that change to calm much.
- **Missing cause: explanatory text.** Check Conformance has a permanent help sentence under most fields, and the Workspace page explains `clrsig.yaml` in full. Good text, but always on. It could be shown on focus, behind an info button, or only while a field is empty or wrong.
- **Missing evidence:** this is one owner's impression plus one reading of screenshots. The new-user test (B-190 phase 3) is still open and would show whether people are overwhelmed, or just do not know where to start.

## 3. Goals / non-goals

**Goals**
- One focal point per screen: a headline (what is the state?) and one primary action.
- Details never disappear, but they are **one step away** and always in the same kind of place.
- Keep the rail + side panel + content structure the owner likes.
- Fewer layers and fewer lines; depth and space instead.
- Wider breathing room: the "Apple" feel without losing a working tool's density where it earns it (the request and step editors).

**Non-goals**
- No feature is removed. Every control that exists today is still reachable.
- No change to what the core executes or checks, to file formats, CLI or MCP. (Two defaults live in `packages/core/domain/settings.go`: the rail default and the base text size. Those may change.)
- No rename of pages, commands, buttons (CLAUDE.md: names stay until the owner decides). **"Workspace" stays "Workspace"** (decision 8); wherever this document says "Home" below it means the Workspace page. Wording changes are limited to making a headline a sentence.
- No new dependency (Tailwind tokens and existing components only).
- Not a dark-to-light rewrite; light is reviewed first and is already the default (decision 5).
- Frequent controls do not get slower, and anything that affects safety or the meaning of a result stays visible: active environment, writes enabled, non-default timeout or redirects, warnings, unresolved variables, "nothing was checked".

**Devin:** Good goals. Three non-goals need another look:

- **"No rename of pages"** conflicts with 5.2 and 5.4, which rename Workspace to **Home**. Keep "Workspace", or make the rename an explicit owner decision (I added it to section 10).
- **"No change to the Go core"** conflicts with the rail default (5.2) and the 14 px default, which live in `packages/core/domain/settings.go`. Small changes, but the non-goal should say "no change to what the core executes or checks".
- **"Every control is still reachable"** is too weak. Add: *frequent controls do not get slower, and anything that affects safety or the meaning of a result stays visible* (active environment, write requests on, non-default timeout or redirects, warnings, "nothing was checked").

## 4. Requirement review

- **Architecture / stack / out-of-scope:** consistent. Frontend presentation only (rule 1 untouched). No new library. Nothing on the out-of-scope list.
- **File format contract:** untouched, so `format-spec.md` does not change.
- **Reverses an earlier decision, in part:** `2026-11-21-rail-sidebars-and-last-tab.md` decided that *every* rail icon has a sidebar. Section 5.4 proposes that the Workspace front page may be the exception (it is the "front page" and a list beside it adds repetition). This is decision 4 below; if the owner wants the rule kept, the rest of the proposal still works.
- **Larger than it looks:** the code change is mostly class names and a few layout components, but it touches almost every screen, so (a) the picture set in `docs/images/` and the user guide pictures (`2026-12-12-pictures-in-the-user-guide.md`) must be regenerated, (b) tests that find elements by text or role need a pass where a row becomes collapsed by default, and (c) the Learn video scripts that show the UI date again (videos are postponed already, so no new cost today).
- **Necessary?** Yes for the owner's stated goal; no smaller change gives the Apple/Google feel, because the cause is hierarchy, not a single crowded screen. **But there is a smaller first step** (phase 1 below) that costs little and shows within a day whether the direction is right. **Recommendation: proceed with a mock-up first, then phase 1 on a branch, and decide with real screens in front of us.**

**Devin:** I would proceed, but this review misses four things:

- **The backlog already has some of this work.** B-199 (one header pattern, one selected accent) and B-200 (the Workspace page says things once) overlap phases 1 and 2, so "Backlog: none yet" is not right. Both say **after the new-user test**. Going earlier is the owner's call, but it should be recorded as a changed decision.
- **It also reverses a second part of the 2026-11-21 decision:** a sidebar's open/closed state is purely the user's choice. The auto-fold in 5.4 breaks that.
- **"Mostly class names" understates it.** Phase 1 is close to that. The detail panel, the split of Check Conformance and the new Requests bar change state, focus and keyboard behaviour.
- **There is a smaller alternative to the detail panel:** collapse each failure to one row that expands in place. It needs no new layout, focus rules or side-panel folding, and it does not need extra width in a 900 px window. It deserves a place in the mock-up next to the panel.

## 5. Design

### 5.1 Three layers, three volumes

Keep the structure, give each layer a clear role and a different volume:

| Layer | Job | Volume |
|---|---|---|
| **Rail** | Where am I in the product? | Quietest. Icon + label, one lit item, no colour per item. |
| **Side panel** | What can I pick? | Quiet. A title and a list. Nothing else by default. |
| **Stage** (content) | What am I doing right now? | Loud. This is the only layer allowed large type and colour. |

Depth does the separating, not borders: the rail is the darkest surface, the side panel one step lighter, the stage lightest and slightly inset (a soft radius on its top-left corner is enough). Today's thin dividers between all three go away. In the light theme this is the "shine" the owner describes: a pale, almost white stage with grey-blue chrome around it.

**Devin:** Agree with the three roles. This **reverses today's surface order in both themes** (dark: stage darkest; light: side panel pure white, stage grey), so cards, inputs, hover and selected rows must all be re-tuned, not just three values. In light, a near-white stage also removes the contrast that white cards rely on now, so cards there need a faint tint or a hairline.

"The only layer allowed colour" is too strict: a failed scenario or an unsaved file in the side panel needs its status mark. I suggest "no *decorative* colour outside the stage". I would also keep a very faint line between layers, for monitors on which a small shade difference disappears.

### 5.2 The rail: say what the product is

Group by meaning, not by history. Names unchanged; only order and grouping:

```
  Workspace
  ──────────
  Requests
  Scenarios            Contract Validation: Scenarios, with Contracts
  Contracts            showing what the runs covered
  Check Conformance    Spec Conformance
  ──────────
  [bottom]  Tools ▾   (Spec Report, Agent Readiness, CLI Command Builder)
            Settings · Help · collapse
```
(Owner decision 2026-12-25: the Tools entry is wanted. Five working destinations stay visible; the rail must not suggest that Spec Conformance is secondary. The existing "show in the left bar" setting stores *hidden* sections, so it needs new semantics: a pinned-out list, and a rule for settings files that already exist. Tools lights up and shows the current page's name when one of its pages is open, and works by keyboard.)

- The six working destinations stay visible. The three tools move under one **Tools** entry (a small flyout), because they are things you use for a purpose, not places you live. The existing "show in the left bar" setting (`2026-12-02-show-in-the-left-bar.md`) already lets users pin them back; this only changes the default.
- Active item: foreground colour plus a soft filled pill, **one accent for all** (the product blue). The five per-icon colours go; colour stays available for status.
- The rail is icons-only by default with labels on hover? **No.** Labels stay (decision 6): a developer tool is read, and icon-only rails are harder to learn. The rail just gets calmer, not smaller.

**Devin:** Agree with one accent and with keeping labels. Objections:

- **The bracket in the diagram is wrong.** It marks Requests and Scenarios as "the two purposes" and leaves Check Conformance outside. By CLAUDE.md, Contract Validation is mainly Scenarios (with Contracts showing what the runs covered), Spec Conformance is Check Conformance, and Requests supports both. The rail must not suggest that Spec Conformance is secondary.
- There are five working destinations in the diagram, not six.
- **"This only changes the default" is not true of the existing setting.** It stores a list of *hidden* sections, and empty means "show everything". It cannot tell "never chose" from "chose to show all", and it has no idea of "pinned out of Tools". This needs new semantics and a rule for existing settings files.
- **Tools is a mixed drawer.** Spec Report and Agent Readiness assess an API; CLI Command Builder makes a command. Hiding them also makes them harder to discover. The gain is two rail rows, so I would do the visual calming first and move entries only if the rail still feels long.
- If Tools is built: the entry must light up and show the current page's name when one of its pages is active, and must work by keyboard.

### 5.3 The side panel: a list, nothing else

- One header line: the panel's title and, at the right, one primary `+` and a `…` menu. Import, refresh, open-folder, new-folder move into the `…` menu.
- The sub-tab strip (Requests | History, Scenarios | Run log) becomes a quiet segmented switch **inside the header line**, not a second band.
- The filter box appears only when the list is long (more than about 12 items) or when the user presses the search shortcut.
- Empty states stay as they are (they are good); they just lose their box borders.

**Devin:** Agree with one header line, but "a list, nothing else" goes too far for some panels:

- **Run all scenarios is a main action**, not housekeeping. Keep it visible next to `+`. Refresh, new folder, import and switch folder can go in the `…` menu.
- `+` is ambiguous where there is more than one thing to create (scenario, from template, folder). Make it a small menu there, or have it do the most common one and say so in its label.
- **A filter that appears at 12 items makes the layout jump** and teaches nobody that it exists. Better: a search icon that is always in the header and opens the field.
- At the minimum side panel width (160 px), title + switch + `+` + `…` is unlikely to fit on one line, especially at a large font size. Define what gives way first (I would let the switch replace the title).
- The Check Conformance side panel is an *input picker* (spec, environment), not a list to browse. It needs its own short design.

### 5.4 The stage: headline, then detail

Every page follows the same shape:

```
  Headline  (one sentence, large, states the verdict or the purpose)
  One line of context  (muted)                          [ Primary action ]

  Summary (the list, the chart, the three most important numbers)

  ─ details live in a panel that opens on the right, not on this page ─
```

**The detail panel (the answer to "hide details on another screen").** One component, used everywhere:

- Click a row, and a panel slides in from the right with everything about it. Esc or the close button returns. It does not navigate away, so the user keeps their place in the list.
- **Non-modal, and the side panel does not move.** Where there is room (about 1280 px and up) the panel sits beside the list; where there is not (the 900 x 600 minimum) it overlays the stage and Esc returns. Focus is not trapped; arrow keys keep moving between rows while it is open. Whether the panel or expand-in-place is better is settled in the mock-up (decision 2).
- For heavy content (the full spec report, the raw response, a long diff) the panel has an "Open full screen" link that opens it as a normal tab.

Applied to the screens that feel most crowded:

**Check Conformance.** Today: a summary strip, tiles, a baseline box, then every failure expanded.
```
  6 of 10 operations break the spec                              [ Run again ]
  specs/conformance-openapi.yaml · Local · reads only        Edit · Record as baseline ▾

  ▓▓▓▓░░░░░░░░░░░░░░░░  4 passing   6 failing    ← one bar replaces four tiles

  ✕  GET /categories    The field "name" is missing from the response      CS-RESP-005
  ✕  GET /inventory     The header X-Total-Count was not sent               CS-RESP-003
  ✕  ...
  ✓  4 passing  ›                                    (collapsed)
```
A row is one sentence. Clicking it opens the detail panel with Expected / Got / Where / In the spec / Check / Why / **Fix** (Fix first and highlighted: it is what the user wants), plus "Copy as issue" and technical detail. The failure-reporting rule (what, why, where, how to fix) is kept in full; it moves, it is not shortened. The baseline comparison (new / fixed / known) becomes a filter chip above the list rather than a box.

**Home (today: Workspace page).**
```
  shop-api                                         Staging ▾
  What do you want to do?

  ┌ Contract Validation ─────────┐   ┌ Spec Conformance ────────────┐
  │ Check that what worked still │   │ Check that an API behaves as │
  │ works. No spec needed.       │   │ its OpenAPI spec says.       │
  │ 8 scenarios   [Open scenarios]│   │ 2 specs   [Check conformance]│
  └──────────────────────────────┘   └──────────────────────────────┘

  ⚠ SHOP_API_KEY is not set, +1 more  ›     Last run: Scenarios passed · 2 min ago
```
The two purposes are the front page, which is what the product is. **The Workspace page has no side panel** (owner decision 2026-12-25, a conscious reversal of the 2026-11-21 rule that every icon has one): its list would only repeat the page. "Needs attention" shows the text of the most serious item and opens the full cards; "last run" keeps the answer to "did it pass?". The environment shows once on this page (the selector at the top right) and stays visible on every page that sends requests; the banner, the repeated card and the side-panel copy go. The page is centred with a reading width of about 960 px, so on a wide window it breathes instead of stretching.

**Requests.** The request bar is the hero: method, URL, Send on one row, large. Timeout and No redirects move into an **Options** popover next to Send (a dot shows when one is non-default). The row of five title icons (open, save, new, copy, code) collapses to **Save** and `…` (Save keeps its shortcut). The response header shows status, time and size as plain text; the timing breakdown shows as a thin bar that expands on click, and the response tool icons group in one toolbar that appears on hover/focus of the response.

**Scenario.** Already improved on 2026-11-18 (Setup row, Definition | Result). Next step in the same spirit: each step editor section (Headers, Query params, Auth, Assertions, Extractions) shows its title and a count, and is expanded only if it has content or the user opened it; the empty "Add header", "Add param" prompts become part of the section header rather than three more lines.

**Contracts, Spec Report, Agent Readiness, CLI Builder.** Same shape: headline sentence, summary, detail panel. Done last, after the pattern has proved itself on three screens.

**Devin:** This is the heart of the proposal and the direction is right. It also has the most problems to solve before building.

**Strong objection: "Record as baseline" must not be the primary action after a failed check.** It accepts the current violations as known, so later runs that use the baseline no longer fail on them. Making it the one highlighted button beside "6 of 10 operations break the spec" invites people to silence the result. Primary should be **Run again**; Record as baseline stays a secondary action.

**Check Conformance**
- **The mock-up omits the run form.** Spec, environment, base URL, write requests, options and Run sit above the results on today's page and are a large part of its crowding. Suggestion: before a run, show the form; after it, collapse the form to one line (`spec · environment · base URL · reads only`) with **Edit** and **Run again**.
- **A passing/failing bar is not enough.** It must also show blocked, no answer, skipped and not covered. "4 passing, 6 failing" can look complete when operations were never reached. Keep the "Nothing was checked, so this run proves nothing" state as prominent as the other verdicts.
- **Passing operations can carry warnings.** Collapsing "4 passing" would hide them, against 5.6. List those rows separately, above the collapsed group.
- One operation can have several findings, so a row needs "+2 more", and the panel must list them all.
- Negative probes, missing values (with their fix button), the coverage note and Export have no place in the sketch.
- **New / known / fixed as filter chips:** fine, but list *new* first and never filter out new failures silently.
- **Fix first:** I would keep one line of evidence above it (expected → got). The fix is often "change the server *or* the spec", and nobody can choose without seeing the difference.

**Detail panel**
- **Do not auto-fold the side panel.** Things moving on both sides at once is not calm, and it overrides the user's choice. Let the panel overlay the stage when there is no room, and sit beside the list when there is.
- The minimum window is **900 x 600**; with rail and side panel open, a page gets about 30rem. A side-by-side panel cannot work there.
- Define what happens to the open panel on a tab switch, a new run, or when its row disappears.
- Use it for *inspecting* only. Editing in a panel that Esc closes risks lost work.

**Home**
- The sketch drops **Send a request**, the specs list, **last results**, the environment's variables and the project file. "Did my last run pass?" is one of the best reasons to open this page; I would keep one line for it.
- Attention items should not all shrink to a count. Show the text of the most serious one ("SHOP_API_KEY is not set, +1 more"); a bare count hides what will make the next run fail.
- Show the environment once per page, but it must be visible on **every** page that sends requests, not only on Home. It is a safety fact.

**Requests**
- Agree with the Options popover, but a dot is too cryptic for a changed setting. Show the value itself: `Timeout 5 s`, `No redirects`.
- **Objection: no toolbar that appears only on hover.** It is hard to discover, awkward by touch, and makes the screen flicker. Keep Search and Copy visible, and put the rest in `…`.
- Keep the unresolved-variable warning under the URL. It is easy to lose in a redesign, and it prevents failed requests.

**Scenario:** mostly built already. Headers, Query Params, Auth and Extractions are collapsible, show a count, start open only when they have content, and (except Auth) have "Add" in the header. Only Assertions is always open, and I would leave it so: it is what makes the scenario a check. What remains here is type and spacing.

### 5.5 Type, space, colour (the tokens)

All in the existing Tailwind theme variables, so it is one file for the foundation:

- **Type scale** with real steps: base 14 px (from 12), headline 24-28 px, section title 15 px semibold, caption 12 px. Line height 1.5 for prose, 1.3 for tables. The user's font-size setting keeps scaling everything.
- **Spacing** on an 8 px grid; 24-32 px between sections on pages, 12-16 px inside cards. Editors (request, step) keep tighter spacing: they are tools.
- **Uppercase micro-labels** stop being the default section label. Use them only for a true category (e.g. step list "STEPS"); otherwise a normal-case 13 px semibold title.
- **Colour:** one accent for the primary action and the active state; red/amber/green only for status; failed cards lose their full red fill and get a neutral card with a small red marker (the red tint repeated ten times is louder than the one failure that matters).
- **Surfaces:** three elevation steps for rail / panel / stage; borders only where two surfaces of the same step meet (for example between table rows, at 5% opacity).
- **Motion:** 150 ms ease for the detail panel and expand/collapse; none if the OS asks for reduced motion.

**Devin:** Good list, but **"it is one file for the foundation" is not true for type.** The colours are tokens; most small sizes are not. The 283 fixed 9-11 px sizes are written in 57 component files and need a sweep to a few named sizes (caption, body, section, headline). Do that sweep first, changing the look as little as possible, so that later tuning really is one file.

- **Base size: the step is 13 → 14, not 12 → 14.** Smaller than it sounds. Removing 9 and 10 px text will probably do more for calm than raising the base.
- All sizes should derive from the user's setting (10-20 px). Check 20 px at 900 x 600; a fixed 28 px headline or a fixed 14 px base would break the setting.
- A changed default does not reach people whose settings file already stores 13. Decide whether that is acceptable (I think it is).
- **24-28 px headlines suit Home and results, not the editors.** On Requests, the URL is the headline. Long verdicts ("3 of 10 operations break the spec, 2 got no answer, 1 could not be checked") must wrap well at that size.
- **5% opacity borders will be invisible** on many screens. Start near 10-12% and check on a cheap monitor.
- Neutral failure cards with a red marker: agree. Always pair the colour with an icon or a word.
- Reduced motion: the frontend's own code has no `prefers-reduced-motion` handling yet, so this is new work and should also cover the existing pulse and slide animations.

### 5.5a Every kind of element has its own look

Owner feedback (2026-12-25, after seeing the mock-up): in the dark theme it is sometimes hard to tell panels, buttons and editable text apart, and these were *examples*: the problem is general. Calming the app must not make it worse, so it is a requirement, not a polish item. The rule: **one look per kind of element, and a look is never shared between two kinds**, so a person can tell what a thing is, and whether they can use it, without reading it.

The mock-up's "Look key" screen is the full vocabulary (14 kinds): panel/card, button, text action, field, dropdown, checkbox/switch, tab, filter chip, status badge, fact tag, link, selected row, disabled, heading/label. The first draft of that screen failed its own rule in dark: the fact tag ("Timeout 5 s"), the filter chip, the dropdown and the flat card all looked like rounded outlined boxes. The fix is to separate them by *shape and edge*, not only colour: a fact tag is tinted with no edge and a small radius, a chip is the only round outlined thing, a field is the only inset thing, a card has no edge. When a new kind of element is added later, it must get a look no other kind uses.

The three the owner named, in detail:

- **Surface (panel, card):** flat, a step lighter or darker than its neighbour. No edge of its own, no shadow, never looks clickable.
- **Button:** raised. A filled background and a visible edge. The main action is the only strongly coloured one; the secondary is a neutral fill; a text action has a hover fill and always a verb or an arrow, so it is never mistaken for a label.
- **Field (anything you type into):** inset. Darker than what surrounds it in dark (lighter in light), an edge with at least 3:1 contrast against the surface (WCAG 1.4.11 non-text contrast), a faint inner shadow, a text cursor, and a visible focus ring.
- **Rows, tabs and list items** are none of these: no fill and no edge until hovered or selected.

In the mock-up this is the "Controls key" screen and the token set `--field-*` and `--btn-*`. It is checked in phase 1a by extending `light-contrast.spec.ts` to measure the field edge and the button edge against their surface in both themes. Open question for the owner: is the inset look (dark fields) the right way to mark "you can type here", or do you prefer an outlined field with the same surface colour?

### 5.6 What I would not do

- **No "simple mode / advanced mode" switch.** Two modes mean two products to test and explain. The detail panel gives the same relief with one product.
- **No icon-only rail.** See 5.2.
- **No hiding of failures.** Passing items collapse; failing and warning items never do.
- **Do not copy Apple's emptiness literally.** Apple's pages show one idea per screen of scroll. A request editor must show URL, headers and body at once. The rule is *hierarchy*, not *emptiness*: tools stay dense where the work happens and go quiet around it.

**Devin:** Agree with all four; "hierarchy, not emptiness" is the best line in this document. I would add:

- **No hover-only controls** (see 5.4).
- **No status by colour alone.**
- **No hiding of uncertainty.** Skipped, blocked, not covered and "nothing was checked" get the same protection as failures. A calm screen that overstates what was proven is worse than a crowded one.
- **No icon without a name** for anything moved into `…` or Options: menu items always carry text.

## 6. Phasing and acceptance criteria

The owner asked to try first and decide after. So the plan starts with something that costs almost nothing, and each phase can be the last one.

| Phase | Delivers | We know it works when |
|---|---|---|
| **0. Mock-up** | A static page (or screenshots) of three screens in the new look: Home, Check Conformance results, a request. No app code touched. | The owner looks at it and says "yes, that feeling" or "no, because...". Stop here if no. |
| **1a. Foundation** | First a no-change sweep of the 283 fixed 9-11 px sizes (57 files) to named sizes; then base 13 to 14 px, spacing, surface order (rail, side panel, stage), one accent, uppercase labels reduced. | Every screen still correct, tests pass, `light-contrast.spec.ts` extended and green, 20 px font at 900 x 600 still works. The owner runs it for a day. This phase alone may be enough. |
| **1b. Rail and side panel** | Rail grouping and the Tools flyout; side panel header (title or switch, Run all, `+`, `…`); the Workspace page loses its side panel. | Settings migration for existing files proven by a test; Tools lights up for its pages; keyboard works. |
| **2. Detail panel + two pages** | The right-hand detail panel component; Check Conformance and Home rebuilt on it. | A failure opens in the panel; Esc closes; the side panel folds and returns; no information lost compared with today's page (a checklist per field, see Testing). |
| **3. Requests** | Request bar hero, Options popover, Save + `…`, calmer response header. | Send a request using only the keyboard; every old control still reachable in two clicks or fewer. |
| **4. The rest** | Scenario sections, Contracts, Spec Report, Agent Readiness, CLI Builder, dialogs. | Same pattern everywhere; pictures regenerated. |

Phase 0 happens on `calm-ui-proposal` (this document and the mock-up). Each later phase gets its own short branch, so no long-lived branch touches every screen. Stop rule: after phase 2, continue only if the before/after measurement (bands above the content, visible controls, text sizes, and a timed "what is the state, what would you do next?" with someone new) has improved. Merge to `main` only per phase and only when the owner agrees; hold a release between phases or accept the mix. A phase the owner dislikes is dropped by not merging the branch (no feature flag, per CLAUDE.md: no half-finished shims).

**Devin:** Mock-up first is right. Changes I would make:

- **Mock up the hard cases, not only the pretty ones:** Check Conformance with failures, warnings, blocked and skipped operations; the same page before the first run; a request with an unresolved variable; everything at 1280 x 800 *and* 900 x 600, in light and dark. Show the failure list both ways: detail panel and expand-in-place.
- **Split phase 1.** 1a: sizes, spacing, surfaces, accent. 1b: rail grouping and side panel header. 1a is easy to judge and undo; 1b changes where things are. Together, the owner cannot tell which one helped.
- **"Feels calmer" needs something to check.** For each screen, count the bands above the content, the visible controls and the text sizes, before and after. Then ask someone new "what is the state, and what would you do next?" and time the answer. The new-user test script can carry this.
- **Take the "before" measurement first**, while today's version is still what people run.
- **The branch wording conflicts with section 9** ("phases 1-4 are on one branch" versus "merge per phase"). I would use one short branch per phase. A long-lived branch that touches nearly every screen will conflict with other frontend work.
- Phase 4 is too big for one phase: five areas plus dialogs. Split it by page.

## 7. Testing

- Existing Vitest suites run unchanged first; where a row becomes collapsed by default, the test opens it (this also proves the detail is still reachable).
- New tests for the detail panel: opens on row activation, closes on Esc, returns focus to the row, restores the side panel width, traps focus while open.
- **Information parity check** for Conformance and Home: a test that renders the old fixture and asserts that every field the old page showed (Expected, Got, Where, In the spec, Check, Why, Fix, baseline counts, environment, attention items) is present in row + panel.
- Accessibility: contrast checked for the new surface steps in both themes (WCAG AA for text), visible focus rings, `prefers-reduced-motion`.
- Playwright smoke for the detail panel at 1280 x 800 and at 1024 x 700 (smallest window we support).
- Screenshots regenerated with the existing screenshot script after each phase.

**Devin:** The information parity test is the best idea here. Corrections and additions:

- **The focus rule contradicts section 9.** "Traps focus while open" makes it a modal, but section 9 wants arrow keys to move between rows while it is open. Choose non-modal: focus is not trapped, Esc closes and returns focus to the row, and the panel is a labelled region. Trap focus only when it covers the whole stage at narrow widths.
- **The smallest supported window is 900 x 600, not 1024 x 700** (`MinWidth`/`MinHeight` in `apps/desktop/wails/main.go`, already covered by `narrow-window.spec.ts`). Extend that file.
- **The parity list is too short.** For Conformance add: several findings per operation, warnings on passing operations, blocked, no answer, skipped, not covered, negative probes, missing values, coverage note, nothing-checked. For Home add: specs, last results per environment, project file, variables set or unset, temporary badge.
- Parity should also assert **what is visible without a click** (verdict, warnings, not-checked counts), or a test passes while everything important is one step away.
- `light-contrast.spec.ts` already measures text in both themes; extend it to the new surfaces instead of writing a new check.
- Add: font size 20 at 900 x 600, long names, a run with 100+ failures (list speed and arrow keys), and one pass with a screen reader.

## 8. Documentation impact

- User guide (`apps/desktop/wails/help/user-guide.md`): pictures regenerated; the sentences that describe "the toolbar row" and "the Needs attention card" updated; a short "Details open on the right" note.
- `docs/images/` regenerated; `2026-12-12-pictures-in-the-user-guide.md` process followed.
- `format-spec.md`: no change.
- Engineering changelog: one entry per merged phase.
- README: only if screenshots in it change.
- Not needed: CLI docs, MCP docs, schema docs.

**Devin:** Mostly complete. Missing:

- `docs/planning/backlog.md`: link this proposal to B-199 and B-200 and close or narrow them.
- `2026-11-21-rail-sidebars-and-last-tab.md` and `2026-12-02-show-in-the-left-bar.md`: note in their decision logs what this one replaces.
- **Startup tips** (they have their own picture script, `screenshots-tips.spec.ts`), and the Settings section of the user guide if the left-bar setting changes meaning.
- **Other repositories:** check the website (`api-workbench-web`) and the course material (`clrsig-project-notes`) for app pictures and for directions that name a place in the left bar. I did not look into them.
- Regenerate the published pictures **once, for the release**, not after every phase as section 7 says; use throwaway screenshots for review in between.

## 9. Risks

- **Taste risk.** "Calm" is subjective; the mock-up phase exists for exactly this reason.
- **Loss of at-a-glance detail for power users.** Mitigation: the detail panel is fast (one click, Esc), keyboard navigable (arrow keys move between rows while the panel is open, so reviewing ten failures is ten key presses, not ten clicks), and nothing is deleted.
- **Narrow windows.** A detail panel plus a side panel is tight at 1024 px; hence the auto-fold of the side panel, and full-screen as the fallback.
- **Test churn** from collapsed-by-default rows (bounded, mechanical).
- **Two looks during migration.** Phases 1-4 are on one branch and merged in order, so users never see a half-calm app for long; the app has no users yet (as of 2026-11-26), so the risk is low.
- **Light theme.** Elevation by shade is easy in dark and needs care in light; both themes are checked in phase 1.

**Devin:** Fair list. "Users never see a half-calm app for long" does not hold if phases merge to `main` separately and a release goes out in between; either hold the release or accept the mix. Risks I would add:

- **False calm (the most serious one).** Moving warnings, skipped or blocked operations a click away can make an incomplete check look like a good one. For a validation tool that is a correctness problem, not a taste problem. Mitigation: the visible-without-a-click list in section 7.
- **Slower expert work.** Reading ten failures by scrolling becomes ten steps, and two failures can no longer be seen together. Mitigation: arrow keys, plus an **Expand all** (also useful for searching and copying everything).
- **Discoverability.** Every `…`, popover and flyout hides something from a newcomer, and there are at least four new ones here.
- **Designing for one person.** No users yet means low cost of change, but also no evidence. The new-user test covers this.
- **Unlimited polishing.** Visual work has no natural end. Agree on the stop rule now: after phase 2, continue only if the before/after measurement improved.

## 10. Open decisions

1. **Try the mock-up first?** Recommendation: **yes**, it costs hours, not days, and avoids building a direction we then dislike.
2. **Is the headline-plus-detail-panel the right answer to "hide details on another screen"?** The alternative is a separate full page per detail (with a back button). Recommendation: the right-hand **panel** (keeps place in the list, faster), with "open full screen" for heavy content.
3. **Rail: move Spec Report, Agent Readiness and CLI Command Builder under one "Tools" entry?** Recommendation: **yes** by default; the "show in the left bar" setting lets anyone pin them back.
4. **Should Home (today's Workspace page) have no side panel?** This partly reverses the 2026-11-21 rule that every icon has a sidebar. Recommendation: **yes**; the panel only repeats what the page says. If you prefer the rule, keep the panel but show only the file tree.
5. **Theme.** The Apple feel is mostly light surfaces. Recommendation: build both, **review light first**, and keep dark as the default only if you like it equally.
6. **Rail with labels or icon-only?** Recommendation: **labels stay**.
7. **Type size.** Base 12 to 14 px is the single biggest lever and the most visible. Recommendation: go to 14 px and let phase 1 show whether the windows still fit.

**Devin:** My answers:

1. **Mock-up first: yes**, with the hard cases listed under section 6.
2. **Detail panel: yes in principle, not decided yet.** Compare it with expand-in-place in the mock-up. If the panel wins: non-modal, no auto-fold, overlay when narrow.
3. **Tools entry: not yet.** Calm the rail visually first; decide after phase 1a.
4. **Home without a side panel: I disagree, mildly.** Clicking an icon and seeing the layout change is the exact inconsistency the owner reported on 2026-11-21. I would keep the panel and remove the repetition: the panel holds the environment and contents, the page holds the actions, attention and last results. If the owner now prefers no panel, that is fine, but as a conscious reversal.
5. **Theme: light first, yes.** But light is *already* the default, so "keep dark as the default" does not apply.
6. **Labels stay: yes.**
7. **14 px: yes, try it**, after the 9-11 px text is cleaned up. The step is from 13, not 12.

Decisions I would add:

8. **Rename Workspace to Home?** Recommendation: **no**. "Workspace" is the product's word for the open folder ("Close workspace"), and the rename does not make anything calmer.
9. **Before or after the new-user test?** B-199 and B-200 say after. Recommendation: do the mock-up now, run the test on today's app as the "before", then start phase 1.
10. **What is the primary action after a failed check?** Recommendation: **Run again**, never Record as baseline.
11. **Which facts may never be hidden behind a click?** Recommendation: verdict, failures, warnings, not-checked counts, active environment, writes enabled.

## 11. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-25 | Proposal written; nothing decided | Claude Code |
| 2026-12-25 | Mock-up first: yes. Detail panel: yes "so far" (compared with expand-in-place in the mock-up). Tools grouping: yes. Workspace page without a side panel: yes. Light theme reviewed first. Base text size: agreed (13 to 14 px). | Owner |
| 2026-12-25 | Not yet answered, proceeding on Devin's recommendations until told otherwise: keep the name "Workspace" (8); mock-up now, new-user test on today's app as the "before", then phase 1 (9); primary action after a failed check is Run again, never Record as baseline (10); never hidden behind a click: verdict, failures, warnings, not-checked counts, active environment, writes enabled (11) | Claude Code |
| 2026-12-25 | Owner liked the mock-up. Feedback: in dark, panels, buttons and editable text are sometimes hard to tell apart. Added section 5.5a (surface, button, field each get their own look) and a "Controls key" screen to the mock-up | Owner, Claude Code |
| 2026-12-25 | Owner reviewed the revised mock-up (including the dark inset fields, the Tools flyout and the Workspace page without a side panel): "yes, it is better". Treated as approval of the direction and of the inset field look; the outlined-field alternative is dropped unless the owner raises it again. Element audit added (`2026-12-25-calm-interface-element-audit.md`): dark surfaces and field edges are within 1.0-1.5:1 of the page, so phase 1a starts with the colour tokens | Owner, Claude Code |
| 2026-12-25 | Decisions 8 and 9 confirmed ("yes" to the open points): the name "Workspace" stays; the new-user test runs on today's app first as the "before" measurement, then phase 1a starts. Decisions 10 and 11 (Run again as the main action; the never-hidden list) were not objected to and stand | Owner |
| 2026-12-25 | **Decision 9 reversed by the owner:** the new-user test will be run on the **new** interface, so everything (phases 1a to 4) is built before testing. The "before" measurement is taken by Claude from the code and screenshots (bands, controls, text sizes per screen), not from people. The stop rule after phase 2 still applies to the measurement, and each phase is still its own short branch | Owner |
| 2026-12-25 | Branch `calm-ui-proposal` created; proposal revised for the above; mock-up built (scratchpad `calm-mockup.html`, not committed) | Claude Code |
| 2026-12-25 | Review comments added to each section (marked **Devin:**); nothing decided, no code changed. Direction supported; main objections: Record as baseline as the primary action, auto-folding the side panel, hover-only controls, hiding warnings and unchecked operations | Devin (Claude Opus 5.6 Medium) |
