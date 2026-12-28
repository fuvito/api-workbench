import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { viewSpecFields, viewSpecRef } from '@/lib/bridge'
import type { SpecView } from '@/lib/bridge'
import { SpecPanelArea } from './SpecPanelArea'
import { ViewInSpecLink, ViewSpecButton } from './SpecButtons'

vi.mock('@/lib/bridge', () => ({ viewSpecRef: vi.fn(), viewSpecFields: vi.fn() }))

const part: SpecView = {
  name: 'pets.yaml', title: 'GET /pets → 200', first: 10, markFrom: 11, markTo: 11, note: '', reformatted: false,
  lines: ['get:', '  "200":', "    $ref: '#/components/schemas/Pet'"],
  refs: [{ line: 12, ref: '#/components/schemas/Pet', target: 90 }],
  operations: [],
}

const whole: SpecView = {
  ...part, title: '', first: 1, markFrom: 0, markTo: 0, refs: [],
  lines: Array.from({ length: 50_000 }, (_, i) => `line ${i + 1}`),
  operations: [{ method: 'GET', path: '/pets', line: 5 }, { method: 'DELETE', path: '/owners', line: 40_000 }],
}

const show = (load: () => Promise<SpecView>, resetKey = 'a') => (
  <SpecPanelArea resetKey={resetKey}>
    <ViewInSpecLink load={load} />
    <ViewSpecButton load={load} />
  </SpecPanelArea>
)

const open = () => fireEvent.click(screen.getByRole('button', { name: 'View in spec' }))
const marked = () => [...document.querySelectorAll('[data-marked]')].map(e => e.getAttribute('data-line'))

beforeEach(() => { localStorage.clear(); vi.mocked(viewSpecRef).mockReset() })

describe('Spec panel', () => {
  it('shows the lines of the part with the place marked, and closes on Esc', async () => {
    render(show(() => Promise.resolve(part)))
    open()
    expect(await screen.findByTestId('spec-panel-title')).toHaveTextContent('GET /pets → 200 · line 10')
    expect(marked()).toEqual(['11'])
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByTestId('spec-panel')).not.toBeInTheDocument()
  })

  it('follows a reference and goes back', async () => {
    vi.mocked(viewSpecRef).mockResolvedValue({ ...part, title: 'components/schemas/Pet', first: 90, markFrom: 0, markTo: 0, lines: ['Pet:'], refs: [] })
    render(show(() => Promise.resolve(part)))
    open()
    fireEvent.click(await screen.findByRole('button', { name: '#/components/schemas/Pet' }))
    await waitFor(() => expect(screen.getByTestId('spec-panel-title')).toHaveTextContent('components/schemas/Pet'))
    fireEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(screen.getByTestId('spec-panel-title')).toHaveTextContent('GET /pets')
  })

  it('draws only some lines of a long spec and jumps to an operation', async () => {
    render(show(() => Promise.resolve(whole)))
    open()
    const find = await screen.findByRole('textbox', { name: 'Find an operation' })
    expect(screen.queryByRole('list', { name: 'Operations' })).not.toBeInTheDocument()
    expect(document.querySelectorAll('[data-line]').length).toBeLessThan(200)
    fireEvent.change(find, { target: { value: 'owners' } })
    fireEvent.click(screen.getByRole('button', { name: /owners/ }))
    expect(marked()).toEqual(['40000'])
    expect(screen.queryByRole('list', { name: 'Operations' })).not.toBeInTheDocument()
  })

  it('opens as source, shows the fields on request, marks the one concerned and reads a reference when opened', async () => {
    vi.mocked(viewSpecFields).mockResolvedValue([{ name: 'city', type: 'string', required: false }])
    render(show(() => Promise.resolve({
      ...part,
      sections: [
        { title: 'Parameters', fields: [{ name: 'limit', type: 'query · integer', required: false }] },
        { title: 'Response 200', open: true, fields: [{ name: 'age', type: 'integer', required: true, marked: true }, { name: 'home', type: 'Address', required: false, ref: '#/components/schemas/Address' }] },
      ],
    })))
    open()
    expect(await screen.findByRole('tab', { name: 'Source' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getAllByRole('tab').map(t => t.textContent)).toEqual(['Source', 'Structured'])
    fireEvent.click(screen.getByRole('tab', { name: 'Structured' }))
    expect(document.querySelector('[data-marked]')).toHaveTextContent('ageintegerrequired')
    // the section the message is not about stays closed
    expect(screen.queryByText('limit')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Fields of home' }))
    expect(await screen.findByText('city')).toBeInTheDocument()
    expect(viewSpecFields).toHaveBeenCalledWith('#/components/schemas/Address')
    fireEvent.click(screen.getByRole('tab', { name: 'Source' }))
    expect(marked()).toEqual(['11'])
  })

  it('says what is wrong when the spec cannot be shown', async () => {
    render(show(() => Promise.resolve({ ...part, error: 'the path /x is not in this spec' })))
    open()
    expect(await screen.findByRole('alert')).toHaveTextContent('not in this spec')
  })

  it('closes when another page is shown', async () => {
    const load = () => Promise.resolve(part)
    const { rerender } = render(show(load))
    open()
    await screen.findByTestId('spec-panel-title')
    rerender(show(load, 'b'))
    expect(screen.queryByTestId('spec-panel')).not.toBeInTheDocument()
  })

  it('keeps the width chosen with the keyboard', async () => {
    render(show(() => Promise.resolve(part)))
    open()
    fireEvent.keyDown(await screen.findByRole('separator'), { key: 'ArrowLeft' })
    expect(localStorage.getItem('ui.specPanelWidth')).toBe('460')
  })
})
