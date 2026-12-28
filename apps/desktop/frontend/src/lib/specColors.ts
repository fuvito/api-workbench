// Colours for the source of a spec, YAML or JSON, one line at a time. Only what helps to find a
// place is coloured (field names, operations, status codes, comments); values keep the text colour.
import { methodClass } from './methodColors'

export type Span = { from: number; to: number; className: string }

const KEY = /^(\s*(?:- +)?)("(?:[^"\\]|\\.)*"|'(?:[^']|'')*'|[^\s#'"[\]{},&*!|>-](?:[^:]|:(?!\s|$))*?|-[^\s:][^:]*?)(\s*:)(?=\s|$|[{["])/
const BLOCK = /(?::|^\s*-)\s+(?:[&!]\S+\s+)*[|>][+-]?\d?[+-]?\s*(?:#.*)?$/

const indentOf = (line: string) => line.length - line.trimStart().length

/** The lines inside a YAML block text (`description: |`): prose, where a colon or # means nothing. */
export function proseLines(lines: string[]): Set<number> {
  const prose = new Set<number>()
  let above = -1
  lines.forEach((line, i) => {
    if (above >= 0) {
      if (line.trim() === '' || indentOf(line) > above) {
        prose.add(i)
        return
      }
      above = -1
    }
    // the indent of the key, not of the dash before it
    if (BLOCK.test(line)) above = line.length - line.replace(/^[\s-]+/, '').length
  })
  return prose
}

function commentAt(line: string): number {
  let quote = ''
  for (let i = 0; i < line.length; i++) {
    const c = line[i]
    if (quote) {
      if (c === '\\' && quote === '"') i++
      else if (c === quote) quote = ''
    } else if ((c === '"' || c === "'") && (i === 0 || ' [{,:'.includes(line[i - 1]))) quote = c
    else if (c === '#' && (i === 0 || line[i - 1] === ' ' || line[i - 1] === '\t')) return i
  }
  return -1
}

function statusClass(code: string): string {
  if (code.startsWith('2')) return 'font-semibold text-emerald-400'
  if (code.startsWith('4')) return 'font-semibold text-amber-400'
  if (code.startsWith('5')) return 'font-semibold text-red-400'
  return 'font-semibold'
}

/** The coloured parts of a line. method is set on the line where an operation starts. */
export function specSpans(line: string, method?: string): Span[] {
  const spans: Span[] = []
  const comment = commentAt(line)
  const key = KEY.exec(line)
  if (key && (comment < 0 || key[1].length < comment)) {
    const from = key[1].length
    const to = from + key[2].length
    const name = key[2].replace(/^["']|["']$/g, '')
    // a response opens a block; `default: 10` in a schema does not
    const opens = /^\s*(?:\{|#|$)/.test(line.slice(to + key[3].length))
    let className = 'text-[var(--color-accent-text)]'
    if (method && name.toUpperCase() === method.toUpperCase()) className = `font-semibold ${methodClass(method)}`
    else if (opens && (/^[1-5](\d\d|XX)$/.test(name) || name === 'default')) className = statusClass(name)
    spans.push({ from, to, className })
  }
  if (comment >= 0) spans.push({ from: comment, to: line.length, className: 'text-[var(--color-muted-foreground)]' })
  return spans
}
