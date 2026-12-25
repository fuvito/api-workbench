# Calm interface: element audit ("before" measurement, dark and light)

**Status:** Evidence for `2026-12-25-calm-interface.md` (section 5.5a and phase 1a). Read-only audit; no app code changed.
**Date:** 2026-12-25
**Author:** Claude Code
**Method:** contrast ratios computed (WCAG formula) from the colour tokens in `apps/desktop/frontend/src/index.css`; usage counts from `grep` over `components/` and `App.tsx` without tests; shared classes read in `lib/styles.ts`. Not measured on a screen, so treat the ratios as exact for the tokens and approximate for what a monitor shows.

## 1. The owner's observation, confirmed

"In dark I sometimes cannot tell panels, buttons and editable text apart." The tokens say why: **every dark surface and every edge is within a few percent of the page.**

Contrast between the dark colours the app uses (WCAG asks 3:1 for the edge of an input or button, 1.4.11):

- Input field fill on the page: **1.00:1.** `--color-input` (0.10) is the same lightness as `--color-background` (0.098). The comment says "darker than card surface to create a sunken affordance", but the stage is not a card; it is the darkest surface, so the field cannot be darker.
- Input edge on the page: **1.51:1.** Half of the 3:1 needed.
- Button fill (`--color-muted`) on the page: **1.06:1**; on the chrome (side panel): **1.05:1**.
- Side panel (chrome) on the stage: **1.12:1.** Rail on side panel: **1.09:1.** Card on page: **1.02:1.** The Workspace "section" on the chrome: **1.08:1.**
- A standard border (`--color-border`) on the page: **1.19:1.**

So in dark nothing is visibly different from anything else except by tiny shade steps (about 0.03 of lightness each). Light is better but not good: input edge on the page **2.45:1**, on the input itself **2.68:1** (both below 3:1); button fill on the page **1.20:1**; a card on the page is only white against 0.97.

This is also why the earlier proposal text "separate surfaces already exist" (Devin, 2.2) is true but not enough: they exist, and the steps between them are too small to see.

## 2. One look shared by different kinds

`bg-[var(--color-muted)]` appears **198 times**. It is the fill of: secondary buttons (the pattern `px-3 py-1 text-xs rounded bg-muted hover:bg-border` appears 11 times alone), count badges (`rounded-full ... text-[10px]`), small tags, code blocks (`font-mono ... bg-muted rounded p-3`), selected rows, skeleton loaders, and hover states of text buttons, icon buttons and menu items. Different kinds, one look. Counted usage of the shapes involved:

- `rounded-full` (chips, badges, dots, spinners): 33
- `rounded border` (buttons, cards, small boxes, inputs): 60
- `border-[var(--color-border)]` (the 1.19:1 edge): 118
- `<input>` 84, `<select>` 26, `<textarea>` 6, `type="checkbox"` 18
- `role="tab"`: 6 (the other tab-like strips are plain buttons)
- Fixed 9-11 px text: 283 (rows of labels that look like badges because of size alone)
- `uppercase` labels: 75
- `font-mono` (code, but also paths, IDs, URLs and values): 195, so monospace does not mean "code block" or "field" any more.

Pairs the audit found that a user can confuse, in dark:

1. **Field vs panel.** Same fill, 1.51:1 edge. Fix in the proposal: field is the only inset thing, edge at least 3:1.
2. **Secondary button vs card vs code block.** All `bg-muted`. A "Copy" button and the block it sits beside are the same grey.
3. **Text button vs label.** Icon and text buttons are muted-foreground text with a hover fill; at rest they look like labels, and many labels (muted text) look like buttons. There is no rule that a button always has a verb or an edge.
4. **Count badge vs fact tag vs filter chip.** All small, rounded, `bg-muted`.
5. **Tab vs button.** Six real tabs; many "tabs" are buttons with an underline of their own colour (the rail uses another selected style again, a left bar).
6. **Selected vs hover.** Both are `bg-muted`-ish; the selected row is only a step stronger than hover.
7. **Disabled vs normal.** Disabled controls fade by opacity, which in dark makes them look like labels.
8. **Interactive monospace vs static monospace.** Values, paths and fields all use mono.
9. **Colour used for place, not state.** Rail icon accents (sky, violet, orange, emerald, amber) when active, the same colours as status elsewhere.

## 3. What this changes in the proposal

- Phase 1a gets a **new first step: measure and fix the tokens**, before type and spacing. Targets, both themes: field edge at least 3:1 against what it sits on; button edge or fill at least 3:1 (or a clear fill step plus edge); focus ring at least 3:1; selected row at least 2:1 against its neighbours plus an accent bar (the bar carries the 3:1); status never by colour alone.
- Surface steps must be visible: aim for about 1.3:1 between adjacent layers (rail, side panel, stage) in dark, and keep the faint line between them (Devin's point in 5.1).
- The shared button pattern moves into one named style (like `inputCls`): `buttonCls`, `chipCls`, `tagCls`, `badgeCls`, `tabCls`, `rowCls`, so that "one look per kind" is a property of the code, not of discipline. A test lists the class sets and fails if two kinds share one.
- Extend `light-contrast.spec.ts` with the 3:1 checks above for fields, buttons and focus rings in both themes (it already measures text in both).
- The mock-up's dark tokens (`--field-line` 0.58, `--btn-bg` 0.34, `--card` 0.265, `--hair` 0.32) are a first guess that looks right on a screen. They are not validated numbers; phase 1a measures them.

## 4. Not done in this audit

- No screen was measured; there is no contrast number for the real browser rendering (anti-aliasing, display gamma).
- The element list was derived from class patterns, not from clicking through every dialog. Dialogs, context menus, toasts and the response viewer's toolbar deserve a second pass in phase 1a.
- No change to code or tokens.
