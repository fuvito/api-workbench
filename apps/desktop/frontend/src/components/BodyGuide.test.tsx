import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen } from '@testing-library/react'
import { BodyGuide } from './BodyGuide'
import * as bridge from '@/lib/bridge'
import type { BodyGuide as Guide } from '@/lib/bridge'

vi.mock('@/lib/bridge', () => ({ checkBody: vi.fn(), viewBodySpec: vi.fn() }))
const b = vi.mocked(bridge)

const guide: Guide = {
  show: true, found: true, method: 'POST', path: '/orders', declares: true, shapes: false,
  fields: [{ name: 'quantity', type: 'integer', required: true }], unknown: ['nmae'], problems: ['quantity: must be an integer'], unfilled: [],
}
const request = { method: 'POST', url: 'http://x/orders', headers: [], queryParams: [], body: { type: 'json', content: '{}' } }

async function show(result: Guide) {
  b.checkBody.mockResolvedValue(result)
  render(<BodyGuide request={request} />)
  await act(async () => { await vi.advanceTimersByTimeAsync(400) })
}

beforeEach(() => { vi.resetAllMocks(); vi.useFakeTimers() })
afterEach(() => { vi.useRealTimers() })

describe('BodyGuide', () => {
  it('shows the fields, what does not fit and a name the spec does not have', async () => {
    await show(guide)
    expect(screen.getByRole('list', { name: 'Fields' })).toHaveTextContent('quantityintegerrequired')
    const check = screen.getByRole('list', { name: 'Body check' })
    expect(check).toHaveTextContent('quantity: must be an integer')
    expect(check).toHaveTextContent('nmae is not in the spec')
    expect(screen.getByRole('region', { name: 'From the spec' })).toHaveTextContent('can still be refused')
  })

  it('says nothing without a main spec', async () => {
    await show({ ...guide, show: false })
    expect(screen.queryByTestId('body-guide')).not.toBeInTheDocument()
  })

  it('never shows an operation the spec lacks as fitting', async () => {
    await show({ ...guide, found: false })
    expect(screen.getByTestId('body-guide')).toHaveTextContent('This operation is not in the spec.')
    expect(screen.queryByRole('list')).not.toBeInTheDocument()
  })
})
