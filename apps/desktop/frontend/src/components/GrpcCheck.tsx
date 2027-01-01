import { useEffect, useRef, useState } from 'react'
import { HelpCircle, Plus, X } from 'lucide-react'
import { Checking, Chosen, InteropResult, TokenField } from './InteropParts'
import type { OpenWith } from './OverviewCheck'
import type { Again } from './DiscoveryPage'
import { withToken } from '@/lib/interopStyles'
import { TryServers } from './TryServers'
import { HeaderVariables } from './SavedAgents'
import { SANDBOX_NOTE, SANDBOX_TOKEN } from '@/lib/sandbox'
import { cardCls as card, fieldCls as text, mutedCls as muted, smallButtonCls as button, argFlags } from '@/lib/interopStyles'
import { cancelGrpc, checkGrpc, exportGrpcReport, pickGrpcFiles, saveContentToFile } from '@/lib/bridge'
import type { GrpcFileKind, GrpcInput, GrpcMetadataIO, InteropReport } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { primaryButtonCls, sectionCaptionCls } from '@/lib/styles'

const EMPTY: GrpcInput = {
  address: '', plaintext: false, caFile: '', clientCertFile: '', clientKeyFile: '', timeoutSeconds: 10,
  protos: [], importPaths: [], descriptorSet: '', method: '', data: '', showReply: false, metadata: [], headerVars: [],
}

// A public server made for trying gRPC clients (grpcbin). Someone else runs it, so filling it in
// empties the form first: no token or file of the user's goes there by accident.
const EXAMPLE_ADDRESS = 'grpcb.in:443'
const EXAMPLES = [
  { label: 'Fill in a call that works', method: 'grpcbin.GRPCBin/DummyUnary', data: '{"f_string": "hello"}', expect: 'the reply holds "hello"' },
  { label: 'Fill in a call that fails', method: 'grpcbin.GRPCBin/SpecificError', data: '{"code": 16, "reason": "test"}', expect: 'it fails with UNAUTHENTICATED: test' },
]

// Test agents of the sandbox, without TLS.
const SANDBOX = [
  { name: 'Test agent (echo, your computer)', address: '127.0.0.1:50051', about: 'An echo agent with reflection.', expect: 'the reply holds "hello"' },
  { name: 'Test agent (asks for a token, your computer)', address: '127.0.0.1:50060', about: 'Refuses a caller without its token, for the list of services too.', expect: 'the public test token is filled in as metadata', token: SANDBOX_TOKEN },
]
const ECHO = 'sandbox.echo.v1.EchoAgent/Echo'

export function GrpcCheck({ start, onReport }: { start?: OpenWith; onReport?: (report: InteropReport, again: Again) => void }) {
  const [input, setInput] = useState<GrpcInput>(EMPTY)
  const [report, setReport] = useState<InteropReport | null>(null)
  const [error, setError] = useState('')
  const [running, setRunning] = useState(false)
  const [help, setHelp] = useState(false)
  const [token, setToken] = useState('')

  const resultRef = useRef<HTMLDivElement>(null)
  const methodRef = useRef<HTMLInputElement>(null)
  // the form is taller than the window: without this a finished check looks like nothing happened
  useEffect(() => {
    if (report) resultRef.current?.scrollIntoView?.({ block: 'start' })
  }, [report])

  useEffect(() => {
    if (!start) return
    setInput({ ...EMPTY, address: start.grpcAddress, plaintext: start.plaintext, caFile: start.caFile, clientCertFile: start.clientCertFile, clientKeyFile: start.clientKeyFile,
      protos: start.protos, timeoutSeconds: start.timeoutSeconds, metadata: [], headerVars: start.headerVars })
    setToken(start.token)
    setReport(null)
    setError('')
  }, [start])

  const set = (change: Partial<GrpcInput>) => setInput(prev => ({ ...prev, ...change }))

  function fillExample(method: string, data: string) {
    setInput({ ...EMPTY, address: EXAMPLE_ADDRESS, method, data, showReply: true })
    setToken('')
    setReport(null)
    setError('')
  }

  async function run(call: boolean) {
    setError('')
    setReport(null)
    setRunning(true)
    const filled = { ...input, metadata: withToken(input.metadata, token, 'authorization') }
    try {
      // a method is sent only by its own button
      const quiet = { ...filled, method: '', data: '', showReply: false }
      const out = await checkGrpc(call ? filled : quiet)
      if (out.error) setError(out.error)
      else if (out.report) {
        setReport(out.report)
        const again = async () => {
          const next = await checkGrpc(quiet)
          if (next.report) setReport(next.report)
          return next
        }
        onReport?.(out.report, { run: again, cancel: cancelGrpc })
      }
    } catch (e) {
      setError(String(e))
    } finally {
      setRunning(false)
    }
  }

  async function choose(kind: GrpcFileKind, apply: (paths: string[]) => void) {
    try {
      const res = await pickGrpcFiles(kind)
      if (res.error) setError(res.error)
      else if (res.paths.length > 0) apply(res.paths)
    } catch (e) {
      setError(String(e))
    }
  }

  async function download(format: 'markdown' | 'json') {
    try {
      const res = await exportGrpcReport(format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, format === 'json' ? 'grpc-check.json' : 'grpc-check.md')
    } catch (e) {
      setError(String(e))
    }
  }

  const oneFile = (key: 'caFile' | 'clientCertFile' | 'clientKeyFile' | 'descriptorSet', label: string, kind: GrpcFileKind) => (
    <div className="flex flex-wrap items-center gap-2">
      <span className="w-40">{label}</span>
      <button type="button" className={button} aria-label={`Browse for ${label}`} onClick={() => void choose(kind, paths => set({ [key]: paths[0] }))}>Browse…</button>
      {input[key] && <Chosen path={input[key]} onRemove={() => set({ [key]: '' })} />}
    </div>
  )

  const manyFiles = (key: 'protos' | 'importPaths', label: string, kind: GrpcFileKind) => (
    <div className="flex flex-wrap items-center gap-2">
      <span className="w-40">{label}</span>
      <button type="button" className={button} aria-label={`Browse for ${label}`} onClick={() => void choose(kind, paths => set({ [key]: [...new Set([...input[key], ...paths])] }))}>Browse…</button>
      {input[key].map(path => <Chosen key={path} path={path} onRemove={() => set({ [key]: input[key].filter(p => p !== path) })} />)}
    </div>
  )

  const setMetadata = (index: number, change: Partial<GrpcMetadataIO>) =>
    set({ metadata: input.metadata.map((m, i) => (i === index ? { ...m, ...change } : m)) })

  const ready = !!input.address.trim() && !running

  return (
    <div data-testid="grpc-check" className="flex flex-col gap-4">
      <button type="button" aria-expanded={help} aria-controls="grpc-help" className={cn(button, 'w-fit flex items-center gap-1.5')} onClick={() => setHelp(h => !h)}>
        <HelpCircle size={13} aria-hidden /> Try it on a test server
      </button>
      {help && (
        <TryServers
          id="grpc-help"
          title="Try it on a test server"
          busy={running}
          servers={[{
            name: `grpcbin (${EXAMPLE_ADDRESS})`,
            about: 'A public server made for trying gRPC.',
            check: `clrsig grpc ${EXAMPLE_ADDRESS}`,
            examples: EXAMPLES.map(x => ({
              label: x.label,
              expect: `${x.method.split('/')[1]}: ${x.expect}`,
              command: `clrsig grpc ${EXAMPLE_ADDRESS} --call ${x.method}${argFlags(x.data)} --show-reply`,
              fill: () => fillExample(x.method, x.data),
            })),
          }, ...SANDBOX.map(a => ({
            name: a.name,
            about: a.about,
            note: SANDBOX_NOTE,
            examples: [{
              label: 'Fill in this agent',
              expect: a.expect,
              command: `clrsig grpc ${a.address} --plaintext${a.token ? ` --metadata "authorization=${a.token}"` : ''} --call ${ECHO} --arg text=hello --show-reply`,
              fill: () => {
                setInput({ ...EMPTY, address: a.address, plaintext: true, method: ECHO, data: '{"text": "hello"}', showReply: true, metadata: [] })
                setToken(a.token ?? '')
                setReport(null)
                setError('')
              },
            }],
          }))]}
        >
          <li>Press <strong>Check</strong>: it should answer as gRPC and list its services.</li>
          <li>Press <strong>Call method</strong> to run the call.</li>
        </TryServers>
      )}

      <form className="flex flex-col gap-4" onSubmit={e => { e.preventDefault(); if (ready) void run(false) }}>
        <section aria-label="Target" className={card}>
          <h2 className={sectionCaptionCls}>Target</h2>
          <div className="flex flex-wrap items-center gap-3">
            <label className="flex items-center gap-2">Address
              <input className={cn(text, 'w-72 font-mono')} value={input.address} onChange={e => set({ address: e.target.value })} placeholder="localhost:50051" />
            </label>
            <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.plaintext} onChange={e => set({ plaintext: e.target.checked })} /> No TLS (plaintext)</label>
            <label className="flex items-center gap-2">Wait at each step (seconds)
              <input type="number" min={1} max={600} className={cn(text, 'w-20')} value={input.timeoutSeconds} onChange={e => set({ timeoutSeconds: Number(e.target.value) })} />
            </label>
          </div>
          {!input.plaintext && (
            <details>
              <summary className="cursor-pointer w-fit">Certificates (your own CA, mutual TLS)</summary>
              <div className="mt-2 flex flex-col gap-2">
                {oneFile('caFile', 'CA certificate', 'pem')}
                {oneFile('clientCertFile', 'Client certificate', 'pem')}
                {oneFile('clientKeyFile', 'Client key', 'pem')}
              </div>
            </details>
          )}
          <TokenField value={token} onChange={setToken} />
          <details>
            <summary className="cursor-pointer w-fit">Other metadata</summary>
            <div className="mt-2 flex flex-col gap-2">
              <p className={muted}>Sent to the server’s reflection and with a call. It is not saved and not written into a report.</p>
              {input.metadata.map((m, i) => (
                <div key={i} className="flex flex-wrap gap-2">
                  <input aria-label={`Metadata name ${i + 1}`} className={cn(text, 'w-48 font-mono')} placeholder="authorization" value={m.name} onChange={e => setMetadata(i, { name: e.target.value })} />
                  <input aria-label={`Metadata value ${i + 1}`} type="password" autoComplete="off" className={cn(text, 'w-72 font-mono')} value={m.value} onChange={e => setMetadata(i, { value: e.target.value })} />
                  <button type="button" aria-label={`Remove metadata ${i + 1}`} className={button} onClick={() => set({ metadata: input.metadata.filter((_, k) => k !== i) })}><X size={12} aria-hidden /></button>
                </div>
              ))}
              <button type="button" className={cn(button, 'w-fit flex items-center gap-1.5')} onClick={() => set({ metadata: [...input.metadata, { name: '', value: '' }] })}><Plus size={12} aria-hidden /> Add metadata</button>
            </div>
          </details>
          <HeaderVariables headers={input.headerVars} onChange={headerVars => set({ headerVars })} />
        </section>

        <section aria-label="Contract" className={card}>
          <h2 className={sectionCaptionCls}>Contract (optional)</h2>
          <p className={muted}>With files, the server is compared with them. Without, the server’s own description is used when it gives one.</p>
          {manyFiles('protos', '.proto files', 'proto')}
          {input.protos.length > 0 && manyFiles('importPaths', 'Import folders', 'folder')}
          {oneFile('descriptorSet', 'Or a descriptor set', 'descriptor')}
        </section>

        <div className="flex gap-2">
          <button type="submit" className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')} disabled={!ready}>Check</button>
          {running && <button type="button" className={button} onClick={() => void cancelGrpc()}>Cancel</button>}
          {running && <Checking kind="grpc" />}
        </div>

        <section aria-label="Call a method" className={card}>
          <h2 className={sectionCaptionCls}>Call a method (optional)</h2>
          <p className={muted}>Nothing is called until you press Call method. A method’s name does not say whether it changes data.</p>
          <label className="flex flex-wrap items-center gap-2"><span className="w-40">Method</span>
            <input ref={methodRef} className={cn(text, 'w-96 max-w-full font-mono')} placeholder="package.Service/Method" value={input.method} onChange={e => set({ method: e.target.value })} />
          </label>
          <label className="flex flex-col gap-1">Request (JSON)
            <textarea rows={4} className={cn(text, 'font-mono')} placeholder="{}" value={input.data} onChange={e => set({ data: e.target.value })} />
          </label>
          <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.showReply} onChange={e => set({ showReply: e.target.checked })} /> Show the reply (likely secrets are masked; it may hold personal data)</label>
          <button type="button" className={cn(button, 'w-fit')} disabled={!ready || !input.method.trim()} onClick={() => void run(true)}>Call method</button>
        </section>
      </form>

      {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
      {report && (
        <div ref={resultRef}>
          <InteropResult testId="grpc" report={report} onDownload={f => void download(f)}>
            {report.contract && <Services contract={report.contract} onUse={method => { set({ method }); methodRef.current?.focus() }} />}
          </InteropResult>
        </div>
      )}
    </div>
  )
}

function Services({ contract, onUse }: { contract: NonNullable<InteropReport['contract']>; onUse: (method: string) => void }) {
  return (
    <section aria-label="Services" className={card}>
      <h2 className="font-medium">Services, from {contract.source}</h2>
      {contract.services.map(s => (
        <div key={s.name} className="flex flex-col gap-1">
          <span className="font-mono break-all">{s.name}</span>
          <ul className="pl-4 flex flex-col gap-1">
            {s.methods.map(m => (
              <li key={m.name} className="flex flex-wrap items-center gap-2">
                <span className="font-mono break-all">{m.name}({m.clientStreams && 'stream '}{m.request}) returns {m.serverStreams && 'stream '}{m.response}</span>
                {m.clientStreams || m.serverStreams
                  ? <span className={muted}>streaming: cannot be called yet</span>
                  : <button type="button" className={button} aria-label={`Use ${s.name}/${m.name}`} onClick={() => onUse(`${s.name}/${m.name}`)}>Use</button>}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </section>
  )
}
