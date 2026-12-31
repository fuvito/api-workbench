import { useEffect, useRef, useState } from 'react'
import { Download, HelpCircle, Loader2, Plus, X } from 'lucide-react'
import { Verdict } from '@/components/Verdict'
import { cancelGrpc, checkGrpc, exportGrpcReport, pickGrpcFiles, saveContentToFile } from '@/lib/bridge'
import type { GrpcFileKind, GrpcInput, GrpcMetadataIO, InteropReport, InteropStatus } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { buttonCls, inputCls, primaryButtonCls, sectionCaptionCls } from '@/lib/styles'

const EMPTY: GrpcInput = {
  address: '', plaintext: false, caFile: '', clientCertFile: '', clientKeyFile: '', timeoutSeconds: 10,
  protos: [], importPaths: [], descriptorSet: '', method: '', data: '', showReply: false, metadata: [],
}

// A public server made for trying gRPC clients (grpcbin). Someone else runs it, so filling it in
// empties the form first: no token or file of the user's goes there by accident.
const EXAMPLE_ADDRESS = 'grpcb.in:443'
const EXAMPLES = [
  { label: 'Fill in a call that works', method: 'grpcbin.GRPCBin/DummyUnary', data: '{"f_string": "hello"}', expect: 'the reply holds "hello"' },
  { label: 'Fill in a call that fails', method: 'grpcbin.GRPCBin/SpecificError', data: '{"code": 16, "reason": "test"}', expect: 'it fails with UNAUTHENTICATED: test' },
]

const text = cn(inputCls, 'px-2.5 py-1.5')
const button = cn(buttonCls, 'px-2.5 py-1.5')
const card = 'rounded bg-[var(--color-section)] px-4 py-3 flex flex-col gap-3'
const muted = 'text-[var(--color-muted-foreground)]'

const STATUS: Record<InteropStatus, { word: string; color: string }> = {
  passed: { word: 'Passed', color: 'text-emerald-400' },
  failed: { word: 'Failed', color: 'text-red-400' },
  warning: { word: 'Warning', color: 'text-amber-400' },
  'not-checked': { word: 'Not checked', color: muted },
  'not-applicable': { word: 'Does not apply', color: muted },
}

const fileName = (path: string) => path.split(/[\\/]/).pop() ?? path

export function GrpcCheck() {
  const [input, setInput] = useState<GrpcInput>(EMPTY)
  const [report, setReport] = useState<InteropReport | null>(null)
  const [error, setError] = useState('')
  const [running, setRunning] = useState(false)
  const [help, setHelp] = useState(false)

  const resultRef = useRef<HTMLDivElement>(null)
  const methodRef = useRef<HTMLInputElement>(null)
  // the form is taller than the window: without this a finished check looks like nothing happened
  useEffect(() => {
    if (report) resultRef.current?.scrollIntoView?.({ block: 'start' })
  }, [report])

  const set = (change: Partial<GrpcInput>) => setInput(prev => ({ ...prev, ...change }))

  function fillExample(method: string, data: string) {
    setInput({ ...EMPTY, address: EXAMPLE_ADDRESS, method, data, showReply: true })
    setReport(null)
    setError('')
  }

  async function run(call: boolean) {
    setError('')
    setReport(null)
    setRunning(true)
    try {
      // a method is sent only by its own button
      const out = await checkGrpc(call ? input : { ...input, method: '', data: '', showReply: false })
      if (out.error) setError(out.error)
      else if (out.report) setReport(out.report)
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
        <HelpCircle size={13} aria-hidden /> Try it on a public test server
      </button>
      {help && (
        <section id="grpc-help" aria-label="Try it on a public test server" className={card}>
          <p><span className="font-mono">{EXAMPLE_ADDRESS}</span> is a public server made for trying gRPC (grpcbin). It is not ours and may be unavailable. Do not send it real tokens or data.</p>
          <ol className="list-decimal pl-5 flex flex-col gap-1">
            <li>Press one of the buttons below. It replaces what is in the form and sends nothing.</li>
            <li>Press <strong>Check</strong>: it should answer as gRPC and list its services.</li>
            <li>Press <strong>Call method</strong> to run the call.</li>
          </ol>
          <ul className="flex flex-col gap-2">
            {EXAMPLES.map(x => (
              <li key={x.method} className="flex flex-col gap-1">
                <div className="flex flex-wrap items-center gap-2">
                  <button type="button" className={button} disabled={running} onClick={() => fillExample(x.method, x.data)}>{x.label}</button>
                  <span className={muted}>{x.method.split('/')[1]}: {x.expect}</span>
                </div>
                <Command line={`clrsig grpc ${EXAMPLE_ADDRESS} --call ${x.method} --data '${x.data}' --show-reply`} />
              </li>
            ))}
          </ul>
          <p>The same from a terminal. To only check and list the services:</p>
          <Command line={`clrsig grpc ${EXAMPLE_ADDRESS}`} />
        </section>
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
          <details>
            <summary className="cursor-pointer w-fit">Metadata, such as a token</summary>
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
          {running && <p className={cn('flex items-center gap-2', muted)}><Loader2 size={13} className="animate-spin" aria-hidden /> Checking…</p>}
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
          <Result report={report} onDownload={f => void download(f)} onUse={method => { set({ method }); methodRef.current?.focus() }} />
        </div>
      )}
    </div>
  )
}

// A command to select and copy, for POSIX shells and PowerShell 7.
function Command({ line }: { line: string }) {
  return <code className="block select-all rounded border border-[var(--color-border)] px-2 py-1 font-mono break-all">{line}</code>
}

function Chosen({ path, onRemove }: { path: string; onRemove: () => void }) {
  return (
    <span className="flex items-center gap-1 rounded border border-[var(--color-border)] px-2 py-1 font-mono" title={path}>
      {fileName(path)}
      <button type="button" aria-label={`Remove ${fileName(path)}`} onClick={onRemove}><X size={11} aria-hidden /></button>
    </span>
  )
}

function Result({ report, onDownload, onUse }: { report: InteropReport; onDownload: (f: 'markdown' | 'json') => void; onUse: (method: string) => void }) {
  const failed = report.steps.some(s => s.status === 'failed')
  const warned = report.steps.some(s => s.status === 'warning')
  const words = report.verdictText.charAt(0).toUpperCase() + report.verdictText.slice(1)
  return (
    <section data-testid="grpc-result" aria-label="Result" className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <Verdict testId="grpc-verdict" tone={failed ? 'bad' : warned ? 'warn' : 'good'} detail={<span className="font-mono break-all">{report.target}</span>}>{words}</Verdict>
        <div className="flex gap-2 shrink-0">
          {([['markdown', 'Download Markdown'], ['json', 'Download JSON']] as const).map(([format, label]) => (
            <button key={format} type="button" onClick={() => onDownload(format)} className={cn(button, 'flex items-center gap-1.5 whitespace-nowrap')}><Download size={12} aria-hidden /> {label}</button>
          ))}
        </div>
      </div>

      <ul aria-label="Steps" className={card}>
        {report.steps.map((s, i) => (
          <li key={i} className="flex flex-col gap-1">
            <div className="flex flex-wrap items-baseline gap-2">
              <span className={cn('w-28 shrink-0 font-medium', STATUS[s.status].color)}>{STATUS[s.status].word}</span>
              <span className="w-32 shrink-0">{s.name}</span>
              <span className="flex-1 min-w-[12rem] break-words">{s.detail}</span>
              {s.checkId && <span className={cn('font-mono', muted)}>{s.checkId}</span>}
            </div>
            {s.why && <p className={cn('pl-[7.5rem]', muted)}>Why: {s.why} Fix: {s.fix}</p>}
          </li>
        ))}
      </ul>

      {report.call?.reply && (
        <section aria-label="Reply" className={card}>
          <h2 className="font-medium">Reply of <span className="font-mono">{report.call.method}</span></h2>
          <pre className="font-mono whitespace-pre-wrap break-all">{report.call.reply}</pre>
        </section>
      )}

      {report.contract && (
        <section aria-label="Services" className={card}>
          <h2 className="font-medium">Services, from {report.contract.source}</h2>
          {report.contract.services.map(s => (
            <div key={s.name} className="flex flex-col gap-1">
              <span className="font-mono break-all">{s.name}</span>
              <ul className="pl-4 flex flex-col gap-1">
                {s.methods.map(m => {
                  const streams = m.clientStreams || m.serverStreams
                  return (
                    <li key={m.name} className="flex flex-wrap items-center gap-2">
                      <span className="font-mono break-all">{m.name}({m.clientStreams && 'stream '}{m.request}) returns {m.serverStreams && 'stream '}{m.response}</span>
                      {streams
                        ? <span className={muted}>streaming: cannot be called yet</span>
                        : <button type="button" className={button} aria-label={`Use ${s.name}/${m.name}`} onClick={() => onUse(`${s.name}/${m.name}`)}>Use</button>}
                    </li>
                  )
                })}
              </ul>
            </div>
          ))}
        </section>
      )}

      <p className={muted}>Not covered: {report.notCovered.join('; ')}.</p>
    </section>
  )
}
