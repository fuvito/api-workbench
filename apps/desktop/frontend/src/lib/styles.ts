// Shared input/select/textarea visual affordance classes.
// Use as the base and add layout classes with cn(): cn(inputCls, 'w-full font-mono px-3 py-1.5')
export const inputCls =
  'bg-[var(--color-input)] border border-[var(--color-input-border)] rounded ' +
  'text-[var(--color-foreground)] text-xs ' +
  'outline-none focus:border-[var(--color-accent)] transition-colors ' +
  'placeholder:text-[var(--color-muted-foreground)]'

export const selectCls = inputCls + ' cursor-pointer'

// The secondary button: an edge you can see (the button edge, not the faint panel edge), a hover fill.
// Add size and layout with cn(): cn(buttonCls, 'px-2.5 py-1')
export const buttonCls =
  'rounded border border-[var(--color-button-border)] text-xs hover:bg-[var(--color-muted)] ' +
  'disabled:opacity-40 disabled:cursor-not-allowed transition-colors'

// The main action of a screen or dialog: filled with the accent. One per screen. Add size and layout with
// cn(): cn(primaryButtonCls, 'px-4 py-1.5 text-xs'). A button that is only on or off is not this: it is
// a toggle, with its own selected look.
export const primaryButtonCls =
  'rounded bg-[var(--color-accent)] text-white font-semibold hover:opacity-90 ' +
  'disabled:opacity-40 disabled:cursor-not-allowed transition-opacity'

// Side panel titles. A title that switches views (Requests / History) is a tab. A panel with one title
// shows it as the same tab, lit, so every panel starts with the same kind of title. Later sections of a
// panel use the smaller heading.
export const panelTitleTextCls = 'text-label font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)]'
export const panelTabCls = (active: boolean) =>
  'px-3 py-2 text-label font-semibold uppercase tracking-widest transition-colors border-b-2 ' +
  (active
    ? 'text-[var(--color-foreground)] border-[var(--color-accent)]'
    : 'text-[var(--color-muted-foreground)] border-transparent hover:text-[var(--color-foreground)]')
export const panelTitleCls = 'self-start ' + panelTabCls(true)
export const panelHeadingCls = 'px-3 pt-3 pb-1 ' + panelTitleTextCls
