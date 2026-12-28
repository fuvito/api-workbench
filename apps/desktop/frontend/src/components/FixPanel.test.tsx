import { describe, it, expect, vi } from 'vitest'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { FixPanel } from './FixPanel'

const advice = { check: 'missing-operation-id', title: 'GET /pets', what: 'No operationId.', why: 'Tools cannot name it.', fix: 'Add one.', line: 12 }

describe('FixPanel', () => {
  it('copies the finding as a message for whoever owns the API', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    render(<FixPanel id={1} advice={advice} onClose={vi.fn()} />)
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'Copy for the provider' })) })
    expect(writeText).toHaveBeenCalledWith(
      'About your API description (OpenAPI):\nGET /pets\nCheck: missing-operation-id, line 12\n\nWhat was found:\nNo operationId.\n\nWhy it matters:\nTools cannot name it.\n\nSuggested change:\nAdd one.')
    expect(screen.getByRole('status')).toHaveTextContent('Copied')
    vi.unstubAllGlobals()
  })

  it('says when the clipboard cannot be used', async () => {
    vi.stubGlobal('navigator', { clipboard: { writeText: vi.fn().mockRejectedValue(new Error('no')) } })
    render(<FixPanel id={1} advice={advice} onClose={vi.fn()} />)
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'Copy for the provider' })) })
    expect(screen.getByRole('status')).toHaveTextContent('Could not copy')
    vi.unstubAllGlobals()
  })
})
