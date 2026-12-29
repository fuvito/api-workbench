import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { SpecReportTab } from './SpecReportTab'
import { SpecPanelArea } from './SpecPanelArea'
import { providerMessage } from './FixPanel'

const bridge = vi.hoisted(() => ({ getConformContext: vi.fn(), getSpecReport: vi.fn(), exportSpecReport: vi.fn(), pickSpecFile: vi.fn(), saveContentToFile: vi.fn(), findSpecBehindPage: vi.fn() }))
vi.mock('@/lib/bridge', () => bridge)

const refused = {
  source: 'api.yaml', loads: false, errors: 1, warnings: 105, possible: 1,
  groups: [
    { check: 'CS-SPEC-006', title: 'Document that breaks the OpenAPI rules', severity: 'error', why: 'Not loaded.', fix: 'Correct it.', total: 1, items: [{ what: 'no description', fix: 'Correct it.', line: 5 }] },
    { check: 'CS-SPEC-003', title: 'Example', severity: 'warning', why: 'Test data.', fix: '', callers: 'Do not copy the example.', total: 105, items: [{ what: 'schema S', fix: 'Correct the default.', line: 0 }] },
    { check: 'CS-SPEC-007', title: 'Component nothing refers to', severity: 'possible', why: 'May be intended.', fix: 'Remove it.', total: 1, items: [{ what: 'schema Left', fix: 'Remove it.', line: 9 }] },
  ],
}
const specs = [{ path: '/ws/api.yaml', label: 'specs/api.yaml' }]

describe('SpecReportTab', () => {
  it('leaves what concerns your own code out of the message for the provider', () => {
    const message = providerMessage({ check: 'CS-SPEC-003', title: 'Example', what: 'schema S', why: 'Test data.', fix: 'Correct it.', callers: 'Do not copy the example.' })
    expect(message).toContain('Correct it.')
    expect(message).not.toContain('Do not copy the example.')
  })

  beforeEach(() => {
    vi.resetAllMocks()
    bridge.getConformContext.mockResolvedValue({ specs })
    bridge.getSpecReport.mockResolvedValue(refused)
    bridge.exportSpecReport.mockResolvedValue({ content: '<html>' })
  })

  it('reads nothing until asked, then reports on the chosen workspace spec', async () => {
    const onSelectionChange = vi.fn()
    render(<SpecReportTab onSelectionChange={onSelectionChange} />)
    await screen.findByRole('option', { name: 'specs/api.yaml' })
    expect(bridge.getSpecReport).not.toHaveBeenCalled()
    fireEvent.change(screen.getByLabelText('Spec in this workspace'), { target: { value: '/ws/api.yaml' } })
    // choosing a spec reads nothing: the button does
    expect(bridge.getSpecReport).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Show report' }))
    expect(await screen.findByTestId('spec-report-verdict')).toHaveTextContent('The spec does not load: 1 error, 105 warnings, 1 possible problem')
    const page = screen.getByTestId('spec-report-page')
    expect(page).toHaveTextContent('there may be more')
    expect(page).toHaveTextContent('may or may not be errors')
    expect(page).toHaveTextContent('1 possible problemCS-SPEC-007')
    expect(page).toHaveTextContent('line 5')
    expect(page).toHaveTextContent('104 more are in the downloaded report.')
    expect(onSelectionChange).toHaveBeenLastCalledWith('/ws/api.yaml')
  })

  it('says how to fix a finding in the side panel, not in the list, also when the finding has no place', async () => {
    render(<SpecPanelArea resetKey="a"><SpecReportTab /></SpecPanelArea>)
    await screen.findByRole('option', { name: 'specs/api.yaml' })
    fireEvent.change(screen.getByLabelText('Spec in this workspace'), { target: { value: '/ws/api.yaml' } })
    fireEvent.click(screen.getByRole('button', { name: 'Show report' }))
    await screen.findByTestId('spec-report-verdict')
    expect(screen.getByTestId('spec-report-page')).not.toHaveTextContent('Correct the default.')

    fireEvent.click(screen.getByRole('button', { name: 'How to fix: schema S' }))
    const panel = screen.getByRole('complementary', { name: 'How to fix' })
    expect(panel).toHaveTextContent('CS-SPEC-003')
    expect(panel).toHaveTextContent('schema S')
    expect(panel).toHaveTextContent('Test data.')
    expect(panel).toHaveTextContent('Correct the default.')
    expect(screen.getByRole('region', { name: 'If you only call this API' })).toHaveTextContent('Do not copy the example.')
    expect(screen.queryByRole('button', { name: 'View in spec' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Close how to fix' }))
    expect(screen.queryByTestId('spec-panel')).not.toBeInTheDocument()
  })

  it('says which workspace specs are too large to be listed', async () => {
    bridge.getConformContext.mockResolvedValue({ specs, specsTooLarge: ['specs/huge.yaml'] })
    render(<SpecReportTab />)
    expect(await screen.findByText(/Left out, larger than 64 MB: specs\/huge\.yaml/)).toBeInTheDocument()
  })

  it('offers to find the spec behind a documentation page, and puts the chosen address in the field without reading it', async () => {
    bridge.getSpecReport.mockResolvedValue({ error: 'this is a web page (HTML), not an OpenAPI document. Give the address of the file itself' })
    bridge.findSpecBehindPage.mockResolvedValue({ tried: [], candidates: [
      { address: 'https://docs.test/openapi.json', from: 'a usual address', title: 'Shop', version: '1', operations: 4, checked: true, otherHost: false, example: false },
    ] })
    render(<SpecReportTab />)
    fireEvent.click(screen.getByRole('radio', { name: 'Web address' }))
    const field = screen.getByLabelText('Web address of the spec')
    fireEvent.change(field, { target: { value: 'https://docs.test/docs' } })
    fireEvent.click(screen.getByRole('button', { name: 'Show report' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Find the spec behind this page' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Use this address' }))
    expect(field).toHaveValue('https://docs.test/openapi.json')
    expect(bridge.getSpecReport).toHaveBeenCalledTimes(1) // nothing is read until the button is pressed
    expect(screen.queryByTestId('spec-page-finder')).not.toBeInTheDocument()
  })

  it('takes an address or a picked file, and downloads the whole report', async () => {
    bridge.pickSpecFile.mockResolvedValue({ path: '/elsewhere/big.json' })
    render(<SpecReportTab />)
    const show = screen.getByRole('button', { name: 'Show report' })
    expect(show).toBeDisabled()
    fireEvent.click(screen.getByRole('radio', { name: 'Web address' }))
    fireEvent.change(screen.getByLabelText('Web address of the spec'), { target: { value: ' https://specs.test/api.json ' } })
    fireEvent.click(show)
    expect(await screen.findByTestId('spec-report-verdict')).toBeInTheDocument()
    expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: 'https://specs.test/api.json' })
    // the form folds into one line once a report shows; Check again reads the same spec again
    expect(screen.getByTestId('spec-read-summary')).toHaveTextContent('https://specs.test/api.json')
    expect(screen.queryByLabelText('Web address of the spec')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Change spec' }))
    fireEvent.click(screen.getByRole('radio', { name: 'File on disk' }))
    fireEvent.click(screen.getByRole('button', { name: 'Choose file…' }))
    await waitFor(() => expect(screen.getByTestId('spec-source-file')).toHaveTextContent('/elsewhere/big.json'))
    expect(bridge.getSpecReport).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: 'Show report' }))
    await waitFor(() => expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: '/elsewhere/big.json' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Download Markdown' }))
    await waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('<html>', 'spec-report.md'))
    expect(bridge.exportSpecReport).toHaveBeenCalledWith({ specPath: '/elsewhere/big.json' }, 'markdown')
  })

  it('reports on what another page asks for, again when asked again, and says why a spec cannot be read', async () => {
    const { rerender } = render(<SpecReportTab request={{ id: 1, scenarioPath: '/ws/s.yaml' }} />)
    expect(await screen.findByTestId('spec-report-verdict')).toBeInTheDocument()
    expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: undefined, scenarioPath: '/ws/s.yaml' })
    bridge.getSpecReport.mockResolvedValue({ error: 'reading spec: not there', groups: [] })
    rerender(<SpecReportTab request={{ id: 2, specPath: '/ws/api.yaml' }} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('not there')
    expect(screen.queryByRole('button', { name: 'Download HTML' })).not.toBeInTheDocument()
  })

  it('only chooses the spec when the sidebar asks, and reads it when the button is pressed', async () => {
    render(<SpecReportTab request={{ id: 1, specPath: '/ws/api.yaml', select: true }} />)
    await screen.findByRole('option', { name: 'specs/api.yaml' })
    expect(screen.getByLabelText('Spec in this workspace')).toHaveValue('/ws/api.yaml')
    expect(bridge.getSpecReport).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Show report' }))
    expect(await screen.findByTestId('spec-report-verdict')).toBeInTheDocument()
  })
})
