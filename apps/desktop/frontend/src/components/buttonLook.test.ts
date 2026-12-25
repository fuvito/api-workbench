import { describe, it, expect } from 'vitest'
import { buttonCls, primaryButtonCls } from '@/lib/styles'

const sources = Object.entries(
  import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>,
).filter(([file]) => !file.endsWith('.test.tsx'))

// One look for one kind of element: a secondary button has the button edge (visible against its panel),
// never the faint panel edge, so it cannot be mistaken for a flat panel.
describe('secondary buttons', () => {
  it('the shared style uses the button edge', () => {
    expect(buttonCls).toContain('border-[var(--color-button-border)]')
    expect(buttonCls).not.toContain('border-[var(--color-border)]')
  })

  it('are not drawn with the faint panel edge', () => {
    const bad = sources.flatMap(([file, text]) =>
      text.split('\n')
        .filter(l => l.includes('rounded') && l.includes('border-[var(--color-border)]') && l.includes('hover:bg-[var(--color-muted)]') && /\bpx-/.test(l))
        .map(l => `${file}: ${l.trim().slice(0, 80)}`),
    )
    expect(bad).toEqual([])
  })
})

// The main action is filled with the accent, in one style (primaryButtonCls). The lines below are the
// buttons that are only selected or not (a choice of one among several): a different kind of element.
const SELECTED_STATE = new Set(['./CliBuilderTab.tsx', './ConfirmDialogs.tsx', './SandboxPanel.tsx', './ScenarioTemplateGallery.tsx', './SnippetButton.tsx'])

describe('primary buttons', () => {
  it('the shared style is filled with the accent and says how it is disabled', () => {
    expect(primaryButtonCls).toContain('bg-[var(--color-accent)]')
    expect(primaryButtonCls).toContain('text-white')
    expect(primaryButtonCls).toContain('disabled:opacity-40')
  })

  it('are not spelled again in a component', () => {
    const bad = sources.flatMap(([file, text]) =>
      text.split('\n')
        .filter(l => l.includes('bg-[var(--color-accent)]') && l.includes('text-white') && !SELECTED_STATE.has(file))
        .map(l => `${file}: ${l.trim().slice(0, 80)}`),
    )
    expect(bad).toEqual([])
  })

})
