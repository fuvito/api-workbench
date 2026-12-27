import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { TimingDialog } from './ResponseTiming'
import type { TimingData } from '@/lib/bridge'

const timing: TimingData = { dnsMs: 10, connectMs: 20, tlsMs: 0, ttfbMs: 60, transferMs: 10 }
const zero: TimingData = { dnsMs: 0, connectMs: 0, tlsMs: 0, ttfbMs: 0, transferMs: 0 }

describe('TimingDialog', () => {
  it('lists each non-zero phase with its duration and share, plus the total', () => {
    render(<TimingDialog timing={timing} total={123} onClose={vi.fn()} />)
    expect(screen.getByText('Request Timing')).toBeInTheDocument()
    expect(screen.getByText('60 ms')).toBeInTheDocument()
    expect(screen.getByText('60.0%')).toBeInTheDocument()
    expect(screen.getByText('123 ms')).toBeInTheDocument()
    expect(screen.queryByText('TLS')).not.toBeInTheDocument()
  })

  it('does not divide by zero when every phase is zero', () => {
    render(<TimingDialog timing={zero} total={5} onClose={vi.fn()} />)
    expect(screen.getByText('5 ms')).toBeInTheDocument()
  })

  it('closes via the close button, Escape and a backdrop click, but not an inner click', () => {
    const onClose = vi.fn()
    const { container } = render(<TimingDialog timing={timing} total={100} onClose={onClose} />)
    fireEvent.click(screen.getByText('Request Timing'))
    expect(onClose).not.toHaveBeenCalled()
    fireEvent.keyDown(document, { key: 'Enter' })
    expect(onClose).not.toHaveBeenCalled()

    fireEvent.keyDown(document, { key: 'Escape' })
    fireEvent.click(container.firstElementChild!)
    fireEvent.click(screen.getByRole('button'))
    expect(onClose).toHaveBeenCalledTimes(3)
  })
})
