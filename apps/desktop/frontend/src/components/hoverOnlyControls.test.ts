import { describe, it, expect } from 'vitest'

const sources = import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

// An icon that appears only on hover cannot be seen by a keyboard user who tabs onto it,
// so every such class list must also show it while focus is inside.
describe('controls that show on hover', () => {
  it('also show when focus is inside them', () => {
    const bad: string[] = []
    let seen = 0
    for (const [file, text] of Object.entries(sources)) {
      if (file.endsWith('.test.tsx')) continue
      for (const m of text.matchAll(/opacity-0[^"'`]*?(?:group-hover(?:\/\w+)?|hover):opacity-100[^"'`]*/g)) {
        seen++
        if (!m[0].includes('focus-within:opacity-100')) bad.push(`${file}: ${m[0].slice(0, 80)}`)
      }
    }
    expect(seen).toBeGreaterThan(5)
    expect(bad).toEqual([])
  })
})
