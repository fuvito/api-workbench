import { describe, expect, it } from 'vitest'
import { foldRanges, outline, reveal, visibleLines } from './specFold'

const yaml = [
  'info:',             // 0
  '  title: Shop',     // 1
  'paths:',            // 2
  '  /items:',         // 3
  '    get:',          // 4
  '      tags:',       // 5
  '      - items',     // 6
  '      - shop',      // 7
  '',                  // 8
  '    delete:',       // 9
  '      summary: x',  // 10
  'components:',       // 11
  '  schemas: {}',     // 12
]

describe('spec folding', () => {
  const ranges = foldRanges(yaml)

  it('finds the lines under each line, list items at the indent of their key included', () => {
    expect([...ranges].sort((a, b) => a[0] - b[0])).toEqual([[0, 1], [2, 10], [3, 10], [4, 7], [5, 7], [9, 10], [11, 12]])
  })

  it('works on indented JSON, leaving the closing bracket', () => {
    expect([...foldRanges(['{', '  "a": {', '    "b": 1', '  }', '}'])].sort()).toEqual([[0, 3], [1, 2]])
  })

  it('hides what is folded and opens what holds a line', () => {
    const folded = new Set([2, 4])
    expect(visibleLines(yaml.length, ranges, folded)).toEqual([0, 1, 2, 11, 12])
    expect([...reveal(folded, ranges, 6)]).toEqual([])
    expect([...reveal(folded, ranges, 9)]).toEqual([4])
    expect(reveal(folded, ranges, 0)).toBe(folded)
  })

  it('outlines a spec to its paths and methods', () => {
    const shown = visibleLines(yaml.length, ranges, outline(ranges, [4, 9])).map(i => yaml[i].trim()).filter(Boolean)
    expect(shown).toEqual(['info:', 'paths:', '/items:', 'get:', 'delete:', 'components:'])
  })
})
