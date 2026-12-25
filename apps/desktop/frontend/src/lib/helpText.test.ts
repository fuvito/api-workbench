import { describe, it, expect } from 'vitest'
import { splitHelp } from './helpText'

describe('splitHelp', () => {
  it('keeps a one-sentence hint whole', () => {
    expect(splitHelp('The scenario to run.')).toEqual({ first: 'The scenario to run.', rest: '' })
  })

  it('splits after the first sentence and keeps the rest in order', () => {
    expect(splitHelp('Reports hide secrets. Leave this off to see them. Be careful.')).toEqual({
      first: 'Reports hide secrets.',
      rest: 'Leave this off to see them. Be careful.',
    })
  })

  it('does not split inside an abbreviation, a path or a placeholder', () => {
    const text = 'Values such as {{$guid}} or e.g. a/b.yaml are generated'
    expect(splitHelp(text)).toEqual({ first: text, rest: '' })
  })

  it('handles empty text', () => {
    expect(splitHelp('')).toEqual({ first: '', rest: '' })
  })
})
