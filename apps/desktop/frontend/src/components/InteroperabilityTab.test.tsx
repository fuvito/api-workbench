import { act, render, screen, fireEvent, within } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { InteroperabilityTab } from './InteroperabilityTab'
import { InteroperabilitySidebarPanel } from './InteroperabilitySidebarPanel'

const bridge = vi.hoisted(() => ({
  getConformContext: vi.fn(), getAgentReadiness: vi.fn(), exportAgentReadiness: vi.fn(), pickSpecFile: vi.fn(), saveContentToFile: vi.fn(),
  onInteropDoing: vi.fn(), checkGrpc: vi.fn(), cancelGrpc: vi.fn(), pickGrpcFiles: vi.fn(), exportGrpcReport: vi.fn(),
  listSavedAgents: vi.fn(), loadSavedAgent: vi.fn(), saveAgent: vi.fn(), saveAgentBaseline: vi.fn(),
  checkOverview: vi.fn(), cancelOverview: vi.fn(), pickOverviewFiles: vi.fn(), exportOverviewReport: vi.fn(),
  checkRest: vi.fn(), cancelRest: vi.fn(), pickRestFiles: vi.fn(), exportRestReport: vi.fn(),
  checkWs: vi.fn(), cancelWs: vi.fn(), pickWsFiles: vi.fn(), exportWsReport: vi.fn(),
  checkA2a: vi.fn(), cancelA2a: vi.fn(), pickA2aFiles: vi.fn(), exportA2aReport: vi.fn(), checkMcp: vi.fn(), cancelMcp: vi.fn(), pickMcpFiles: vi.fn(), exportMcpReport: vi.fn(), loadAgentCalls: vi.fn(), runAgentCalls: vi.fn(), saveAgentCalls: vi.fn(), listAgentOperations: vi.fn(), exportMcpToolList: vi.fn(),
}))
vi.mock('@/lib/bridge', () => bridge)

const report = {
  schemaVersion: 1, target: 'localhost:50051', protocol: 'grpc', encrypted: false, verdict: 'answers-grpc',
  verdictText: 'answers as gRPC (compared with the contract from files)',
  scope: 'no header or client certificate given; 2027-01-01 19:22 UTC',
  steps: [
    { name: 'gRPC', status: 'passed', detail: 'answered', durationMs: 1 },
    { name: 'Server vs contract', status: 'failed', detail: 'method a.S.Gone is not on the server', checkId: 'CS-GRPC-011', why: 'A client gets UNIMPLEMENTED.', fix: 'Deploy it.', durationMs: 0 },
  ],
  contract: { source: 'files', compared: true, services: [{ name: 'a.S', methods: [{ name: 'Do', request: 'a.M', response: 'a.M' }, { name: 'Watch', request: 'a.M', response: 'a.M', serverStreams: true }] }] },
  notCovered: ['calling a method', 'authentication'],
}

const shown = () => within(screen.getByTestId('grpc-check'))
const type = (label: string | RegExp, value: string) => fireEvent.change(shown().getByLabelText(label), { target: { value } })

describe('InteroperabilityTab', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    bridge.listSavedAgents.mockResolvedValue({ workspace: false, agents: [] })
    bridge.getConformContext.mockResolvedValue({ specs: [] })
    bridge.checkGrpc.mockResolvedValue({ report })
    bridge.pickGrpcFiles.mockResolvedValue({ paths: ['/x/a.proto'] })
    bridge.exportGrpcReport.mockResolvedValue({ content: '# report' })
  })

  it('shows the screen the sidebar picked, keeps what was typed, and sends nothing until asked', () => {
    const { rerender } = render(<InteroperabilityTab part="grpc" />)
    expect(shown().getByRole('button', { name: 'Check' })).toBeDisabled()
    type('Address', 'h:1')
    rerender(<InteroperabilityTab part="readiness" />)
    expect(screen.getByTestId('agent-readiness-page')).toBeVisible()
    rerender(<InteroperabilityTab part="grpc" />)
    expect(shown().getByLabelText('Address')).toHaveValue('h:1')
    expect(bridge.checkGrpc).not.toHaveBeenCalled()
  })

  it('lists the screens in the sidebar, gRPC under Protocols', () => {
    const onSelect = vi.fn()
    render(<InteroperabilitySidebarPanel selected="grpc" onSelect={onSelect} />)
    expect(within(screen.getByRole('region', { name: 'Protocols' })).getByRole('button', { name: /gRPC/ })).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(screen.getByRole('button', { name: /Agent readiness/ }))
    expect(onSelect).toHaveBeenCalledWith('readiness')
  })

  it('Check never calls a method; Call method does', async () => {
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'localhost:50051')
    type('Method', 'a.S/Do')
    type('Request (JSON)', '{"text":"x"}')
    fireEvent.click(shown().getByRole('button', { name: 'Check' }))
    await screen.findByTestId('grpc-result')
    expect(bridge.checkGrpc).toHaveBeenLastCalledWith(expect.objectContaining({ address: 'localhost:50051', method: '', data: '' }))
    fireEvent.click(shown().getByRole('button', { name: 'Call method' }))
    await screen.findByTestId('grpc-result')
    expect(bridge.checkGrpc).toHaveBeenLastCalledWith(expect.objectContaining({ method: 'a.S/Do', data: '{"text":"x"}' }))
  })

  it('shows the verdict, the steps with how to fix, and the methods to choose', async () => {
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'localhost:50051')
    fireEvent.click(shown().getByRole('button', { name: 'Check' }))
    expect(await screen.findByTestId('grpc-verdict')).toHaveTextContent('Answers as gRPC (compared with the contract from files)')
    const result = screen.getByTestId('grpc-result')
    expect(result).toHaveTextContent('CS-GRPC-011')
    expect(result).toHaveTextContent('Fix: Deploy it.')
    expect(result).toHaveTextContent('Watch(a.M) returns stream a.M')
    expect(result).toHaveTextContent('Not covered: calling a method; authentication.')
    expect(within(result).queryByRole('button', { name: 'Use a.S/Watch' })).toBeNull()
    fireEvent.click(within(result).getByRole('button', { name: 'Use a.S/Do' }))
    expect(shown().getByLabelText('Method')).toHaveValue('a.S/Do')
    fireEvent.click(within(result).getByRole('button', { name: 'Download Markdown' }))
    await vi.waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('# report', 'grpc-check.md'))
    expect(screen.getByText(/^Scope: no header or client certificate given/)).toBeTruthy()
  })

  it('takes the contract from chosen files and hides the metadata value', async () => {
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'h:1')
    fireEvent.click(shown().getByRole('button', { name: 'Browse for .proto files' }))
    expect(await shown().findByText('a.proto')).toBeInTheDocument()
    fireEvent.click(shown().getByRole('button', { name: /Add metadata/ }))
    type('Metadata name 1', 'authorization')
    type('Metadata value 1', 'Bearer x')
    expect(shown().getByLabelText('Metadata value 1')).toHaveAttribute('type', 'password')
    fireEvent.click(shown().getByRole('button', { name: 'Check' }))
    await screen.findByTestId('grpc-result')
    expect(bridge.checkGrpc).toHaveBeenLastCalledWith(expect.objectContaining({ protos: ['/x/a.proto'], metadata: [{ name: 'authorization', value: 'Bearer x' }] }))
  })

  it('fills in the public test server, sends nothing and drops what was typed', () => {
    render(<InteroperabilityTab part="grpc" />)
    fireEvent.click(shown().getByRole('button', { name: /Add metadata/ }))
    type('Metadata name 1', 'authorization')
    type('Metadata value 1', 'Bearer mine')
    fireEvent.click(shown().getByRole('button', { name: 'Try it on a test server' }))
    expect(shown().getByText('clrsig grpc grpcb.in:443')).toBeInTheDocument()
    expect(shown().getByText('clrsig grpc grpcb.in:443 --call grpcbin.GRPCBin/DummyUnary --arg f_string=hello --show-reply')).toBeInTheDocument()
    fireEvent.click(shown().getByRole('button', { name: 'Fill in a call that works' }))
    expect(shown().getByLabelText('Address')).toHaveValue('grpcb.in:443')
    expect(shown().getByLabelText('Method')).toHaveValue('grpcbin.GRPCBin/DummyUnary')
    expect(shown().queryByLabelText('Metadata value 1')).toBeNull()
    expect(bridge.checkGrpc).not.toHaveBeenCalled()
  })

  it('says what went wrong', async () => {
    bridge.checkGrpc.mockResolvedValue({ error: 'give host:port' })
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'nonsense')
    fireEvent.click(shown().getByRole('button', { name: 'Check' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('give host:port')
  })

  it('MCP: Check calls nothing, Call tool does, and the tool list can be saved', async () => {
    bridge.checkMcp.mockResolvedValue({ toolListRead: true, report: {
      ...report, protocol: 'mcp', verdict: 'answers-mcp', verdictText: 'answers as MCP', contract: undefined,
      offer: { tools: [{ name: 'findOrder', arguments: ['order_id*'], claimsReadOnly: true, description: 'Find an order.' }], resources: [], prompts: ['chase'] },
    } })
    bridge.exportMcpToolList.mockResolvedValue({ content: '{}' })
    render(<InteroperabilityTab part="mcp" />)
    const mcp = within(screen.getByTestId('mcp-check'))
    fireEvent.change(mcp.getByLabelText('Address'), { target: { value: 'https://x.test/mcp' } })
    fireEvent.change(mcp.getByLabelText('Tool'), { target: { value: 'findOrder' } })
    fireEvent.click(mcp.getByRole('button', { name: 'Check' }))
    const result = within(await screen.findByTestId('mcp-result'))
    expect(bridge.checkMcp).toHaveBeenLastCalledWith(expect.objectContaining({ url: 'https://x.test/mcp', tool: '' }))
    expect(result.getByText('findOrder(order_id*)')).toBeInTheDocument()
    expect(result.getByText('Says it only reads.')).toBeInTheDocument()
    fireEvent.click(result.getByRole('button', { name: 'Save tool list' }))
    await vi.waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('{}', 'tools.json'))
    fireEvent.click(result.getByRole('button', { name: 'Use findOrder' }))
    fireEvent.click(mcp.getByRole('button', { name: 'Call tool' }))
    await screen.findByTestId('mcp-result')
    expect(bridge.checkMcp).toHaveBeenLastCalledWith(expect.objectContaining({ tool: 'findOrder' }))
  })

  it('a click on a command of the help copies it, and says when it could not', async () => {
    const writeText = vi.fn().mockResolvedValueOnce(undefined).mockRejectedValueOnce(new Error('no'))
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    render(<InteroperabilityTab part="mcp" />)
    const mcp = within(screen.getByTestId('mcp-check'))
    fireEvent.click(mcp.getByRole('button', { name: 'Try it on a test server' }))
    fireEvent.change(mcp.getByLabelText('Server'), { target: { value: '1' } })
    const command = 'clrsig mcp check https://proceptio.com/api/demo/mcp'
    fireEvent.click(mcp.getByText(command))
    expect(writeText).toHaveBeenCalledWith(command)
    expect(await mcp.findByText('Copied')).toBeInTheDocument()
    fireEvent.change(mcp.getByLabelText('Server'), { target: { value: '0' } })
    fireEvent.click(mcp.getByText('clrsig mcp check https://app.mockmcp.com/servers/fpFnWsRviXla/mcp'))
    expect(await mcp.findByText('Could not copy')).toBeInTheDocument()
  })

  it('MCP: the help fills in a public demo server, shows the commands and drops what was typed', () => {
    render(<InteroperabilityTab part="mcp" />)
    const mcp = within(screen.getByTestId('mcp-check'))
    fireEvent.click(mcp.getByRole('button', { name: 'Add header' }))
    fireEvent.change(mcp.getByLabelText('Header value 1'), { target: { value: 'Bearer mine' } })
    fireEvent.click(mcp.getByRole('button', { name: 'Try it on a test server' }))
    expect(mcp.queryByText('clrsig mcp check https://proceptio.com/api/demo/mcp')).toBeNull()
    fireEvent.change(mcp.getByLabelText('Server'), { target: { value: '1' } })
    expect(mcp.getByText('clrsig mcp check https://proceptio.com/api/demo/mcp')).toBeInTheDocument()
    expect(mcp.queryByRole('button', { name: 'Fill in a call that works' })).toBeNull()
    fireEvent.change(mcp.getByLabelText('Server'), { target: { value: '0' } })
    expect(mcp.getByText('clrsig mcp check https://app.mockmcp.com/servers/fpFnWsRviXla/mcp --call findOrder --arg order_id=9001 --show-reply')).toBeInTheDocument()
    fireEvent.click(mcp.getByRole('button', { name: 'Fill in a call that works' }))
    expect(mcp.getByLabelText('Address')).toHaveValue('https://app.mockmcp.com/servers/fpFnWsRviXla/mcp')
    expect(mcp.getByLabelText('Tool')).toHaveValue('findOrder')
    expect(mcp.queryByLabelText('Header value 1')).toBeNull()
    expect(bridge.checkMcp).not.toHaveBeenCalled()
  })

  it('Overview runs everything, shows the summary, and Open fills the protocol screen without running it', async () => {
    bridge.checkOverview.mockResolvedValue({ report: {
      schemaVersion: 1, target: 'https://x.test/mcp', time: '', verdict: 'needs-attention', verdictText: 'Needs attention',
      checks: [
        { name: 'MCP', result: 'answers', resultText: 'answers', failures: 0, warnings: 1, report: { steps: [{ name: 'MCP', status: 'passed' }, { name: 'Access', status: 'passed' }, { name: 'Origin', status: 'warning' }], notCovered: [], verdictText: 'answers as MCP', target: 'x' } },
        { name: 'A2A', result: 'answers', resultText: 'answers', failures: 0, warnings: 0, report: { steps: [{ name: 'A2A', status: 'passed' }], versions: { spoken: ['0.3.0'] }, notCovered: [], verdictText: 'answers as A2A', target: 'x' } },
        { name: 'gRPC', result: 'not-found', resultText: 'not found', failures: 0, warnings: 0, report: { steps: [{ name: 'gRPC', status: 'failed' }, { name: 'Reflection', status: 'not-checked' }], notCovered: [], verdictText: 'did not answer', target: 'x' } },
      ],
      findings: [{ check: 'MCP', checkId: 'CS-MCP-015', status: 'warning', detail: 'a foreign web page was not refused', fix: 'Check the Origin header.' }],
      notCovered: ['calling a tool or a method'],
    } })
    const onPart = vi.fn()
    render(<InteroperabilityTab part="overview" onPart={onPart} />)
    const all = within(screen.getByTestId('overview-check'))
    fireEvent.change(all.getByLabelText('Address'), { target: { value: 'https://x.test/mcp' } })
    fireEvent.change(all.getByLabelText('Token (optional)'), { target: { value: 'abc' } })
    fireEvent.click(all.getByRole('button', { name: 'Run all checks' }))
    const result = within(await screen.findByTestId('overview-result'))
    expect(result.getByText('Needs attention')).toBeInTheDocument()
    expect(result.getByText('CS-MCP-015')).toBeInTheDocument()
    // worst step per cell; only what is there has a column, and the others are named in one line
    const row = (name: string) => within(result.getByRole('row', { name: new RegExp(`^${name}`) })).getAllByRole('cell').map(c => c.textContent)
    expect(row('Speaks the protocol')).toEqual(['Passed', 'Passed'])
    expect(row('Versions')).toEqual(['—', '0.3.0'])
    expect(row('Safety')).toEqual(['Warning', '—'])
    expect(result.getByText('Not found:').parentElement).toHaveTextContent('Not found: gRPC')
    expect(result.getByText(/^Not tried:/)).toHaveTextContent('Not tried: REST, WebSocket.')
    // what is wrong stands before the table
    expect(result.getByRole('list', { name: 'Findings' }).compareDocumentPosition(result.getByRole('table', { name: 'Checks' }))).toBe(Node.DOCUMENT_POSITION_FOLLOWING)

    fireEvent.click(result.getByRole('button', { name: 'Open gRPC' }))
    expect(onPart).toHaveBeenLastCalledWith('grpc')
    expect(shown().getByLabelText('Address')).toHaveValue('x.test:443')
    fireEvent.click(result.getByRole('button', { name: 'Open MCP' }))
    const mcp = within(screen.getByTestId('mcp-check'))
    expect(mcp.getByLabelText('Address')).toHaveValue('https://x.test/mcp')
    expect(mcp.getByLabelText('Token (optional)')).toHaveValue('abc')
    expect(bridge.checkMcp).not.toHaveBeenCalled()
    expect(bridge.checkGrpc).not.toHaveBeenCalled()
  })

  it('Overview: an agent that cannot be spoken to reads "Could not check"', async () => {
    bridge.checkOverview.mockResolvedValue({ report: { schemaVersion: 1, target: 'https://x.test', time: '', verdict: 'could-not-check', verdictText: 'Could not check', findings: [], notCovered: [],
      checks: [{ name: 'MCP', result: 'could-not-check', resultText: 'could not check', failures: 1, warnings: 0, report: { steps: [{ name: 'Identity', status: 'failed' }], notCovered: [], verdictText: 'refused', target: 'x' } }, { name: 'A2A', result: 'not-spoken', resultText: 'could not check', failures: 0, warnings: 0, report: { steps: [{ name: 'Interface', status: 'not-checked' }], notCovered: [], verdictText: 'could not check', target: 'x' } }] } })
    render(<InteroperabilityTab part="overview" onPart={vi.fn()} />)
    const all = within(screen.getByTestId('overview-check'))
    fireEvent.change(all.getByLabelText('Address'), { target: { value: 'https://x.test' } })
    fireEvent.click(all.getByRole('button', { name: 'Run all checks' }))
    const result = within(await screen.findByTestId('overview-result'))
    expect(within(result.getByRole('row', { name: /^Speaks the protocol/ })).getByText('Could not check')).toBeInTheDocument()
    expect(within(result.getByRole('row', { name: /^Identity and access/ })).getByText('Failed')).toBeInTheDocument()
  })

  it('Overview: the help fills in one public server and drops what was typed', () => {
    render(<InteroperabilityTab part="overview" />)
    const all = within(screen.getByTestId('overview-check'))
    fireEvent.change(all.getByLabelText('Token (optional)'), { target: { value: 'mine' } })
    fireEvent.click(all.getByRole('button', { name: 'Try it on a test agent' }))
    expect(all.getByText('clrsig interop https://app.mockmcp.com/servers/fpFnWsRviXla/mcp --expect-protocol mcp')).toBeInTheDocument()
    fireEvent.change(all.getByLabelText('Server'), { target: { value: '2' } })
    fireEvent.click(all.getByRole('button', { name: 'Fill in this agent' }))
    expect(all.getByLabelText('Address')).toHaveValue('grpcb.in:443')
    expect(all.getByLabelText('Token (optional)')).toHaveValue('')
    expect(all.getByRole('checkbox', { name: 'gRPC' })).toBeChecked()
    expect(bridge.checkOverview).not.toHaveBeenCalled()
  })

  it('Overview: opens a saved agent, shows what changed and records only when asked', async () => {
    const input = { address: 'https://x.test/mcp', token: '', expectMcp: true, expectA2a: false, expectGrpc: false, spec: '', caFile: '', clientCertFile: '', clientKeyFile: '',
      protos: [], expectFile: '', timeoutSeconds: 10, headerVars: [{ name: 'Authorization', env: 'T' }], agentPath: '/ws/agents/o.yaml', agentName: 'Orders' }
    bridge.listSavedAgents.mockResolvedValue({ workspace: true, agents: [{ path: input.agentPath, name: 'Orders' }] })
    bridge.loadSavedAgent.mockResolvedValue({ path: input.agentPath, input })
    bridge.saveAgentBaseline.mockResolvedValue({ path: '/ws/agents/o.baseline.yaml' })
    bridge.checkOverview.mockResolvedValue({ saved: true, report: {
      schemaVersion: 1, target: input.address, time: '', verdict: 'problems', verdictText: 'Problems found', checks: [], findings: [], notCovered: [],
      compared: true, changes: [{ check: 'MCP', kind: 'failure', checkId: 'CS-INTEROP-005', text: 'tool list is gone' }],
    } })
    render(<InteroperabilityTab part="overview" />)
    const all = within(screen.getByTestId('overview-check'))
    await all.findByRole('option', { name: 'Orders' }, { timeout: 5000 })
    fireEvent.change(all.getByLabelText('Saved agent'), { target: { value: input.agentPath } })
    await vi.waitFor(() => expect(all.getByLabelText('Environment variable 1')).toHaveValue('T'))
    expect(bridge.checkOverview).not.toHaveBeenCalled()
    fireEvent.click(all.getByRole('button', { name: 'Run all checks' }))
    expect(await screen.findByText('tool list is gone', { exact: false })).toBeInTheDocument()
    expect(bridge.saveAgentBaseline).not.toHaveBeenCalled()
    fireEvent.click(all.getByRole('button', { name: 'Record again' }))
    expect(await all.findByText(/^Recorded/, {}, { timeout: 5000 })).toBeInTheDocument()
  }, 20_000)

  it('Discovery & Capability: says when there is nothing, and shows what the last run found', async () => {
    const onPart = vi.fn()
    const mcp = { ...report, target: 'https://x.test/mcp', protocol: 'mcp',
      steps: [{ name: 'Tool arguments', status: 'warning', detail: 'without a type or a description (1): find.id', checkId: 'CS-DISC-003', fix: 'Say what it is.', durationMs: 0 }, { name: 'Identity', status: 'failed', detail: 'a made-up token is accepted', checkId: 'CS-SEC-001', durationMs: 0 }, { name: 'Lifecycle', status: 'failed', detail: 'a closed session is still served', checkId: 'CS-LIFE-002', durationMs: 0 }],
      offer: { tools: [{ name: 'find', description: 'Finds.' }], resources: [], prompts: [] },
      claims: [{ capability: 'tools', claimed: true, answers: 'yes' }, { capability: 'prompts', claimed: false, answers: 'yes' }],
      shapes: [{ name: 'find', direction: 'input', fields: [{ name: 'createdAt', type: 'string', required: true }] }] }
    const a2a = { ...report, target: 'https://x.test', protocol: 'a2a', steps: [], claims: [{ capability: 'streaming', claimed: true, answers: 'no' }] }
    bridge.checkOverview.mockResolvedValue({ report: { schemaVersion: 1, target: 'https://x.test', time: '', verdict: 'problems', verdictText: 'Problems found', findings: [], notCovered: [],
      checks: [{ name: 'MCP', result: 'answers', resultText: 'answers', failures: 0, warnings: 1, report: mcp }, { name: 'A2A', result: 'answers', resultText: 'answers', failures: 1, warnings: 0, report: a2a }] } })
    const { rerender } = render(<InteroperabilityTab part="discovery" onPart={onPart} />)
    fireEvent.click(screen.getAllByRole('button', { name: 'Go to Overview' })[0])
    expect(onPart).toHaveBeenCalledWith('overview')

    rerender(<InteroperabilityTab part="overview" onPart={onPart} />)
    const all = within(screen.getByTestId('overview-check'))
    fireEvent.change(all.getByLabelText('Address'), { target: { value: 'https://x.test' } })
    fireEvent.click(all.getByRole('button', { name: 'Run all checks' }))
    expect(await all.findByRole('row', { name: /Claims hold Passed Failed/ })).toBeInTheDocument()

    rerender(<InteroperabilityTab part="discovery" onPart={onPart} />)
    const table = within(screen.getByRole('table', { name: 'Capabilities' }))
    expect(table.getByRole('row', { name: /Streaming A2A Yes No: the claim is false/ })).toBeInTheDocument()
    expect(table.getByRole('row', { name: /Prompts MCP No Yes, though not declared/ })).toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'MCP missing' })).toHaveTextContent('CS-DISC-003')
    expect(bridge.checkOverview).toHaveBeenCalledTimes(1)

    rerender(<InteroperabilityTab part="schema" onPart={onPart} />)
    const data = within(screen.getByRole('region', { name: 'MCP data' }))
    expect(data.getByRole('row', { name: /createdAt string yes/ })).toBeInTheDocument()
    rerender(<InteroperabilityTab part="security" onPart={onPart} />)
    expect(within(screen.getByRole('region', { name: 'MCP identity' })).getByRole('row', { name: /Identity Failed a made-up token is accepted.*CS-SEC-001/ })).toBeInTheDocument()
    rerender(<InteroperabilityTab part="lifecycle" onPart={onPart} />)
    expect(within(screen.getByRole('region', { name: 'MCP lifecycle' })).getByRole('row', { name: /Lifecycle Failed a closed session is still served.*CS-LIFE-002/ })).toBeInTheDocument()
    rerender(<InteroperabilityTab part="discovery" onPart={onPart} />)

    fireEvent.click(screen.getAllByRole('button', { name: 'Run again' })[0])
    await vi.waitFor(() => expect(screen.getAllByRole('button', { name: 'Run again' })[0]).toBeEnabled())
    expect(bridge.checkOverview).toHaveBeenCalledTimes(2)
    expect(bridge.checkOverview.mock.calls[1]).toEqual(bridge.checkOverview.mock.calls[0])
    fireEvent.click(screen.getAllByRole('button', { name: 'Clear' })[0])
    expect(screen.getAllByRole('button', { name: 'Go to Overview' })).toHaveLength(5)
  }, 20_000)

  it('Run again repeats a gRPC check, and its screen shows the new run', async () => {
    const step = (detail: string) => ({ report: { ...report, steps: [{ name: 'gRPC', status: 'passed' as const, detail, durationMs: 1 }] } })
    bridge.checkGrpc.mockResolvedValueOnce(step('the first answer')).mockResolvedValue(step('the second answer'))
    const { rerender } = render(<InteroperabilityTab part="grpc" />)
    const grpc = within(screen.getByTestId('grpc-check'))
    fireEvent.change(grpc.getByLabelText('Address'), { target: { value: 'agent.example.com:443' } })
    fireEvent.click(grpc.getByRole('button', { name: 'Check' }))
    await grpc.findByText(/the first answer/)
    rerender(<InteroperabilityTab part="schema" />)

    fireEvent.click(screen.getAllByRole('button', { name: 'Run again' })[0])

    expect(await grpc.findByText(/the second answer/)).toBeInTheDocument()
    expect(grpc.queryByText(/the first answer/)).not.toBeInTheDocument()
    expect(bridge.checkGrpc).toHaveBeenCalledTimes(2)
    expect(bridge.checkGrpc.mock.calls[1]).toEqual(bridge.checkGrpc.mock.calls[0])
    expect(bridge.checkOverview).not.toHaveBeenCalled()
  }, 20_000)

  it('a typed token goes as a bearer token, in place of an Authorization header', async () => {
    bridge.checkMcp.mockResolvedValue({ report: { ...report, protocol: 'mcp' }, toolListRead: false })
    render(<InteroperabilityTab part="mcp" />)
    const mcp = within(screen.getByTestId('mcp-check'))
    fireEvent.change(mcp.getByLabelText('Address'), { target: { value: 'https://x.test/mcp' } })
    fireEvent.click(mcp.getByRole('button', { name: 'Add header' }))
    fireEvent.change(mcp.getByLabelText('Header name 1'), { target: { value: 'authorization' } })
    fireEvent.change(mcp.getByLabelText('Header value 1'), { target: { value: 'Bearer old' } })
    fireEvent.change(mcp.getByLabelText('Token (optional)'), { target: { value: 'abc' } })
    fireEvent.click(mcp.getByRole('button', { name: 'Check' }))
    await screen.findByTestId('mcp-result')
    expect(bridge.checkMcp).toHaveBeenLastCalledWith(expect.objectContaining({ headers: [{ name: 'Authorization', value: 'Bearer abc' }] }))
  }, 20_000)

  it('says what a running check is waiting for', async () => {
    let tell = (_: string) => {}
    bridge.onInteropDoing.mockImplementation((_: string, cb: (what: string) => void) => { tell = cb; return () => {} })
    bridge.checkGrpc.mockReturnValue(new Promise(() => {}))
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'localhost:50051')
    fireEvent.click(shown().getByRole('button', { name: 'Check' }))
    expect(shown().getByText('Checking…')).toBeInTheDocument()
    act(() => tell('asking who gets in'))
    expect(shown().getByText('Checking: asking who gets in')).toBeInTheDocument()
    expect(bridge.onInteropDoing).toHaveBeenCalledWith('grpc', expect.any(Function))
  })

  it('REST and WebSocket: a filled test agent is checked, and a message goes only by its button', async () => {
    bridge.checkRest.mockResolvedValue({ report: { ...report, protocol: 'rest' } })
    bridge.checkWs.mockResolvedValue({ report: { ...report, protocol: 'websocket' } })
    const { rerender } = render(<InteroperabilityTab part="rest" />)
    const rest = within(screen.getByTestId('rest-check'))
    fireEvent.click(rest.getByRole('button', { name: 'Try it on a test agent' }))
    fireEvent.click(rest.getByRole('button', { name: 'Fill in this agent' }))
    expect(rest.getByLabelText('Address')).toHaveValue('http://127.0.0.1:50090')
    expect(bridge.checkRest).not.toHaveBeenCalled()
    fireEvent.click(rest.getByRole('button', { name: 'Check' }))
    await vi.waitFor(() => expect(bridge.checkRest).toHaveBeenCalled())

    rerender(<InteroperabilityTab part="ws" />)
    const ws = within(screen.getByTestId('ws-check'))
    fireEvent.change(ws.getByLabelText('Address'), { target: { value: 'ws://x.test' } })
    fireEvent.change(ws.getByLabelText('Message'), { target: { value: 'hello' } })
    fireEvent.click(ws.getByRole('button', { name: 'Check' }))
    await vi.waitFor(() => expect(bridge.checkWs).toHaveBeenLastCalledWith(expect.objectContaining({ address: 'ws://x.test', message: '' })))
    await vi.waitFor(() => expect(ws.getByRole('button', { name: 'Send message' })).toBeEnabled())
    fireEvent.click(ws.getByRole('button', { name: 'Send message' }))
    await vi.waitFor(() => expect(bridge.checkWs).toHaveBeenLastCalledWith(expect.objectContaining({ message: 'hello' })))
  })

  it('Invocation: makes only the calls listed, when asked, and shows what came of them', async () => {
    bridge.listSavedAgents.mockResolvedValue({ workspace: true, agents: [{ path: '/w/agents/a.yaml', name: 'Orders' }] })
    bridge.loadAgentCalls.mockResolvedValue({ address: 'https://x.test/mcp', calls: [] })
    const listed = { ...report, target: 'https://x.test/mcp', protocol: 'mcp', steps: [], offer: { tools: [{ name: 'find' }], resources: [], prompts: [] },
      shapes: [{ name: 'find', direction: 'input', fields: [{ name: 'id', type: 'integer', required: true }, { name: 'note', type: 'string' }] }] }
    bridge.listAgentOperations.mockResolvedValue({ calls: [], report: listed })
    render(<InteroperabilityTab part="invocation" />)
    fireEvent.change(await screen.findByLabelText('Agent', { selector: 'select' }, { timeout: 5000 }), { target: { value: '/w/agents/a.yaml' } })
    expect(await screen.findByText('https://x.test/mcp')).toBeInTheDocument()
    expect(bridge.listAgentOperations).not.toHaveBeenCalled()
    const page = within(screen.getByTestId('invocation-page'))
    fireEvent.click(page.getByRole('button', { name: 'List tools' }))
    fireEvent.change(await page.findByLabelText('Tool'), { target: { value: 'find' } })
    fireEvent.click(page.getByRole('button', { name: 'Add call' }))
    expect(page.getByLabelText('Input (JSON)')).toHaveValue('{"id":0}')

    bridge.runAgentCalls.mockResolvedValue({ calls: [], report: { ...listed, calls: [{ protocol: 'mcp', tool: 'find', expect: 'success', status: 'failed', reply: 'oops',
      steps: [{ name: 'Calls', status: 'failed', detail: 'find: without id was accepted', checkId: 'CS-CALL-004', durationMs: 0 }] }] } })
    fireEvent.click(page.getByRole('button', { name: 'Run calls' }))
    expect(await page.findByText('find: without id was accepted')).toBeInTheDocument()
    expect(bridge.runAgentCalls).toHaveBeenLastCalledWith('/w/agents/a.yaml', '', [{ protocol: 'mcp', name: 'find', input: '{"id":0}', expect: 'success', contains: '', wrongInput: false, changesData: false, again: false, same: '', idempotencyKey: false, cancel: false }])
    fireEvent.click(page.getByLabelText(/^Send it again/))
    fireEvent.change(page.getByLabelText('Field that must stay the same (optional)'), { target: { value: 'order_id' } })
    fireEvent.click(page.getByRole('button', { name: 'Run calls' }))
    await vi.waitFor(() => expect(bridge.runAgentCalls).toHaveBeenLastCalledWith('/w/agents/a.yaml', '', [expect.objectContaining({ again: true, same: 'order_id' })]))
    expect(await page.findByText('find: without id was accepted')).toBeInTheDocument()
    fireEvent.change(page.getByLabelText('Expect'), { target: { value: 'refused' } })
    expect(page.queryByLabelText(/^Send it again/)).not.toBeInTheDocument()
    expect(page.queryByText('find: without id was accepted')).not.toBeInTheDocument()

    // a REST call that changes data says so, and is marked only by the user
    bridge.listAgentOperations.mockResolvedValue({ calls: [], report: { ...listed, shapes: [{ name: 'POST /orders', direction: 'input', fields: [{ name: 'item', type: 'string', required: true }] }] } })
    fireEvent.change(page.getByLabelText('Protocol'), { target: { value: 'rest' } })
    fireEvent.click(page.getByRole('button', { name: 'List operations' }))
    fireEvent.change(await page.findByLabelText('Operation'), { target: { value: 'POST /orders' } })
    fireEvent.click(page.getByRole('button', { name: 'Add call' }))
    expect(page.getByLabelText('This call changes data, and I mean to run it')).not.toBeChecked()
    fireEvent.change(page.getByLabelText('Protocol'), { target: { value: 'a2a' } })
    fireEvent.click(page.getByRole('button', { name: 'Add message' }))
    expect(page.getAllByLabelText('Input (JSON)')[2]).toHaveValue('{"text":""}')
    fireEvent.click(page.getByLabelText('Cancel its task while it runs'))
    expect(within(page.getByRole('region', { name: 'Call 3' })).queryByLabelText(/^Send it again/)).not.toBeInTheDocument()
  })

  it('Open takes the variables of a saved agent to the protocol screen, and sends them with its check', async () => {
    const vars = [{ name: 'Authorization', env: 'ORDERS_TOKEN' }]
    bridge.checkOverview.mockResolvedValue({ report: { schemaVersion: 1, target: 'https://x.test/mcp', time: '', verdict: 'needs-attention', verdictText: 'Needs attention', findings: [], notCovered: [],
      checks: ['REST', 'MCP', 'WebSocket', 'gRPC', 'A2A'].map(name => ({ name, result: 'not-found', resultText: '', failures: 0, warnings: 0, report: { steps: [], notCovered: [], verdictText: '', target: 'x' } })) } })
    bridge.listSavedAgents.mockResolvedValue({ workspace: true, agents: [{ path: '/w/agents/a.yaml', name: 'Orders' }] })
    bridge.loadSavedAgent.mockResolvedValue({ path: '/w/agents/a.yaml', input: { address: 'https://x.test/mcp', token: '', expectMcp: true, expectA2a: false, expectRest: false, expectWebSocket: false, expectGrpc: false,
      spec: '', caFile: '', clientCertFile: '', clientKeyFile: '', protos: [], expectFile: '', timeoutSeconds: 10, headerVars: vars, agentPath: '/w/agents/a.yaml', agentName: 'Orders' } })
    for (const check of [bridge.checkMcp, bridge.checkA2a, bridge.checkRest, bridge.checkWs]) check.mockResolvedValue({ report })
    render(<InteroperabilityTab part="overview" onPart={vi.fn()} />)
    const all = within(screen.getByTestId('overview-check'))
    fireEvent.change(await all.findByRole('combobox', { name: /Saved agent/ }), { target: { value: '/w/agents/a.yaml' } })
    await vi.waitFor(() => expect(all.getByLabelText('Address')).toHaveValue('https://x.test/mcp'))
    fireEvent.click(all.getByRole('button', { name: 'Run all checks' }))
    const result = within(await screen.findByTestId('overview-result'))
    for (const [name, testId, check] of [['MCP', 'mcp-check', bridge.checkMcp], ['A2A', 'a2a-check', bridge.checkA2a], ['REST', 'rest-check', bridge.checkRest], ['WebSocket', 'ws-check', bridge.checkWs], ['gRPC', 'grpc-check', bridge.checkGrpc]] as const) {
      fireEvent.click(result.getByRole('button', { name: `Open ${name}` }))
      const page = within(screen.getByTestId(testId))
      expect(page.getByLabelText('Environment variable 1')).toHaveValue('ORDERS_TOKEN')
      fireEvent.click(page.getByRole('button', { name: 'Check' }))
      await vi.waitFor(() => expect(check).toHaveBeenLastCalledWith(expect.objectContaining({ headerVars: vars })))
    }
  })

  const twoAgents = () => {
    bridge.listSavedAgents.mockResolvedValue({ workspace: true, agents: [{ path: '/w/agents/a.yaml', name: 'Orders' }, { path: '/w/agents/b.yaml', name: 'Billing' }] })
    return { call: { protocol: 'mcp', name: 'refund', input: '{}', expect: 'success', contains: '', wrongInput: false, changesData: false, again: false, same: '', idempotencyKey: false, cancel: false } }
  }
  const pick = async (path: string) => fireEvent.change(await screen.findByRole('combobox', { name: 'Agent' }), { target: { value: path } })

  it('Invocation: a late answer about another agent is ignored', async () => {
    const { call } = twoAgents()
    let late: (v: unknown) => void = () => {}
    bridge.loadAgentCalls.mockImplementation((path: string) => path.endsWith('a.yaml') ? new Promise(resolve => { late = resolve }) : Promise.resolve({ address: 'https://billing.test', calls: [] }))
    render(<InteroperabilityTab part="invocation" />)
    await pick('/w/agents/a.yaml')
    await pick('/w/agents/b.yaml')
    await screen.findByText('https://billing.test')
    await act(async () => late({ address: 'https://orders.test', calls: [call] }))
    expect(screen.getByText('https://billing.test')).toBeInTheDocument()
    expect(screen.queryByText('refund')).not.toBeInTheDocument()
  })

  it('Invocation: unsaved calls are not dropped without asking', async () => {
    const { call } = twoAgents()
    bridge.loadAgentCalls.mockImplementation((path: string) => Promise.resolve(path.endsWith('a.yaml') ? { address: 'https://orders.test', calls: [call] } : { address: 'https://billing.test', calls: [] }))
    bridge.saveAgentCalls.mockResolvedValue({ address: 'https://orders.test', calls: [] })
    render(<InteroperabilityTab part="invocation" />)
    await pick('/w/agents/a.yaml')
    fireEvent.change(await screen.findByLabelText('Input (JSON)'), { target: { value: '{"id":2}' } })
    await pick('/w/agents/b.yaml')
    fireEvent.click(screen.getByRole('button', { name: 'Stay' }))
    expect(screen.getByLabelText('Input (JSON)')).toHaveValue('{"id":2}')
    await pick('/w/agents/b.yaml')
    fireEvent.click(screen.getByRole('button', { name: 'Save and switch' }))
    await screen.findByText('https://billing.test')
    expect(bridge.saveAgentCalls).toHaveBeenCalledWith('/w/agents/a.yaml', [expect.objectContaining({ input: '{"id":2}' })])
    // nothing was changed here, so nothing is asked
    await pick('/w/agents/a.yaml')
    await screen.findByText('https://orders.test')
    expect(screen.queryByRole('button', { name: 'Stay' })).not.toBeInTheDocument()
  })

  it('Invocation: a check that could not be made reads "Not checked", not "Passed"', async () => {
    const { call } = twoAgents()
    bridge.loadAgentCalls.mockResolvedValue({ address: 'https://orders.test', calls: [call] })
    bridge.runAgentCalls.mockResolvedValue({ calls: [], report: { ...report, protocol: 'calls', calls: [{ protocol: 'mcp', tool: 'refund', expect: 'success', status: 'not-checked', steps: [{ name: 'Calls', status: 'not-checked', detail: 'refund: no field to compare', durationMs: 0 }] }] } })
    render(<InteroperabilityTab part="invocation" />)
    await pick('/w/agents/a.yaml')
    fireEvent.click(await screen.findByRole('button', { name: 'Run calls' }))
    const first = within(screen.getByRole('region', { name: 'Call 1' }))
    expect(await first.findByText('Not checked')).toBeInTheDocument()
    expect(first.queryByText('Passed')).not.toBeInTheDocument()
  })

  it('the results pages say when something was sent to get what they show', async () => {
    bridge.checkMcp.mockResolvedValue({ report: { ...report, protocol: 'mcp', steps: [{ name: 'Call', status: 'passed', detail: 'answered', durationMs: 0 }] } })
    const { rerender } = render(<InteroperabilityTab part="mcp" />)
    const mcp = within(screen.getByTestId('mcp-check'))
    fireEvent.change(mcp.getByLabelText('Address'), { target: { value: 'https://x.test' } })
    fireEvent.change(mcp.getByLabelText('Tool'), { target: { value: 'find' } })
    fireEvent.click(mcp.getByRole('button', { name: 'Call tool' }))
    await mcp.findByTestId('mcp-result')
    rerender(<InteroperabilityTab part="discovery" />)
    expect(screen.queryByText(/No tool was run/)).not.toBeInTheDocument()
    expect(screen.getAllByText(/include a call or a message you sent/)[0]).toBeInTheDocument()
  })
})
