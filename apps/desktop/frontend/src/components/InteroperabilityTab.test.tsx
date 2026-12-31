import { render, screen, fireEvent, within } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { InteroperabilityTab } from './InteroperabilityTab'
import { InteroperabilitySidebarPanel } from './InteroperabilitySidebarPanel'

const bridge = vi.hoisted(() => ({
  getConformContext: vi.fn(), getAgentReadiness: vi.fn(), exportAgentReadiness: vi.fn(), pickSpecFile: vi.fn(), saveContentToFile: vi.fn(),
  checkGrpc: vi.fn(), cancelGrpc: vi.fn(), pickGrpcFiles: vi.fn(), exportGrpcReport: vi.fn(),
}))
vi.mock('@/lib/bridge', () => bridge)

const report = {
  schemaVersion: 1, target: 'localhost:50051', protocol: 'grpc', encrypted: false, verdict: 'answers-grpc',
  verdictText: 'answers as gRPC (compared with the contract from files)',
  steps: [
    { name: 'gRPC', status: 'passed', detail: 'answered', durationMs: 1 },
    { name: 'Server vs contract', status: 'failed', detail: 'method a.S.Gone is not on the server', checkId: 'CS-GRPC-011', why: 'A client gets UNIMPLEMENTED.', fix: 'Deploy it.', durationMs: 0 },
  ],
  contract: { source: 'files', compared: true, services: [{ name: 'a.S', methods: [{ name: 'Do', request: 'a.M', response: 'a.M' }, { name: 'Watch', request: 'a.M', response: 'a.M', serverStreams: true }] }] },
  notCovered: ['calling a method', 'authentication'],
}

const type = (label: string | RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } })

describe('InteroperabilityTab', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    bridge.getConformContext.mockResolvedValue({ specs: [] })
    bridge.checkGrpc.mockResolvedValue({ report })
    bridge.pickGrpcFiles.mockResolvedValue({ paths: ['/x/a.proto'] })
    bridge.exportGrpcReport.mockResolvedValue({ content: '# report' })
  })

  it('shows the screen the sidebar picked, keeps what was typed, and sends nothing until asked', () => {
    const { rerender } = render(<InteroperabilityTab part="grpc" />)
    expect(screen.getByRole('button', { name: 'Check' })).toBeDisabled()
    type('Address', 'h:1')
    rerender(<InteroperabilityTab part="readiness" />)
    expect(screen.getByTestId('agent-readiness-page')).toBeVisible()
    rerender(<InteroperabilityTab part="grpc" />)
    expect(screen.getByLabelText('Address')).toHaveValue('h:1')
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
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByTestId('grpc-result')
    expect(bridge.checkGrpc).toHaveBeenLastCalledWith(expect.objectContaining({ address: 'localhost:50051', method: '', data: '' }))
    fireEvent.click(screen.getByRole('button', { name: 'Call method' }))
    await screen.findByTestId('grpc-result')
    expect(bridge.checkGrpc).toHaveBeenLastCalledWith(expect.objectContaining({ method: 'a.S/Do', data: '{"text":"x"}' }))
  })

  it('shows the verdict, the steps with how to fix, and the methods to choose', async () => {
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'localhost:50051')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByTestId('grpc-verdict')).toHaveTextContent('Answers as gRPC (compared with the contract from files)')
    const result = screen.getByTestId('grpc-result')
    expect(result).toHaveTextContent('CS-GRPC-011')
    expect(result).toHaveTextContent('Fix: Deploy it.')
    expect(result).toHaveTextContent('Watch(a.M) returns stream a.M')
    expect(result).toHaveTextContent('Not covered: calling a method; authentication.')
    expect(within(result).queryByRole('button', { name: 'Use a.S/Watch' })).toBeNull()
    fireEvent.click(within(result).getByRole('button', { name: 'Use a.S/Do' }))
    expect(screen.getByLabelText('Method')).toHaveValue('a.S/Do')
    fireEvent.click(within(result).getByRole('button', { name: 'Download Markdown' }))
    await vi.waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('# report', 'grpc-check.md'))
  })

  it('takes the contract from chosen files and hides the metadata value', async () => {
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'h:1')
    fireEvent.click(screen.getByRole('button', { name: 'Browse for .proto files' }))
    expect(await screen.findByText('a.proto')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /Add metadata/ }))
    type('Metadata name 1', 'authorization')
    type('Metadata value 1', 'Bearer x')
    expect(screen.getByLabelText('Metadata value 1')).toHaveAttribute('type', 'password')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByTestId('grpc-result')
    expect(bridge.checkGrpc).toHaveBeenLastCalledWith(expect.objectContaining({ protos: ['/x/a.proto'], metadata: [{ name: 'authorization', value: 'Bearer x' }] }))
  })

  it('fills in the public test server, sends nothing and drops what was typed', () => {
    render(<InteroperabilityTab part="grpc" />)
    fireEvent.click(screen.getByRole('button', { name: /Add metadata/ }))
    type('Metadata name 1', 'authorization')
    type('Metadata value 1', 'Bearer mine')
    fireEvent.click(screen.getByRole('button', { name: 'Try it on a public test server' }))
    expect(screen.getByText('clrsig grpc grpcb.in:443')).toBeInTheDocument()
    expect(screen.getByText(`clrsig grpc grpcb.in:443 --call grpcbin.GRPCBin/DummyUnary --data '{"f_string": "hello"}' --show-reply`)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Fill in a call that works' }))
    expect(screen.getByLabelText('Address')).toHaveValue('grpcb.in:443')
    expect(screen.getByLabelText('Method')).toHaveValue('grpcbin.GRPCBin/DummyUnary')
    expect(screen.queryByLabelText('Metadata value 1')).toBeNull()
    expect(bridge.checkGrpc).not.toHaveBeenCalled()
  })

  it('says what went wrong', async () => {
    bridge.checkGrpc.mockResolvedValue({ error: 'give host:port' })
    render(<InteroperabilityTab part="grpc" />)
    type('Address', 'nonsense')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('give host:port')
  })
})
