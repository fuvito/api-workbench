import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { AgentReadinessTab } from './AgentReadinessTab'
import { AgentReadinessSidebarPanel } from './AgentReadinessSidebarPanel'

const bridge = vi.hoisted(() => ({ getConformContext: vi.fn(), getAgentReadiness: vi.fn(), exportAgentReadiness: vi.fn(), pickSpecFile: vi.fn(), saveContentToFile: vi.fn() }))
vi.mock('@/lib/bridge', () => bridge)

const report = {
  source: 'notes.yaml', title: 'Notes', version: '2', verdict: 'not-ready', verdictText: 'not ready',
  failures: 1, warnings: 1, notes: 2, operations: 3,
  safety: [{ class: 'read-only', text: 'read-only', count: 1 }, { class: 'changes-data', text: 'changes data', count: 1 }, { class: 'destructive', text: 'destructive', count: 1 }],
  confirm: ['POST /notes (changes data)', 'DELETE /notes/{id} (destructive)'],
  groups: [
    { dimension: 'discoverability', check: 'CS-AGENT-001', title: 'Generic operationId', severity: 'warning', heuristic: false, why: 'A name says nothing.', fix: 'Name it for what it does.', total: 1, items: [{ operation: 'GET /notes', evidence: 'operationId: list', line: 7 }] },
    { dimension: 'safety', check: 'CS-AGENT-015', title: 'Data change without security', severity: 'failure', heuristic: false, why: 'Anyone can change data.', fix: 'Add security.', total: 1, items: [{ operation: 'POST /notes', evidence: 'no security', line: 0 }] },
    { dimension: 'safety', check: 'CS-AGENT-017', title: 'Destructive operation without its effect described', severity: 'note', heuristic: true, why: 'Say what goes.', fix: 'Describe it.', total: 105, items: [{ operation: 'DELETE /notes/{id}', evidence: 'looks destructive', line: 12 }] },
  ],
}
const specs = [{ path: '/ws/notes.yaml', label: 'specs/notes.yaml' }]

describe('AgentReadinessTab', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    bridge.getConformContext.mockResolvedValue({ specs })
    bridge.getAgentReadiness.mockResolvedValue(report)
    bridge.exportAgentReadiness.mockResolvedValue({ content: '<html>' })
  })

  it('reads nothing until asked, then shows the verdict, the safety classes and the checks by question', async () => {
    const onSelectionChange = vi.fn()
    render(<AgentReadinessTab onSelectionChange={onSelectionChange} />)
    await screen.findByRole('option', { name: 'specs/notes.yaml' })
    expect(bridge.getAgentReadiness).not.toHaveBeenCalled()
    fireEvent.change(screen.getByLabelText('Spec in this workspace'), { target: { value: '/ws/notes.yaml' } })
    // choosing a spec reads nothing: the button does
    expect(bridge.getAgentReadiness).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Check readiness' }))
    expect(await screen.findByTestId('agent-readiness-verdict')).toHaveTextContent('Not ready: 1 failure, 1 warning, 2 notes')
    const page = screen.getByTestId('agent-readiness-page')
    expect(page).toHaveTextContent('Notes 2 · notes.yaml · 3 operations')
    expect(page).toHaveTextContent('Safety classes: 1 read-only, 1 changes data, 1 destructive')
    expect(page).toHaveTextContent('2 operations a person should confirm before an agent may call them')
    expect(page).toHaveTextContent('POST /notes (changes data)')
    expect(page).toHaveTextContent('Discoverability · Can an agent tell the operations apart')
    expect(page).toHaveTextContent('1 warningCS-AGENT-001 Generic operationId')
    expect(page).toHaveTextContent('1 failureCS-AGENT-015 Data change without security')
    expect(page).toHaveTextContent('(heuristic)')
    expect(page).toHaveTextContent('line 7')
    expect(page).toHaveTextContent('104 more are in the downloaded report.')
    expect(page).toHaveTextContent('experimental')
    expect(onSelectionChange).toHaveBeenLastCalledWith('/ws/notes.yaml')
    // a question with no finding is not shown
    expect(screen.queryByRole('region', { name: 'Input' })).not.toBeInTheDocument()
  })

  it('says so when there is nothing to report, and does not overstate it', async () => {
    bridge.getAgentReadiness.mockResolvedValue({ ...report, verdict: 'ready', verdictText: 'ready as far as a spec can show', failures: 0, warnings: 0, notes: 0, confirm: [], groups: [] })
    render(<AgentReadinessTab request={{ id: 1, specPath: '/ws/notes.yaml' }} />)
    expect(await screen.findByTestId('agent-readiness-verdict')).toHaveTextContent('Ready as far as a spec can show: 0 failures')
    expect(screen.getByTestId('agent-readiness-page')).toHaveTextContent('not that the server or an adapter is correct')
  })

  it('takes an address or a picked file, and downloads the whole report', async () => {
    bridge.pickSpecFile.mockResolvedValue({ path: '/elsewhere/big.json' })
    render(<AgentReadinessTab />)
    const read = screen.getByRole('button', { name: 'Check readiness' })
    expect(read).toBeDisabled()
    fireEvent.click(screen.getByRole('radio', { name: 'Web address' }))
    fireEvent.change(screen.getByLabelText('Web address of the spec'), { target: { value: ' https://specs.test/api.json ' } })
    fireEvent.click(read)
    expect(await screen.findByTestId('agent-readiness-verdict')).toBeInTheDocument()
    expect(bridge.getAgentReadiness).toHaveBeenLastCalledWith({ specPath: 'https://specs.test/api.json' })
    // the form folds into one line once a report shows; Check again reads the same spec again
    expect(screen.getByTestId('spec-read-summary')).toHaveTextContent('https://specs.test/api.json')
    expect(screen.queryByLabelText('Web address of the spec')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Change spec' }))
    fireEvent.click(screen.getByRole('radio', { name: 'File on disk' }))
    fireEvent.click(screen.getByRole('button', { name: 'Choose file…' }))
    await waitFor(() => expect(screen.getByTestId('spec-source-file')).toHaveTextContent('/elsewhere/big.json'))
    expect(bridge.getAgentReadiness).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: 'Check readiness' }))
    await waitFor(() => expect(bridge.getAgentReadiness).toHaveBeenLastCalledWith({ specPath: '/elsewhere/big.json' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Download Markdown' }))
    await waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('<html>', 'agent-readiness.md'))
    expect(bridge.exportAgentReadiness).toHaveBeenCalledWith({ specPath: '/elsewhere/big.json' }, 'markdown')
  })

  it('reads again when asked again, and says why a spec cannot be read', async () => {
    const { rerender } = render(<AgentReadinessTab request={{ id: 1, scenarioPath: '/ws/s.yaml' }} />)
    expect(await screen.findByTestId('agent-readiness-verdict')).toBeInTheDocument()
    expect(bridge.getAgentReadiness).toHaveBeenLastCalledWith({ specPath: undefined, scenarioPath: '/ws/s.yaml' })
    bridge.getAgentReadiness.mockResolvedValue({ error: 'the spec does not load (the Spec Report says why)', groups: [] })
    rerender(<AgentReadinessTab request={{ id: 2, specPath: '/ws/api.yaml' }} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('the Spec Report says why')
    expect(screen.queryByRole('button', { name: 'Download HTML' })).not.toBeInTheDocument()
  })

  it('only chooses the spec when the sidebar asks, and reads it when the button is pressed', async () => {
    const { rerender } = render(<AgentReadinessTab request={{ id: 1, specPath: '/ws/notes.yaml', select: true }} />)
    await screen.findByRole('option', { name: 'specs/notes.yaml' })
    expect(screen.getByLabelText('Spec in this workspace')).toHaveValue('/ws/notes.yaml')
    expect(bridge.getAgentReadiness).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Check readiness' }))
    expect(await screen.findByTestId('agent-readiness-verdict')).toBeInTheDocument()
    expect(bridge.getAgentReadiness).toHaveBeenCalledTimes(1)
    // choosing another spec takes the old report away: it is not about the chosen spec
    rerender(<AgentReadinessTab request={{ id: 2, specPath: '/ws/other.yaml', select: true }} />)
    await waitFor(() => expect(screen.queryByTestId('agent-readiness-verdict')).not.toBeInTheDocument())
  })

  it('lists the workspace specs in its sidebar', async () => {
    const onSelectSpec = vi.fn()
    render(<AgentReadinessSidebarPanel workspacePath="/ws" selectedSpec="" onSelectSpec={onSelectSpec} />)
    fireEvent.click(await screen.findByRole('button', { name: 'specs/notes.yaml' }))
    expect(onSelectSpec).toHaveBeenCalledWith('/ws/notes.yaml')
  })
})
