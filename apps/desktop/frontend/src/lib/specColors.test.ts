import { describe, expect, it } from 'vitest'
import { proseLines, specSpans } from './specColors'

const parts = (line: string, method?: string) => specSpans(line, method).map(s => [line.slice(s.from, s.to), s.className])
const name = 'text-[var(--color-accent-text)]'

describe('specSpans', () => {
  it('colours field names in YAML and JSON, and leaves values alone', () => {
    expect(parts('  summary: List the things: all of them')).toEqual([['summary', name]])
    expect(parts('    "type": "string",')).toEqual([['"type"', name]])
    expect(parts('  /pets/{id}:')).toEqual([['/pets/{id}', name]])
    expect(parts('- name: limit')).toEqual([['name', name]])
    expect(parts('  x-internal: true')).toEqual([['x-internal', name]])
    expect(parts('  - plain value')).toEqual([])
    expect(parts('  url: http://localhost:8080')).toEqual([['url', name]])
  })

  it('colours a method only on the line where the operation starts', () => {
    expect(parts('    get:', 'GET')).toEqual([['get', 'font-semibold method-get']])
    expect(parts('    "delete": {', 'DELETE')).toEqual([['"delete"', 'font-semibold method-delete']])
    expect(parts('        head:')).toEqual([['head', name]])
  })

  it('colours status codes by their class', () => {
    expect(parts('  "200":')[0][1]).toContain('emerald')
    expect(parts('  404:')[0][1]).toContain('amber')
    expect(parts('  "5XX": {')[0][1]).toContain('red')
    expect(parts('  default:')).toEqual([['default', 'font-semibold']])
    expect(parts('  default: 10')).toEqual([['default', name]])
    expect(parts('  minimum: 200')).toEqual([['minimum', name]])
  })

  it('greys a comment, and not a # inside a value', () => {
    expect(parts('  type: string # the id')[1]).toEqual(['# the id', 'text-[var(--color-muted-foreground)]'])
    expect(parts('# responses: none')).toEqual([['# responses: none', 'text-[var(--color-muted-foreground)]']])
    expect(parts("  $ref: '#/components/schemas/Pet'")).toEqual([['$ref', name]])
    expect(parts("  description: it's # here")).toHaveLength(2)
  })
})

describe('proseLines', () => {
  it('finds the lines of a block text', () => {
    const lines = ['a:', '  description: |', '    Note: this', '', '    # that', '  type: string', '- summary: >-', '    Text: one', '  name: x']
    expect([...proseLines(lines)]).toEqual([2, 3, 4, 7])
  })
})
