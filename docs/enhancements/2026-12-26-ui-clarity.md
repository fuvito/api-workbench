# UI clarity: what the screens should look like

**Status:** Done (built 2026-12-26, not yet released)
**Source:** [UI/UX check 2026-12-26](../reports/check-2026-12-26.md) (U-01 to U-17)

## Summary

The pieces are clean, but a first-time user cannot read the app as a whole. This says how each part should look. No fix adds explaining text.

## Goals / non-goals

**Goals:** every left bar click changes the page; the two purposes are visible in the bar; one blue button per screen; results before anything else; less to read.

**Non-goals:** no new features, no file format or CLI change, no new dependency.

## Requirement review

Frontend only, so the architecture rules hold. It is large (most pages) and it changes a name the owner had kept: **Contracts becomes Coverage** (`CLAUDE.md` section 1 leaves names to the owner; asking for this to be implemented is that decision). Screenshots on the website and in the course get older again. The smaller alternative is phase 1 alone.

## Design

**Left bar.** Workspace. Then Requests. Then the two purposes, set apart by thin lines, with no captions: Scenarios; then Check Conformance and Coverage. Tools keeps the name "Tools" when a tool is open, and is highlighted.

**Every click opens a page.** Requests shows a request. Scenarios shows the last open scenario, or a Scenarios page with New scenario, Browse templates and Run all. Coverage opens the Coverage page.

**Headlines.** A short line saying what you do here, always starting with a verb, with no grey sentence under it: "Check an API against its spec", "Check a spec for problems", "Check a spec for AI agents", "Build a clrsig command", "See what your runs cover", "Set up the app". The Workspace page keeps the folder's name: it is a thing, not a task.

**Buttons.** One blue button per screen: the next thing to do.

**Request.** One row: method, URL, Send. Options moves to the end of the Params and Headers row, so the URL keeps its width; the response pane starts a little narrower.

**Response.** One line: status, time, size, then actions. The timing bar opens from the time.

**Conformance results.** The result line replaces the page headline. Failed operations come next. The baseline summary sits under them, closed; turning it into filters (All, New, Known, Fixed) is left for later.

**Problems, everywhere.** One line saying what is wrong; opening it shows Where, Why and Fix as rows. The same on Workspace, Check Conformance, Spec Report and Agent Readiness.

**One control per choice.** Side lists that repeat a page's dropdowns are removed. The environment stays in the bottom bar, drawn as a button that can be seen.

**Less text.** Field help in the CLI Command Builder and its "Part by part" list open on demand. The empty Coverage list is one line. The Start from a spec dialog loses its opening paragraph.

**Icons.** Actions used often get a word; the rest go into one menu.

**Start screen.** With no recent workspace, "Try the demo" is the blue button.

**Help.** User Guide first in the menu, Dev Servers last.

## Phasing and acceptance

| Phase | Findings | Done when |
|---|---|---|
| 1. Obvious faults | U-01, 03, 10, 13, 14, 17 | a click on any left bar item shows its page; Send is beside the URL at 900 px |
| 2. Names and buttons | U-02, 07, 08 | the bar reads as above; one blue button per screen |
| 3. Tidy | U-09, 11, 12, 15, 16 | no choice is offered twice; the response body starts near the top |
| 4. Results and reading | U-04, 05, 06 | failures are visible without scrolling at 1280 x 800 |

## Testing

`python scripts/test_changed.py --all` after each phase, including the 900 x 600 layout tests, and screenshots looked at by eye. CI draws wider text than Windows, so a tight fit is not enough.

## Documentation impact

User guide and What We Check where they name "Contracts", the app pictures, engineering changelog. Website and course: at the next release.

## Risks

People who learned the screens find things moved (nobody uses the app yet). Tests tied to old texts change, which can hide a real regression: each changed test is checked for what it guarded.

## Open decisions

None blocking. "Coverage" can be any other word; say so and it changes.

## Decision log

- 2026-12-26: owner asked for this to be written and implemented.
