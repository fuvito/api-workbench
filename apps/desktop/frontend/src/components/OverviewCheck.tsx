import { useEffect, useRef, useState } from 'react'
import { Download, HelpCircle, Loader2 } from 'lucide-react'
import { Verdict } from '@/components/Verdict'
import { Chosen, InteropResult } from './InteropParts'
import { cancelOverview, checkOverview, exportOverviewReport, pickOverviewFiles, pickSpecFile, saveContentToFile } from '@/lib/bridge'
import type { InteropReport, OverviewCheck as Check, OverviewInput, OverviewReport } from '@/lib/bridge'
import type { InteropPart } from './InteroperabilitySidebarPanel'
import { OverviewMatrix } from './OverviewMatrix'
import { SavedAgentPicker, HeaderVariables, Changes } from './SavedAgents'
import { TryServers } from './TryServers'
import { SANDBOX_NOTE } from '@/lib/sandbox'
import type { Again } from './DiscoveryPage'
import { cn } from '@/lib/utils'
import { primaryButtonCls, sectionCaptionCls } from '@/lib/styles'
import { cardCls, fieldCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'

const EMPTY: OverviewInput = {
  address: '', token: '', expectMcp: false, expectGrpc: false, expectA2a: false, expectRest: false, expectWebSocket: false, spec: '',
  caFile: '', clientCertFile: '', clientKeyFile: '', protos: [], expectFile: '', timeoutSeconds: 10,
  headerVars: [], agentPath: '', agentName: '',
}

// Public demo servers. Others run them, so filling one in empties the form first: no token or file
// of the user's goes there by accident.
const SERVERS: { name: string; about: string; note?: string; address: string; expectMcp?: boolean; expectA2a?: boolean; expectGrpc?: boolean; expectRest?: boolean; expectWebSocket?: boolean; expect: string }[] = [
  {
    name: 'mockmcp demo (MCP)', about: 'A made-up shop on mockmcp.com that speaks the newest MCP.',
    address: 'https://app.mockmcp.com/servers/fpFnWsRviXla/mcp', expectMcp: true, expectGrpc: false,
    expect: 'MCP answers; gRPC is Not found, which does not count',
  },
  {
    name: 'Proceptio demo (older MCP)', about: 'A fictional distributor on proceptio.com that speaks the older form of MCP.',
    address: 'https://proceptio.com/api/demo/mcp', expectMcp: true, expectGrpc: false,
    expect: 'MCP answers with a warning or two',
  },
  {
    name: 'grpcbin (gRPC)', about: 'A public server made for trying gRPC.',
    address: 'grpcb.in:443', expectMcp: false, expectGrpc: true,
    expect: 'gRPC answers; MCP is not tried, because it needs a web address',
  },
  {
    name: 'Test agent (MCP, your computer)', about: 'A sandbox agent that speaks the newest MCP.', note: SANDBOX_NOTE,
    address: 'http://127.0.0.1:50070/mcp', expectMcp: true,
    expect: 'MCP answers',
  },
  {
    name: 'Test agent (A2A, your computer)', about: 'A sandbox agent that speaks A2A 1.0.', note: SANDBOX_NOTE,
    address: 'http://127.0.0.1:50080', expectA2a: true,
    expect: 'A2A answers',
  },
  {
    name: 'Test agent (gRPC, your computer)', about: 'A sandbox echo agent without TLS.', note: SANDBOX_NOTE,
    address: 'http://127.0.0.1:50051', expectGrpc: true,
    expect: 'gRPC answers',
  },
  {
    name: 'Test agent (REST, your computer)', about: 'A sandbox agent with a JSON API and a spec.', note: SANDBOX_NOTE,
    address: 'http://127.0.0.1:50090', expectRest: true,
    expect: 'REST answers',
  },
  {
    name: 'Test agent (WebSocket, your computer)', about: 'A sandbox agent that echoes over WebSocket.', note: SANDBOX_NOTE,
    address: 'ws://127.0.0.1:50095', expectWebSocket: true,
    expect: 'WebSocket answers',
  },
]

const TONE = { problems: 'bad', 'could-not-check': 'warn', 'needs-attention': 'warn', 'no-problem-found': 'good' } as const

const PART: Record<string, InteropPart> = { REST: 'rest', WebSocket: 'ws', MCP: 'mcp', A2A: 'a2a', gRPC: 'grpc', 'Agent readiness': 'readiness' }

/** What another screen is given to start with: what was typed here, and the address as that screen writes it */
export type OpenWith = OverviewInput & { grpcAddress: string; plaintext: boolean }

const plain = ['http:', 'ws:']

function openWith(input: OverviewInput): OpenWith {
  const url = /^(https?|wss?):\/\//i.test(input.address.trim()) ? new URL(input.address.trim()) : null
  return {
    ...input,
    address: input.address.trim(),
    grpcAddress: url ? `${url.hostname}:${url.port || (plain.includes(url.protocol) ? '80' : '443')}` : input.address.trim(),
    plaintext: !!url && plain.includes(url.protocol),
  }
}

type Props = { onOpen: (part: InteropPart, with_: OpenWith) => void; workspacePath?: string; onReport?: (report: OverviewReport, again: Again) => void; calls?: InteropReport }

export function OverviewCheck({ onOpen, onReport, workspacePath, calls }: Props) {
  const [input, setInput] = useState<OverviewInput>(EMPTY)
  // what the report on screen was made from, so that Open does not take later edits
  const [sent, setSent] = useState<OverviewInput>(EMPTY)
  const [report, setReport] = useState<OverviewReport | null>(null)
  const [error, setError] = useState('')
  const [running, setRunning] = useState(false)
  const [help, setHelp] = useState(false)
  // the last run was of a saved agent, so what it found can be recorded
  const [saved, setSaved] = useState(false)
  const resultRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (report) resultRef.current?.scrollIntoView?.({ block: 'start' })
  }, [report])

  const set = (change: Partial<OverviewInput>) => setInput(prev => ({ ...prev, ...change }))
  const isUrl = input.address.includes('://')

  async function run() {
    setError('')
    setReport(null)
    setSaved(false)
    setRunning(true)
    const asked = { ...input, expectMcp: isUrl && input.expectMcp, expectA2a: isUrl && input.expectA2a, expectRest: isUrl && input.expectRest, expectWebSocket: isUrl && input.expectWebSocket }
    try {
      const out = await checkOverview(asked)
      if (out.error) setError(out.error)
      else if (out.report) {
        setSent(asked)
        setReport(out.report)
        const again = async () => {
          const next = await checkOverview(asked)
          // what this page shows, downloads and saves as a baseline is then the new run
          if (next.report) { setReport(next.report); setSaved(!!next.saved) }
          return next
        }
        onReport?.(out.report, { run: again, cancel: cancelOverview })
        setSaved(!!out.saved)
      }
    } catch (e) {
      setError(String(e))
    } finally {
      setRunning(false)
    }
  }

  async function choose(kind: 'proto' | 'toollist' | 'pem', apply: (paths: string[]) => void) {
    try {
      const res = await pickOverviewFiles(kind)
      if (res.error) setError(res.error)
      else if (res.paths.length > 0) apply(res.paths)
    } catch (e) {
      setError(String(e))
    }
  }

  async function chooseSpec() {
    try {
      const file = await pickSpecFile()
      if (file.error) setError(file.error)
      else if (file.path) set({ spec: file.path })
    } catch (e) {
      setError(String(e))
    }
  }

  async function download(format: 'markdown' | 'json') {
    try {
      const res = await exportOverviewReport(format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, format === 'json' ? 'agent-interoperability.json' : 'agent-interoperability.md')
    } catch (e) {
      setError(String(e))
    }
  }

  const file = (key: 'caFile' | 'clientCertFile' | 'clientKeyFile' | 'expectFile', label: string, kind: 'toollist' | 'pem') => (
    <div className="flex flex-wrap items-center gap-2">
      <span className="w-40">{label}</span>
      <button type="button" className={smallButtonCls} aria-label={`Browse for ${label}`} onClick={() => void choose(kind, paths => set({ [key]: paths[0] }))}>Browse…</button>
      {input[key] && <Chosen path={input[key]} onRemove={() => set({ [key]: '' })} />}
    </div>
  )

  const ready = !!input.address.trim() && !running

  return (
    <div data-testid="overview-check" className="flex flex-col gap-4">
      <button type="button" aria-expanded={help} aria-controls="overview-help" className={cn(smallButtonCls, 'w-fit flex items-center gap-1.5')} onClick={() => setHelp(h => !h)}>
        <HelpCircle size={13} aria-hidden /> Try it on a test agent
      </button>
      {help && (
        <TryServers
          id="overview-help"
          title="Try it on a test agent"
          busy={running}
          servers={SERVERS.map(s => ({
            name: s.name,
            about: s.about,
            note: s.note,
            examples: [{
              label: 'Fill in this agent',
              expect: s.expect,
              command: `clrsig interop ${s.address} --expect-protocol ${s.expectRest ? 'rest' : s.expectMcp ? 'mcp' : s.expectWebSocket ? 'websocket' : s.expectA2a ? 'a2a' : 'grpc'}`,
              fill: () => {
                setInput({ ...EMPTY, address: s.address, expectMcp: !!s.expectMcp, expectA2a: !!s.expectA2a, expectGrpc: !!s.expectGrpc, expectRest: !!s.expectRest, expectWebSocket: !!s.expectWebSocket })
                setReport(null)
                setError('')
              },
            }],
          }))}
        >
          <li>Press <strong>Run all checks</strong>: the verdict and the table appear below.</li>
          <li>Press <strong>Open</strong> under a protocol to call a tool or method there.</li>
        </TryServers>
      )}

      <SavedAgentPicker
        input={input}
        workspacePath={workspacePath}
        busy={running}
        onLoad={loaded => { setInput(loaded); setReport(null); setError('') }}
        onNew={() => { setInput(EMPTY); setReport(null); setError('') }}
        onError={setError}
      />

      <form className="flex flex-col gap-4" onSubmit={e => { e.preventDefault(); if (ready) void run() }}>
        <section aria-label="Agent" className={cardCls}>
          <h2 className={sectionCaptionCls}>The agent</h2>
          <label className="flex flex-wrap items-center gap-2"><span className="w-40">Address</span>
            <input className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={input.address} onChange={e => set({ address: e.target.value })} placeholder="https://example.com/mcp or host:port" />
          </label>
          <label className="flex flex-wrap items-center gap-2"><span className="w-40">Token (optional)</span>
            <input type="password" autoComplete="off" className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={input.token} onChange={e => set({ token: e.target.value })} />
          </label>
          <p className={mutedCls}>Sent as a Bearer token to this address only. Not saved and not written into a report.</p>
          <fieldset className="flex flex-wrap items-center gap-3">
            <legend className="sr-only">Expected protocols</legend>
            <span className="w-40">Must answer (optional)</span>
            <label className="flex items-center gap-1.5"><input type="checkbox" disabled={!isUrl} checked={isUrl && input.expectRest} onChange={e => set({ expectRest: e.target.checked })} /> REST</label>
            <label className="flex items-center gap-1.5"><input type="checkbox" disabled={!isUrl} checked={isUrl && input.expectMcp} onChange={e => set({ expectMcp: e.target.checked })} /> MCP</label>
            <label className="flex items-center gap-1.5"><input type="checkbox" disabled={!isUrl} checked={isUrl && input.expectWebSocket} onChange={e => set({ expectWebSocket: e.target.checked })} /> WebSocket</label>
            <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.expectGrpc} onChange={e => set({ expectGrpc: e.target.checked })} /> gRPC</label>
            <label className="flex items-center gap-1.5"><input type="checkbox" disabled={!isUrl} checked={isUrl && input.expectA2a} onChange={e => set({ expectA2a: e.target.checked })} /> A2A</label>
          </fieldset>
          <div className="flex flex-wrap items-center gap-2">
            <label className="flex flex-wrap items-center gap-2"><span className="w-40">OpenAPI spec (optional)</span>
              <input className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={input.spec} onChange={e => set({ spec: e.target.value })} placeholder="address or file, for Agent readiness" />
            </label>
            <button type="button" className={smallButtonCls} onClick={() => void chooseSpec()}>Choose file…</button>
          </div>
          <HeaderVariables headers={input.headerVars} onChange={headerVars => set({ headerVars })} />
          <details>
            <summary className="cursor-pointer w-fit">More options</summary>
            <div className="mt-2 flex flex-col gap-2">
              {file('caFile', 'CA certificate', 'pem')}
              {file('clientCertFile', 'Client certificate', 'pem')}
              {file('clientKeyFile', 'Client key', 'pem')}
              <div className="flex flex-wrap items-center gap-2">
                <span className="w-40">.proto files</span>
                <button type="button" className={smallButtonCls} aria-label="Browse for .proto files" onClick={() => void choose('proto', paths => set({ protos: [...new Set([...input.protos, ...paths])] }))}>Browse…</button>
                {input.protos.map(p => <Chosen key={p} path={p} onRemove={() => set({ protos: input.protos.filter(x => x !== p) })} />)}
              </div>
              {file('expectFile', 'Saved tool list', 'toollist')}
              <label className="flex items-center gap-2"><span className="w-40">Wait at each step (seconds)</span>
                <input type="number" min={1} max={600} className={cn(fieldCls, 'w-20')} value={input.timeoutSeconds} onChange={e => set({ timeoutSeconds: Number(e.target.value) })} />
              </label>
            </div>
          </details>
        </section>

        <div className="flex gap-2 items-center">
          <button type="submit" className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')} disabled={!ready}>Run all checks</button>
          {running && <button type="button" className={smallButtonCls} onClick={() => void cancelOverview()}>Cancel</button>}
          {running ? <p className={cn('flex items-center gap-2', mutedCls)}><Loader2 size={13} className="animate-spin" aria-hidden /> Checking…</p>
            : <p className={mutedCls}>No tool and no method is called.</p>}
        </div>
      </form>

      {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
      {report && (
        <div ref={resultRef} className="flex flex-col gap-4">
          <section data-testid="overview-result" aria-label="Summary" className="flex flex-col gap-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <Verdict testId="overview-verdict" tone={TONE[report.verdict]} detail={<span className="font-mono break-all">{report.target}</span>}>{report.verdictText}</Verdict>
              <div className="flex flex-wrap gap-2 shrink-0">
                {([['markdown', 'Download Markdown'], ['json', 'Download JSON']] as const).map(([format, label]) => (
                  <button key={format} type="button" onClick={() => void download(format)} className={cn(smallButtonCls, 'flex items-center gap-1.5 whitespace-nowrap')}><Download size={12} aria-hidden /> {label}</button>
                ))}
              </div>
            </div>
            <Changes report={report} canRecord={saved} onError={setError} />
            <OverviewMatrix calls={calls} target={report.target} checks={report.checks} onOpen={name => onOpen(PART[name], openWith(sent))} />
            {report.findings.length > 0 && (
              <ul aria-label="Findings" className={cardCls}>
                {report.findings.map((f, i) => (
                  <li key={i} className="flex flex-col gap-0.5">
                    <span className="break-words"><span className={cn('font-medium', f.status === 'failed' ? 'text-red-400' : 'text-amber-400')}>{f.status === 'failed' ? 'Failed' : 'Warning'}</span> {f.check}: {f.detail} <span className={cn('font-mono', mutedCls)}>{f.checkId}</span></span>
                    {f.fix && <span className={mutedCls}>Fix: {f.fix}</span>}
                  </li>
                ))}
              </ul>
            )}
            <p className={mutedCls}>Not covered: {report.notCovered.join('; ')}.</p>
          </section>
          {report.checks.map(c => <FullReport key={c.name} check={c} />)}
        </div>
      )}
    </div>
  )
}

function FullReport({ check }: { check: Check }) {
  return (
    <details>
      <summary className="cursor-pointer w-fit font-medium">{check.name}: full report</summary>
      <div className="mt-3 flex flex-col gap-4">
        {check.report && <InteropResult testId={`overview-${check.name}`} report={check.report} />}
        {check.readiness && (
          <ul className={cardCls}>
            {check.readiness.findings.length === 0 && <li>No findings. A spec shows how well an API is described, not that the server is correct.</li>}
            {check.readiness.findings.map((f, i) => (
              <li key={i} className="break-words">{f.severity}: {f.title} <span className="font-mono">{f.operation}</span> <span className={cn('font-mono', mutedCls)}>{f.id}</span></li>
            ))}
          </ul>
        )}
      </div>
    </details>
  )
}
