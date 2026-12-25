import { describe, it, expect } from 'vitest'
import { badgeCls, countCls } from '@/lib/styles'

const sources = Object.entries(
  import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>,
).filter(([file]) => !file.endsWith('.test.tsx'))

// One look for one kind of element: a badge (a short word for a kind or a state) and a count pill are
// drawn by lib/styles.ts, never spelled in a component.
describe('badges and counts', () => {
  it('every badge has the same shape and size, whatever its tone', () => {
    const tones = (['neutral', 'info', 'good', 'warn', 'bad', 'dev'] as const).map(badgeCls)
    const shapes = new Set(tones.map(t => t.split(' ').slice(0, 4).join(' ')))
    expect(shapes.size).toBe(1)
    for (const t of tones) expect(t).not.toMatch(/uppercase|border/)
  })

  it('a count is a muted pill', () => {
    expect(countCls).toContain('rounded-full')
    expect(countCls).toContain('bg-[var(--color-muted)]')
  })

  it('a tinted badge is not drawn by hand in a component', () => {
    const tint = /bg-(emerald|amber|red|violet)-500\/(5|10|15|20)\b|bg-\[var\(--color-accent\)\]\/15/
    const bad = sources.flatMap(([file, text]) =>
      text.split('\n')
        .filter(l => l.includes('<span') && l.includes('rounded') && /\btext-label\b/.test(l) && tint.test(l) && /\bpx-/.test(l))
        .map(l => `${file}: ${l.trim().slice(0, 90)}`),
    )
    expect(bad).toEqual([])
  })

  it('a count pill is not drawn by hand in a component', () => {
    const bad = sources.flatMap(([file, text]) =>
      text.split('\n')
        .filter(l => l.includes('rounded-full') && /\btext-label\b/.test(l) && l.includes('bg-[var(--color-') && /\bpx-/.test(l))
        .map(l => `${file}: ${l.trim().slice(0, 90)}`),
    )
    expect(bad).toEqual([])
  })
})
