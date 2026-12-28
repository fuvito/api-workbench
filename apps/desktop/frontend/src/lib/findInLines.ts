export type FindOptions = { matchCase: boolean; words: boolean; regex: boolean }
/** A match: the index of its line, and where in that line it starts and ends */
export type Match = { line: number; from: number; to: number }

export const MAX_MATCHES = 10000

export function findInLines(lines: string[], query: string, options: FindOptions): { matches: Match[]; more: boolean; bad: boolean } {
  const none = { matches: [], more: false, bad: false }
  if (!query) return none
  let source = options.regex ? query : query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  if (options.words) source = `(?<![\\p{L}\\p{N}_])(?:${source})(?![\\p{L}\\p{N}_])`
  let pattern: RegExp
  try {
    pattern = new RegExp(source, options.matchCase ? 'gu' : 'giu')
  } catch {
    // some patterns are only accepted without the unicode rules, which forbid needless escapes
    try {
      pattern = new RegExp(source, options.matchCase ? 'g' : 'gi')
    } catch {
      return { ...none, bad: true }
    }
  }
  const matches: Match[] = []
  for (let line = 0; line < lines.length; line++) {
    for (const found of lines[line].matchAll(pattern)) {
      if (!found[0]) continue
      if (matches.length === MAX_MATCHES) return { matches, more: true, bad: false }
      matches.push({ line, from: found.index, to: found.index + found[0].length })
    }
  }
  return { matches, more: false, bad: false }
}
