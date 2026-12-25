import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { SpecPageFinder, isWebPageError } from './SpecPageFinder'
import * as bridge from '@/lib/bridge'

vi.mock('@/lib/bridge', () => ({ findSpecBehindPage: vi.fn() }))
const b = vi.mocked(bridge)

const PAGE_ERROR = 'this is a web page (HTML), not an OpenAPI document. Give the address of the file itself'
const found = (over: Partial<bridge.SpecDiscovery> = {}): bridge.SpecDiscovery => ({ candidates: [], tried: [], ...over })

beforeEach(() => vi.clearAllMocks())

describe('SpecPageFinder', () => {
  it('knows the errors that are about a web page', () => {
    expect(isWebPageError(PAGE_ERROR)).toBe(true)
    expect(isWebPageError("that address is GitHub's page about the file (HTML), not the file.")).toBe(true)
    expect(isWebPageError('the server answered 404')).toBe(false)
    expect(isWebPageError('')).toBe(false)
  })

  it('shows nothing for any other error, so a page that is not about a web page is not offered a search', () => {
    const { container } = render(<SpecPageFinder address="https://x/docs" error="the spec could not be fetched: the server answered 404" onChoose={vi.fn()} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('looks only when asked, then lists what was found and chooses nothing by itself', async () => {
    b.findSpecBehindPage.mockResolvedValue(found({ candidates: [
      { address: 'https://x/api.json', from: "the page's settings", title: 'Shop', version: '2', operations: 3, checked: true, otherHost: false, example: false },
    ] }))
    const onChoose = vi.fn()
    render(<SpecPageFinder address="https://x/docs" error={PAGE_ERROR} onChoose={onChoose} />)
    expect(b.findSpecBehindPage).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Find the spec behind this page' }))
    expect(await screen.findByText('https://x/api.json')).toBeInTheDocument()
    expect(b.findSpecBehindPage).toHaveBeenCalledWith('https://x/docs')
    expect(screen.getByText('Shop 2')).toBeInTheDocument()
    expect(screen.getByText(/3 operations/)).toBeInTheDocument()
    expect(onChoose).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Use this address' }))
    expect(onChoose).toHaveBeenCalledWith('https://x/api.json')
  })

  it("marks Swagger's example and an address on another host that was not read", async () => {
    b.findSpecBehindPage.mockResolvedValue(found({ candidates: [
      { address: 'https://petstore.swagger.io/v2/swagger.json', from: "the page's settings", title: '', version: '', operations: 0, checked: false, otherHost: true, example: true },
      { address: 'https://cdn.example.com/spec.yaml', from: "the page's settings", title: '', version: '', operations: 0, checked: false, otherHost: true, example: false },
    ] }))
    render(<SpecPageFinder address="https://x/docs" error={PAGE_ERROR} onChoose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Find the spec behind this page' }))
    expect(await screen.findByText(/Swagger's example \(the Petstore\)/)).toBeInTheDocument()
    expect(screen.getByText('On another host: it was not read.')).toBeInTheDocument()
    expect(screen.getAllByText('Not checked')).toHaveLength(2)
  })

  it('says what was tried, and how to find the link by hand, when nothing is found', async () => {
    b.findSpecBehindPage.mockResolvedValue(found({ tried: [{ address: 'https://x/openapi.json', result: 'the server answered 404' }] }))
    render(<SpecPageFinder address="https://x/docs" error={PAGE_ERROR} onChoose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Find the spec behind this page' }))
    expect(await screen.findByText('No spec found behind this page.')).toBeInTheDocument()
    expect(screen.getByText(/Network tab by json or yaml/)).toBeInTheDocument()
    expect(screen.getByText('https://x/openapi.json: the server answered 404')).toBeInTheDocument()
  })

  it('shows a failed search as an alert, and forgets what it found when the address changes', async () => {
    b.findSpecBehindPage.mockResolvedValueOnce(found({ error: 'a documentation page needs an http or https address' }))
    const { rerender } = render(<SpecPageFinder address="docs" error={PAGE_ERROR} onChoose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Find the spec behind this page' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('needs an http or https address')
    rerender(<SpecPageFinder address="https://x/docs" error={PAGE_ERROR} onChoose={vi.fn()} />)
    await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument())
    expect(screen.getByRole('button', { name: 'Find the spec behind this page' })).toBeInTheDocument()
  })
})
