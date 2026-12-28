import { describe, it, expect } from 'vitest'
import type { ScenarioResult, StepResult } from '@/lib/bridge'
import { firstFailure } from './firstFailure'

const step = (over: Partial<StepResult>): StepResult =>
  ({ label: 'List users', passed: false, skipped: false, statusCode: 200, durationMs: 1, extracted: {}, assertions: [], ...over })
const run = (...steps: StepResult[]): ScenarioResult => ({ title: 't', passed: false, durationMs: 1, steps })

describe('firstFailure', () => {
  it('names the first failed step and its first failed assertion', () => {
    const failed = step({ assertions: [{ type: 'status', passed: true, message: 'status eq 200' }, { type: 'jsonpath', passed: false, message: '$.total: expected "5"; got "1"' }] })
    expect(firstFailure(run(step({ label: 'Log in', passed: true }), failed, step({ label: 'Later' })))).toBe('List users: $.total: expected "5"; got "1"')
  })

  it('uses the plain explanation before the raw error', () => {
    expect(firstFailure(run(step({ error: 'dial tcp', explanation: { id: 'CS-NET-002', kind: 'connection-refused', what: 'Nothing answered.', check: [] } })))).toBe('List users: Nothing answered.')
    expect(firstFailure(run(step({ error: 'not sent' })))).toBe('List users: not sent')
  })

  it('uses a spec violation when the assertions passed', () => {
    expect(firstFailure(run(step({ specViolations: ['"price" is text'] })))).toBe('List users: "price" is text')
  })

  it('says nothing without a failed step', () => {
    expect(firstFailure(run(step({ passed: true }), step({ skipped: true })))).toBeUndefined()
  })
})
