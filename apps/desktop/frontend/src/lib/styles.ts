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

// The headline of a main page, and of a result that is the answer of a page.
export const pageTitleTextCls = 'text-2xl font-bold tracking-tight [@media(max-height:700px)]:text-lg'
export const pageTitleCls = pageTitleTextCls + ' text-[var(--color-foreground)]'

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

// A count: a small number in a pill (steps, variables, headers).
export const countCls = 'px-1.5 rounded-full bg-[var(--color-muted)] text-label text-[var(--color-muted-foreground)] normal-case tracking-normal'

// A badge: a short word that says what kind or what state something is. One shape, six tones, sentence
// case. The colours are the ones of results (green passed, amber warning, red failed); accent marks
// what is current or new, violet what is only for development.
export type BadgeTone = 'neutral' | 'info' | 'good' | 'warn' | 'bad' | 'dev'
const BADGE_TONES: Record<BadgeTone, string> = {
  neutral: 'bg-[var(--color-muted)] text-[var(--color-muted-foreground)]',
  info: 'bg-[var(--color-accent)]/15 text-[var(--color-accent-text)]',
  good: 'bg-emerald-500/15 text-emerald-400',
  warn: 'bg-amber-500/15 text-amber-400',
  bad: 'bg-red-500/15 text-red-400',
  dev: 'bg-violet-500/15 text-violet-400',
}
export const badgeCls = (tone: BadgeTone) => 'rounded px-1.5 py-0.5 text-label font-medium ' + BADGE_TONES[tone]

// A section caption: the small uppercase word above a group of settings, fields or results. One size, one
// weight, one letter-spacing. Where the colour carries a meaning (covered, failed, a tone), take the type
// alone and add the colour.
export const sectionCaptionTypeCls = 'text-label font-semibold uppercase tracking-widest'
export const sectionCaptionCls = sectionCaptionTypeCls + ' text-[var(--color-muted-foreground)]'
// The left bar's headings have no extra letter spacing: it made the bar wider than its names need, which
// takes room from the page (more with the fonts of Linux)
export const railCaptionCls = 'text-label font-semibold uppercase text-[var(--color-muted-foreground)]'
