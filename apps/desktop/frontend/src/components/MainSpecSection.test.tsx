import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MainSpecSection } from './MainSpecSection'
import { useMainSpec } from '@/lib/mainSpec'
import { ScenarioMetaSection } from './ScenarioMetaSection'

const bridge = vi.hoisted(() => ({
  getMainSpec: vi.fn(), setMainSpec: vi.fn(), mainSpecForScenario: vi.fn(), getConformContext: vi.fn(),
  viewSpec: vi.fn(), viewScenarioSpec: vi.fn(), pickSpecFile: vi.fn(),
}))
vi.mock('@/lib/bridge', () => bridge)

const none = { written: '', spec: '', address: false }
const set = { written: 'specs/api.yaml', spec: '/ws/specs/api.yaml', address: false }

beforeEach(() => {
  vi.clearAllMocks()
  bridge.getMainSpec.mockResolvedValue(none)
  bridge.getConformContext.mockResolvedValue({ specs: [{ path: '/ws/specs/api.yaml', label: 'specs/api.yaml' }] })
})

function Section({ onChanged }: { onChanged: () => void }) {
  return <MainSpecSection workspacePath="/ws" main={useMainSpec('/ws')} onChanged={onChanged} />
}

describe('main spec', () => {
  it('is set and removed on the Workspace page', async () => {
    bridge.setMainSpec.mockImplementation((spec: string) => {
      bridge.getMainSpec.mockResolvedValue(spec ? set : none)
      return Promise.resolve(spec ? set : none)
    })
    const changed = vi.fn()
    render(<Section onChanged={changed} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Set' }))
    await screen.findByRole('option', { name: 'specs/api.yaml' })
    fireEvent.change(screen.getByLabelText('Choose the main spec'), { target: { value: '/ws/specs/api.yaml' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    const remove = await screen.findByRole('button', { name: 'Remove' })
    expect(screen.getByRole('region', { name: 'Main spec' })).toHaveTextContent('specs/api.yaml')
    expect(bridge.setMainSpec).toHaveBeenCalledWith('/ws/specs/api.yaml')
    expect(changed).toHaveBeenCalled()
    fireEvent.click(remove)
    await waitFor(() => expect(screen.getByRole('button', { name: 'Set' })).toBeInTheDocument())
  })

  it('takes a file the list does not have', async () => {
    bridge.pickSpecFile.mockResolvedValue({ path: '/ws/deep/down/api.yaml' })
    bridge.setMainSpec.mockResolvedValue({ ...none, error: 'no' })
    render(<Section onChanged={vi.fn()} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Set' }))
    fireEvent.click(screen.getByRole('button', { name: 'Choose file…' }))
    await screen.findByRole('option', { name: '/ws/deep/down/api.yaml' })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(bridge.setMainSpec).toHaveBeenCalledWith('/ws/deep/down/api.yaml'))
  })

  it('is offered to a scenario without a spec and applied only on a click', async () => {
    bridge.getMainSpec.mockResolvedValue(set)
    bridge.mainSpecForScenario.mockResolvedValue('../specs/api.yaml')
    const onChange = vi.fn()
    render(<ScenarioMetaSection description="" specFile="" scenarioPath="/ws/scenarios/a.yaml" onChange={onChange} />)
    const use = await screen.findByRole('button', { name: 'Use the main spec' })
    expect(onChange).not.toHaveBeenCalled()
    fireEvent.click(use)
    await waitFor(() => expect(onChange).toHaveBeenCalledWith({ specFile: '../specs/api.yaml' }))
  })

  it('offers nothing when the workspace has none', async () => {
    render(<ScenarioMetaSection description="" specFile="" onChange={vi.fn()} />)
    await waitFor(() => expect(bridge.getMainSpec).toHaveBeenCalled())
    expect(screen.queryByRole('button', { name: 'Use the main spec' })).not.toBeInTheDocument()
  })
})
