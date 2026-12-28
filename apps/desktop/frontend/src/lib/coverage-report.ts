export function parseOp(op: string): { method: string; path: string } {
  const idx = op.indexOf(' ')
  if (idx === -1) return { method: op, path: '' }
  return { method: op.slice(0, idx), path: op.slice(idx + 1) }
}

export function specLabel(specFile: string): string {
  return specFile.replace(/\\/g, '/').split('/').pop() ?? specFile
}

export type OperationOutcomes = {
  total: number
  covered: number
  passing: number
  failing: number
  // covered, but the last result was not recorded (older data)
  noResult: number
  notCovered: number
}

type OutcomeSource = {
  total: number
  covered?: number
  exercised?: string[]
  missed?: string[]
  operationResults?: Record<string, { lastPassed: boolean }>
}

// Where every operation of the spec stands: passing, failing (by its last result) or not covered.
// passing + failing + noResult = covered, and covered + notCovered = total.
export function operationOutcomes(e: OutcomeSource): OperationOutcomes {
  const exercised = e.exercised ?? []
  let passing = 0, failing = 0
  for (const op of exercised) {
    const r = e.operationResults?.[op]
    if (r) { if (r.lastPassed) passing++; else failing++ }
  }
  // the report's own count when it has one, as the Go core does for every export
  const covered = e.covered ?? exercised.length
  return {
    total: e.total, covered, passing, failing,
    noResult: Math.max(covered - passing - failing, 0),
    notCovered: Math.max(e.total - covered, 0),
  }
}

// A half goes to the even number, so two parts of one total add up to 100 (62.5 and 37.5: 62 and 38).
export function share(count: number, total: number): number {
  if (total <= 0) return 0
  const down = Math.floor((count * 100) / total)
  const rest = (count * 100) % total * 2
  return rest > total || (rest === total && down % 2 === 1) ? down + 1 : down
}
