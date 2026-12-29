import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, within } from '@testing-library/react'
import { WorkspaceTab } from './WorkspaceTab'
import type { WorkspaceOverview } from '@/lib/bridge'

const bridge = vi.hoisted(() => ({
  openInExplorer: vi.fn(),
  getWorkspaceDescriptions: vi.fn(() => new Promise<Record<string, string>>(() => {})),
  setWorkspaceDescription: vi.fn(),
  getMainSpec: vi.fn(),
}))
vi.mock('@/lib/bridge', () => bridge)

const base: WorkspaceOverview = {
  open: true, path: '/ws/shop', name: 'shop', temporary: false,
  requests: 12, scenarios: 5, environments: 2,
  environmentName: 'Staging', environmentPath: '/ws/shop/environments/staging.yaml', environmentSource: 'remembered',
  envVars: [
    { name: 'baseUrl', secret: false, set: true },
    { name: 'token', secret: true, set: false, unsetRef: 'API_TOKEN' },
  ],
  specs: [
    { ref: '../specs/api.yaml', refs: ['../specs/api.yaml'], path: '/ws/shop/specs/api.yaml', state: 'found', scenarios: ['/ws/shop/scenarios/a.yaml'], coverage: [{ ref: '../specs/api.yaml', total: 10, covered: 6, notCovered: 4, passing: 5, failing: 1 }] },
    { ref: 'https://example.com/openapi.yaml', refs: ['https://example.com/openapi.yaml'], state: 'url', scenarios: ['/ws/shop/scenarios/b.yaml'], coverage: [] },
  ],
  lastRun: {
    at: '2026-11-21T10:00:00Z', scenario: 'Checkout', status: 'passed', environment: { state: 'file', name: 'before', path: 'environments/before.yaml' },
    environments: [
      { environment: { state: 'file', name: 'after', path: 'environments/after.yaml' }, missing: true, scenarios: 5, passed: 4, failed: 1, incomplete: 0, lastNotRun: 0, latestAt: '2026-11-21T09:00:00Z' },
      { environment: { state: 'file', name: 'before', path: 'environments/before.yaml' }, scenarios: 6, passed: 6, failed: 0, incomplete: 0, lastNotRun: 0, latestAt: '2026-11-21T10:00:00Z' },
      { environment: { state: 'none' }, scenarios: 2, passed: 0, failed: 0, incomplete: 1, lastNotRun: 1, latestAt: '2026-11-20T10:00:00Z' },
    ],
  },
  attention: [],
  snapshotAt: '2026-11-21T10:05:00Z',
}

const handlers = {
  onOpenScenario: vi.fn(),
  onOpenContracts: vi.fn(),
  onCloseWorkspace: vi.fn(),
  onRefresh: vi.fn(),
  onStart: vi.fn(),
}

function show(o: WorkspaceOverview, extra: Partial<React.ComponentProps<typeof WorkspaceTab>> = {}) {
  return render(<WorkspaceTab overview={o} error={null} loading={false} {...handlers} {...extra} />)
}

describe('WorkspaceTab', () => {
  beforeEach(() => { vi.clearAllMocks(); bridge.getMainSpec.mockResolvedValue({ written: '', spec: '', address: false }) })

  it('shows the environment and where its choice came from', async () => {
    show(base)
    expect(await screen.findByText('shop')).toBeInTheDocument()
    expect(screen.getByTestId('env-source')).toHaveTextContent('Staging')
    expect(screen.getByTestId('env-source')).toHaveTextContent('remembered for this workspace')
  })

  it('names only the environment values that are not set, and never shows a value', async () => {
    show(base)
    const list = await screen.findByRole('list', { name: 'Values that are not set' })
    expect(screen.getByTestId('env-values')).toHaveTextContent('1 of 2 values set')
    expect(within(list).queryByText('baseUrl')).not.toBeInTheDocument()
    expect(within(list).getByText('token').closest('li')).toHaveTextContent('unset ${API_TOKEN}')
    expect(within(list).getByLabelText('secret')).toBeInTheDocument()
  })

  it('does not show Needs attention when nothing needs it', async () => {
    show(base)
    expect(await screen.findByText('shop')).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'Needs attention' })).not.toBeInTheDocument()
    expect(screen.queryByText('Nothing needs attention.')).not.toBeInTheDocument()
  })

  it('shows no list of specs and one quiet line for the results when there are none', async () => {
    show({ ...base, specs: [], lastRun: undefined })
    expect(await screen.findByRole('region', { name: 'Specs' })).toBeInTheDocument()
    expect(screen.queryByRole('list', { name: 'Specs named by scenarios' })).not.toBeInTheDocument()
    expect(screen.getByLabelText('Last results')).toHaveTextContent('No scenario has run in this workspace yet.')
    expect(screen.queryByRole('region', { name: 'Last results' })).not.toBeInTheDocument()
  })

  it('does not repeat the contents that the sidebar shows', async () => {
    show(base)
    expect(await screen.findByText('shop')).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'Contents' })).not.toBeInTheDocument()
  })

  it('shows each attention item as what, where, why and fix, with a button that goes to the fix', async () => {
    show({
      ...base,
      attention: [{
        id: 'spec-missing', severity: 'warning',
        what: 'The spec file "../specs/gone.yaml" does not exist.',
        where: 'used by scenarios/b.yaml', why: 'Responses are not checked against a spec.', fix: 'Choose the spec file in the Setup row.',
        target: { kind: 'scenario', path: '/ws/shop/scenarios/b.yaml' },
      }],
    })
    const card = await screen.findByRole('article', { name: /does not exist/ })
    expect(card).toHaveTextContent('used by scenarios/b.yaml')
    expect(card).toHaveTextContent('Responses are not checked')
    expect(card).toHaveTextContent('Choose the spec file')
    fireEvent.click(within(card).getByRole('button', { name: 'Open scenario' }))
    expect(handlers.onOpenScenario).toHaveBeenCalledWith('/ws/shop/scenarios/b.yaml', 'b')
  })

  it('offers Coverage for a failing spec and the file manager for an environment file', async () => {
    show({
      ...base,
      attention: [
        { id: 'spec-failing', severity: 'warning', what: '1 of 6 failed', where: 'spec ../specs/api.yaml', why: 'w', fix: 'f', target: { kind: 'contracts', path: '../specs/api.yaml' } },
        { id: 'unset-env-var', severity: 'warning', what: 'API_TOKEN is not set', where: 'environment', why: 'w', fix: 'f', target: { kind: 'environment', path: '/ws/shop/environments/staging.yaml' } },
        { id: 'no-environment', severity: 'warning', what: 'No environment is selected.', where: 'w', why: 'w', fix: 'Choose an environment in the top bar.', target: { kind: 'environment', path: '' } },
      ],
    })
    fireEvent.click(await screen.findByRole('button', { name: 'Open Coverage' }))
    expect(handlers.onOpenContracts).toHaveBeenCalledWith('../specs/api.yaml')
    fireEvent.click(screen.getByRole('button', { name: 'Show environment file' }))
    expect(bridge.openInExplorer).toHaveBeenCalledWith('/ws/shop/environments/staging.yaml')
    expect(screen.getAllByRole('button', { name: /Show environment file/ })).toHaveLength(1)
  })

  it('shows specs with their state and the four coverage totals', async () => {
    show(base)
    const specs = await screen.findByRole('region', { name: 'Specs' })
    expect(specs).toHaveTextContent('found')
    expect(specs).toHaveTextContent('URL, not checked')
    expect(specs).toHaveTextContent('Covered 6, Not covered 4, Passing 5, Failing 1')
    expect(within(specs).getByText('specs/api.yaml')).toBeInTheDocument()
    expect(specs).toHaveTextContent('no coverage recorded yet')
    fireEvent.click(within(specs).getByRole('button', { name: /Covered 6/ }))
    expect(handlers.onOpenContracts).toHaveBeenCalledWith('../specs/api.yaml')
  })

  it('names the main spec once, with how scenarios use it', async () => {
    bridge.getMainSpec.mockResolvedValue({ written: 'specs/api.yaml', spec: '/ws/shop/specs/api.yaml', address: false })
    show(base)
    const main = await screen.findByRole('region', { name: 'Main spec' })
    expect(await within(main).findByRole('button', { name: /Covered 6/ })).toBeInTheDocument()
    expect(screen.getAllByText('specs/api.yaml')).toHaveLength(1)
  })

  it('shows every Coverage card of a spec that scenarios spell differently, each opening its own card', async () => {
    show({
      ...base,
      specs: [{
        ref: 'a/openapi.yaml', refs: ['a/openapi.yaml', 'b/openapi.yaml'], path: '/ws/shop/specs/openapi.yaml', state: 'found', scenarios: ['/ws/shop/scenarios/a.yaml', '/ws/shop/scenarios/b.yaml'],
        coverage: [
          { ref: 'a/openapi.yaml', total: 4, covered: 4, notCovered: 0, passing: 4, failing: 0 },
          { ref: 'b/openapi.yaml', total: 4, covered: 1, notCovered: 3, passing: 0, failing: 1 },
        ],
      }],
    })
    const specs = await screen.findByRole('region', { name: 'Specs' })
    const buttons = within(specs).getAllByRole('button', { name: /Covered/ })
    expect(buttons).toHaveLength(2)
    fireEvent.click(buttons[1])
    expect(handlers.onOpenContracts).toHaveBeenCalledWith('b/openapi.yaml')
  })

  it('shows the last run, and an empty message when there is none', async () => {
    const { unmount } = show(base)
    expect(await screen.findByTestId('last-run')).toBeInTheDocument()
    expect(screen.getByTestId('last-run')).toHaveTextContent('Checkout')
    expect(screen.getByTestId('last-run')).toHaveTextContent('Latest: PASSED Checkout · before')
    // a pass in one environment never takes the failure of another off the page
    const lines = within(screen.getByRole('list', { name: 'Results by environment' })).getAllByRole('listitem')
    expect(lines[0]).toHaveTextContent('after: 5 scenarios, 1 failed')
    expect(lines[0]).toHaveTextContent('environment file not found')
    expect(lines[1]).toHaveTextContent('before: 6 scenarios, none failed')
    expect(lines[2]).toHaveTextContent('No environment: 2 scenarios, none failed, 1 not fully run, latest attempt of 1 not run')
    expect(screen.getByText(/Failing if its latest run in any environment failed/)).toBeInTheDocument()
    unmount()
    show({ ...base, lastRun: undefined })
    expect(await screen.findByText('No scenario has run in this workspace yet.')).toBeInTheDocument()
  })

  it('says the environment and the attention count once, on the page, and not again in a banner', async () => {
    show({ ...base, attention: [{ id: 'x', severity: 'info', what: 'a', where: 'b', why: 'c', fix: 'd', target: { kind: 'scenario', path: '' } }] })
    await screen.findByTestId('workspace-page')
    expect(screen.queryByTestId('workspace-reminder')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Dismiss reminder' })).not.toBeInTheDocument()
    expect(screen.getByTestId('env-source')).toBeInTheDocument()
  })

  it('says what the workspace holds, in one line under its name (the side panel used to)', async () => {
    show({ ...base, requests: 1, scenarios: 8, specs: [] })
    expect(await screen.findByTestId('workspace-counts')).toHaveTextContent('1 request · 8 scenarios · 0 specs')
  })

  it('marks a temporary workspace', async () => {
    show({ ...base, temporary: true, environmentSource: 'temporary' })
    expect(await screen.findByText('temporary')).toBeInTheDocument()
    expect(screen.getByTestId('env-source')).toHaveTextContent('temporary workspace, not remembered')
  })

  it('asks the app to read the workspace again on Refresh', async () => {
    show(base)
    fireEvent.click(await screen.findByRole('button', { name: /Refresh/ }))
    expect(handlers.onRefresh).toHaveBeenCalledTimes(1)
  })

  it('closes the workspace', async () => {
    show(base)
    fireEvent.click(await screen.findByRole('button', { name: 'More actions' }))
    fireEvent.click(screen.getByRole('menuitem', { name: 'Close workspace' }))
    expect(handlers.onCloseWorkspace).toHaveBeenCalled()
  })

  it('keeps Refresh in view and puts Show in file manager and Close workspace in the menu', async () => {
    show(base)
    expect(await screen.findByRole('button', { name: /Refresh/ })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Close workspace' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'More actions' }))
    fireEvent.click(screen.getByRole('menuitem', { name: 'Show in file manager' }))
    expect(bridge.openInExplorer).toHaveBeenCalledWith(base.path)
  })

  it('reports a failed read instead of staying blank', async () => {
    render(<WorkspaceTab overview={null} error="boom" loading={false} {...handlers} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('boom')
  })
})

describe('WorkspaceTab names', () => {
  it('calls the demo by its name, not by its random folder', () => {
    show({ ...base, name: 'clrsig-demo-3743444329', path: 'C:\\Temp\\clrsig-demo-3743444329', temporary: true })
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Demo Server')
  })

  it('says once that no environment is selected', () => {
    show({ ...base, environmentName: '', environmentPath: '', environmentSource: 'none' })
    expect(screen.getByTestId('env-source').textContent).toBe('None selected')
  })
})

describe('WorkspaceTab project file card', () => {
  beforeEach(() => { vi.clearAllMocks(); bridge.getMainSpec.mockResolvedValue({ written: '', spec: '', address: false }) })

  it.each([['no project file', { found: false, keys: [] }], ['older data', undefined]])('has no card with %s', (_, projectFile) => {
    show({ ...base, projectFile })
    expect(screen.queryByTestId('project-file-card')).not.toBeInTheDocument()
  })

  it('lists what a usable project file gives', () => {
    show({ ...base, projectFile: { found: true, path: 'clrsig.yaml', keys: ['spec', 'baseUrl', 'conform.readOnly'] } })
    const card = screen.getByTestId('project-file-card')
    expect(card).toHaveTextContent('clrsig.yaml')
    expect(card).toHaveTextContent('Gives: spec, baseUrl, conform.readOnly.')
    expect(card).toHaveTextContent('clrsig config show')
  })

  it('points to Needs attention when the file cannot be used, and offers to show it', () => {
    show({
      ...base,
      projectFile: { found: true, path: 'clrsig.yaml', error: 'unknown key "baseURL"', keys: [] },
      attention: [{ id: 'project-file-invalid', severity: 'warning', what: 'The project file cannot be used.', where: 'clrsig.yaml', why: 'unknown key "baseURL"', fix: 'Correct the key the message names.', target: { kind: 'projectfile', path: '/ws/shop/clrsig.yaml' } }],
    })
    expect(screen.getByTestId('project-file-card')).toHaveTextContent('Cannot be used: see Needs attention.')
    fireEvent.click(screen.getByRole('button', { name: 'Show project file' }))
    expect(bridge.openInExplorer).toHaveBeenCalledWith('/ws/shop/clrsig.yaml')
  })
})

describe('WorkspaceTab weak scenarios', () => {
  beforeEach(() => { vi.clearAllMocks(); bridge.getMainSpec.mockResolvedValue({ written: '', spec: '', address: false }) })

  it('shows each weak spot of a scenario on its own line, as information, with a button to open it', () => {
    show({
      ...base,
      attention: [{
        id: 'scenario-weak', severity: 'info', what: 'The scenario passes its checks but is weak: 2 things to improve.', where: 'scenarios/weak.yaml',
        why: '[step 1] Ping: has no assertions and extracts nothing\n[step 2] Login: extracts "spare", but no later step uses {{spare}}',
        fix: 'Add an assertion, then run clrsig validate --strict to check it again.', target: { kind: 'scenario', path: '/ws/shop/scenarios/weak.yaml' },
      }],
    })
    const card = screen.getByRole('article', { name: /is weak/ })
    expect(card).toHaveTextContent('[step 1] Ping: has no assertions')
    expect(card).toHaveTextContent('extracts "spare"')
    expect(within(card).getByText(/\[step 1\] Ping/).className).toContain('whitespace-pre-line')
    fireEvent.click(within(card).getByRole('button', { name: 'Open scenario' }))
    expect(handlers.onOpenScenario).toHaveBeenCalledWith('/ws/shop/scenarios/weak.yaml', 'weak')
  })
})

describe('WorkspaceTab — what do you want to do', () => {
  beforeEach(() => { vi.clearAllMocks(); bridge.getMainSpec.mockResolvedValue({ written: '', spec: '', address: false }) })
  const start = () => screen.getByRole('region', { name: 'What do you want to do?' })
  const empty: WorkspaceOverview = { ...base, requests: 0, scenarios: 0, specs: [], lastRun: undefined }
  const click = (name: string) => fireEvent.click(within(start()).getByRole('button', { name }))

  it('puts the two purposes before Needs attention, with Contract Validation needing no spec', () => {
    const item = { id: 'x', severity: 'info' as const, what: 'a', where: 'b', why: 'c', fix: 'd', target: { kind: 'scenario' as const, path: '' } }
    show({ ...base, attention: [item] })
    const regions = screen.getAllByRole('region').map(r => r.getAttribute('aria-label'))
    expect(regions.indexOf('What do you want to do?')).toBeLessThan(regions.indexOf('Needs attention'))
    const contract = within(start()).getByRole('group', { name: 'Contract Validation' })
    expect(contract).toHaveTextContent('Check that what worked still works. No spec needed.')
    expect(contract).toHaveTextContent('5 scenarios')
    expect(contract).toHaveAttribute('title', 'Checks what your scenarios assert. Consumer needs that no test covers are not protected.')
    const conform = within(start()).getByRole('group', { name: 'Spec Conformance' })
    expect(conform).toHaveTextContent('Check that an API behaves as its OpenAPI spec says.')
    expect(conform).toHaveTextContent('2 specs named by scenarios')
  })

  it.each([
    ['Open Scenarios', 'scenarios'], ['Open Conformance', 'conformance'], ['Send a request', 'request'],
  ])('reports "%s" in a workspace with content', (name, action) => {
    show(base)
    click(name)
    expect(handlers.onStart).toHaveBeenCalledWith(action)
  })

  it('offers no first scenario and no import line once the workspace has content', () => {
    show(base)
    expect(within(start()).queryByRole('button', { name: 'Create your first scenario' })).not.toBeInTheDocument()
    expect(within(start()).queryByRole('button', { name: 'Import it as requests' })).not.toBeInTheDocument()
  })

  it.each([
    ['Create your first scenario', 'new-scenario'], ['Browse templates', 'templates'],
    ['Open Conformance', 'conformance'], ['Send a request', 'request'], ['Import it as requests', 'import'],
  ])('reports "%s" in an empty workspace', (name, action) => {
    show(empty)
    click(name)
    expect(handlers.onStart).toHaveBeenCalledWith(action)
  })

  it('says what an empty workspace lacks', () => {
    show(empty)
    expect(start()).toHaveTextContent('No scenarios yet.')
    expect(start()).toHaveTextContent('You need its OpenAPI spec and a running API.')
    expect(within(start()).queryByRole('button', { name: 'Open Scenarios' })).not.toBeInTheDocument()
  })

  it('offers a first scenario, without the import line, when there are requests only', () => {
    show({ ...empty, requests: 3 })
    expect(within(start()).getByRole('button', { name: 'Create your first scenario' })).toBeInTheDocument()
    expect(within(start()).queryByRole('button', { name: 'Import it as requests' })).not.toBeInTheDocument()
  })

  it('counts one scenario and one spec in the singular', () => {
    show({ ...base, scenarios: 1, specs: base.specs.slice(0, 1) })
    expect(start()).toHaveTextContent('1 scenario')
    expect(start()).not.toHaveTextContent('1 scenarios')
    expect(start()).toHaveTextContent('1 spec named by scenarios')
  })
})
