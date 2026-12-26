import { describe, it, expect } from 'vitest'

const sources = import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

// A form field looks like inputCls / selectCls of lib/styles, with an edge that can be seen. A component that
// writes its own field style from scratch is how some screens ended with fields that could not be told apart
// from the page.
describe('form fields', () => {
  it('take their look from lib/styles, not from a style of their own', () => {
    const own = Object.entries(sources)
      .filter(([file]) => !file.includes('.test.'))
      .filter(([, src]) => /const (inputClass|inputCls|selectCls|fieldCls|field|specField)\s*=\s*['"`]/.test(src))
      .map(([file]) => file)
    expect(own).toEqual([])
  })
})
