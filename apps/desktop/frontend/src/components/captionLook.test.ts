import { describe, it, expect } from 'vitest'
import { sectionCaptionCls, sectionCaptionTypeCls } from '@/lib/styles'

const sources = Object.entries(
  import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>,
).filter(([file]) => !file.endsWith('.test.tsx'))

// One look for one kind of element: the small uppercase caption above a group is drawn by lib/styles.ts
// (sectionCaptionCls, or its type alone where the colour means something). A component does not spell
// uppercase itself, so two captions cannot drift to two sizes again.
describe('section captions', () => {
  it('have one size, one weight and one letter-spacing', () => {
    expect(sectionCaptionTypeCls).toBe('text-label font-semibold uppercase tracking-widest')
    expect(sectionCaptionCls).toContain(sectionCaptionTypeCls)
  })

  it('are not spelled in a component', () => {
    const bad = sources.flatMap(([file, text]) =>
      text.split('\n').filter(l => /\buppercase\b/.test(l)).map(l => `${file}: ${l.trim().slice(0, 90)}`),
    )
    expect(bad).toEqual([])
  })
})
