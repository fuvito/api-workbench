// Folding of a spec's source by indentation, which holds for YAML and for indented JSON alike.
// Lines are counted from 0.

/** For each line with lines under it, the last of them. */
export function foldRanges(lines: string[]): Map<number, number> {
  const ranges = new Map<number, number>()
  const open: { line: number; indent: number; dashes: boolean }[] = []
  let last = -1
  const closeFrom = (indent: number, dash: boolean) => {
    while (open.length > 0) {
      const top = open[open.length - 1]
      // YAML allows the items of a list at the indent of their key
      if (top.indent < indent || (top.indent === indent && dash && top.dashes)) return
      open.pop()
      if (last > top.line) ranges.set(top.line, last)
    }
  }
  lines.forEach((text, i) => {
    const body = text.trimStart()
    if (body === '') return
    const indent = text.length - body.length
    const dash = body === '-' || body.startsWith('- ')
    closeFrom(indent, dash)
    open.push({ line: i, indent, dashes: !dash && body.endsWith(':') })
    last = i
  })
  closeFrom(-1, false)
  return ranges
}

/** The folded lines without those that hide one of the given lines. */
export function reveal(folded: Set<number>, ranges: Map<number, number>, ...shown: number[]): Set<number> {
  const next = new Set([...folded].filter(at => !shown.some(line => line > at && line <= (ranges.get(at) ?? at))))
  return next.size === folded.size ? folded : next
}

/** The lines to draw, in order. */
export function visibleLines(count: number, ranges: Map<number, number>, folded: Set<number>): number[] {
  const out: number[] = []
  for (let i = 0; i < count; i++) {
    out.push(i)
    if (folded.has(i)) i = ranges.get(i) ?? i
  }
  return out
}

/** Everything folded but what leads to an operation, so the paths and their methods are what shows. */
export function outline(ranges: Map<number, number>, operations: number[]): Set<number> {
  const sorted = [...operations].sort((a, b) => a - b)
  const leadsToOne = (from: number, to: number) => {
    let lo = 0
    let hi = sorted.length
    while (lo < hi) {
      const mid = (lo + hi) >> 1
      if (sorted[mid] <= from) lo = mid + 1
      else hi = mid
    }
    return lo < sorted.length && sorted[lo] <= to
  }
  return new Set([...ranges].filter(([from, to]) => !leadsToOne(from, to)).map(([from]) => from))
}
