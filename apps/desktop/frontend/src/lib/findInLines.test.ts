import { describe, it, expect } from 'vitest'
import { findInLines, MAX_MATCHES } from './findInLines'

const lines = ['paths:', '  /pets:', '    description: Pet petId a.b axb']
const plain = { matchCase: false, words: false, regex: false }
const count = (query: string, options = {}) => findInLines(lines, query, { ...plain, ...options }).matches.length

describe('findInLines', () => {
  it('finds text in any case unless case is to match', () => {
    expect(count('pet')).toBe(3)
    expect(count('pet', { matchCase: true })).toBe(2)
  })
  it('finds whole words only', () => expect(count('pet', { words: true })).toBe(1))
  it('reads the text literally unless it is a pattern', () => {
    expect(count('a.b')).toBe(1)
    expect(count('a.b', { regex: true })).toBe(2)
  })
  it('says where', () => expect(findInLines(lines, 'pets', plain).matches).toEqual([{ line: 1, from: 3, to: 7 }]))
  it('says a pattern cannot be read, and ignores empty matches', () => {
    expect(findInLines(lines, '(', { ...plain, regex: true }).bad).toBe(true)
    expect(count('x*', { regex: true })).toBe(1)
  })
  it('stops at a limit and says so', () => {
    const many = findInLines(['a'.repeat(MAX_MATCHES + 5)], 'a', plain)
    expect([many.matches.length, many.more]).toEqual([MAX_MATCHES, true])
  })
})
