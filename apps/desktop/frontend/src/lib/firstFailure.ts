import type { ScenarioResult } from '@/lib/bridge'

/** The first failed step of a run and why it failed, in one line; undefined when nothing failed. */
export function firstFailure(result: ScenarioResult): string | undefined {
  const step = (result.steps ?? []).find(s => !s.passed && !s.skipped)
  if (!step) return undefined
  const why = step.explanation?.what
    || step.error
    || (step.assertions ?? []).find(a => !a.passed)?.message
    || step.specViolations?.[0]
  return why ? `${step.label}: ${why}` : step.label
}
