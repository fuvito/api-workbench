import { useEffect, useRef, useState } from 'react'
import { HelpCircle, Plus, X } from 'lucide-react'
import { Checking, Chosen, InteropResult, TokenField } from './InteropParts'
import type { OpenWith } from './OverviewCheck'
import { TryServers } from './TryServers'
import { HeaderVariables } from './SavedAgents'
import { SANDBOX_NOTE, SANDBOX_TOKEN } from '@/lib/sandbox'
import type { Again } from './DiscoveryPage'
import { cardCls, fieldCls, mutedCls, smallButtonCls, withToken } from '@/lib/interopStyles'
import {
  cancelRest, cancelWs, checkRest, checkWs, exportRestReport, exportWsReport, pickRestFiles, pickWsFiles, saveContentToFile,
} from '@/lib/bridge'
import type { EndpointInput, InteropReport, McpHeaderIO } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { primaryButtonCls, sectionCaptionCls } from '@/lib/styles'

const EMPTY: EndpointInput = {
  address: '', caFile: '', clientCertFile: '', clientKeyFile: '', timeoutSeconds: 10,
  headers: [], headerVars: [], subprotocol: '', message: '', showReply: false,
}

type Agent = { name: string; url: string; about: string; expect: string; token?: string }

// Test agents of the sandbox.
const KINDS = {
  rest: {
    command: 'rest', placeholder: 'https://agent.example.com/api',
    hint: 'Only GET and OPTIONS are sent, to this address and a few places beside it.',
    agents: [
      { name: 'Test agent (correct)', url: 'http://127.0.0.1:50090', about: 'Answers in JSON, has clear errors and publishes a spec.', expect: 'only that it is not encrypted' },
      { name: 'Test agent (careless)', url: 'http://127.0.0.1:50091', about: 'Answers every path the same way and says what it runs on.', expect: 'warnings about errors and disclosure' },
      { name: 'Test agent (asks for a token)', url: 'http://127.0.0.1:50092', about: 'Refuses a caller without its token.', expect: 'the public test token is filled in as a header', token: SANDBOX_TOKEN },
      { name: 'Test agent (faulty schemas)', url: 'http://127.0.0.1:50093', about: 'A published spec with schemas another agent cannot rely on.', expect: 'Schema & Data lists what is wrong' },
      { name: 'Test agent (accepts any token)', url: 'http://127.0.0.1:50094/api', about: 'Asks for a token and never checks it.', expect: 'a made-up token is accepted', token: SANDBOX_TOKEN },
    ] as Agent[],
  },
  ws: {
    command: 'ws', placeholder: 'wss://agent.example.com/socket',
    hint: 'The connection is opened, pinged and closed. No message is sent unless you ask.',
    agents: [
      { name: 'Test agent (correct)', url: 'ws://127.0.0.1:50095', about: 'Echoes a message and refuses foreign web pages.', expect: 'only that it is not encrypted' },
      { name: 'Test agent (careless)', url: 'ws://127.0.0.1:50096', about: 'Accepts any web page and answers no ping.', expect: 'two more warnings' },
      { name: 'Test agent (asks for a token)', url: 'ws://127.0.0.1:50097', about: 'Refuses a caller without its token.', expect: 'the public test token is filled in as a header', token: SANDBOX_TOKEN },
    ] as Agent[],
  },
}

type Props = { kind: 'rest' | 'ws'; start?: OpenWith; onReport?: (report: InteropReport, again: Again) => void }

// The REST and WebSocket screens: the same form, and a message only for WebSocket.
export function EndpointCheck({ kind, start, onReport }: Props) {
  const about = KINDS[kind]
  const [check, cancel, pick, exportReport] = kind === 'rest'
    ? [checkRest, cancelRest, pickRestFiles, exportRestReport]
    : [checkWs, cancelWs, pickWsFiles, exportWsReport]
  const [input, setInput] = useState<EndpointInput>(EMPTY)
  const [report, setReport] = useState<InteropReport | null>(null)
  const [error, setError] = useState('')
  const [running, setRunning] = useState(false)
  const [help, setHelp] = useState(false)
  const [token, setToken] = useState('')
  const resultRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (report) resultRef.current?.scrollIntoView?.({ block: 'start' })
  }, [report])

  useEffect(() => {
    if (!start) return
    const typed = start.address.includes('://') ? start.address : ''
    const address = kind === 'ws' ? typed.replace(/^http/i, 'ws') : typed.replace(/^ws/i, 'http')
    setInput({ ...EMPTY, address, caFile: start.caFile, clientCertFile: start.clientCertFile, clientKeyFile: start.clientKeyFile,
      timeoutSeconds: start.timeoutSeconds, headers: [], headerVars: start.headerVars })
    setToken(start.token)
    setReport(null)
    setError('')
  }, [start, kind])

  const set = (change: Partial<EndpointInput>) => setInput(prev => ({ ...prev, ...change }))

  async function run(send: boolean) {
    setError('')
    setReport(null)
    setRunning(true)
    const filled = { ...input, headers: withToken(input.headers, token) }
    try {
      // a message is sent only by its own button
      const quiet = { ...filled, message: '', showReply: false }
      const out = await check(send ? filled : quiet)
      if (out.error) setError(out.error)
      else if (out.report) {
        setReport(out.report)
        const again = async () => {
          const next = await check(quiet)
          // what this screen shows, and downloads, is then the new run
          if (next.report) setReport(next.report)
          return next
        }
        onReport?.(out.report, { run: again, cancel })
      }
    } catch (e) {
      setError(String(e))
    } finally {
      setRunning(false)
    }
  }

  async function choose(apply: (path: string) => void) {
    try {
      const res = await pick()
      if (res.error) setError(res.error)
      else if (res.paths.length > 0) apply(res.paths[0])
    } catch (e) {
      setError(String(e))
    }
  }

  async function download(format: 'markdown' | 'json') {
    try {
      const res = await exportReport(format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, `${about.command}-check.${format === 'json' ? 'json' : 'md'}`)
    } catch (e) {
      setError(String(e))
    }
  }

  const file = (key: 'caFile' | 'clientCertFile' | 'clientKeyFile', label: string) => (
    <div className="flex flex-wrap items-center gap-2">
      <span className="w-40">{label}</span>
      <button type="button" className={smallButtonCls} aria-label={`Browse for ${label}`} onClick={() => void choose(path => set({ [key]: path }))}>Browse…</button>
      {input[key] && <Chosen path={input[key]} onRemove={() => set({ [key]: '' })} />}
    </div>
  )

  const setHeader = (index: number, change: Partial<McpHeaderIO>) =>
    set({ headers: input.headers.map((h, i) => (i === index ? { ...h, ...change } : h)) })

  const ready = !!input.address.trim() && !running

  return (
    <div data-testid={`${kind}-check`} className="flex flex-col gap-4">
      <button type="button" aria-expanded={help} aria-controls={`${kind}-help`} className={cn(smallButtonCls, 'w-fit flex items-center gap-1.5')} onClick={() => setHelp(h => !h)}>
        <HelpCircle size={13} aria-hidden /> Try it on a test agent
      </button>
      {help && (
        <TryServers
          id={`${kind}-help`}
          title="Try it on a test agent"
          busy={running}
          note={SANDBOX_NOTE}
          servers={about.agents.map(a => ({
            name: a.name,
            about: a.about,
            examples: [{
              label: 'Fill in this agent',
              expect: a.expect,
              command: `clrsig ${about.command} check ${a.url}${a.token ? ` --header "Authorization=${a.token}"` : ''}`,
              fill: () => {
                setInput({ ...EMPTY, address: a.url, message: kind === 'ws' ? 'hello' : '', showReply: kind === 'ws', headers: [] })
                setToken(a.token ?? '')
                setReport(null)
                setError('')
              },
            }],
          }))}
        >
          <li>Press <strong>Check</strong>: it sends no message.</li>
          {kind === 'ws' && <li>Press <strong>Send message</strong> to send it.</li>}
        </TryServers>
      )}

      <form className="flex flex-col gap-4" onSubmit={e => { e.preventDefault(); if (ready) void run(false) }}>
        <section aria-label="Target" className={cardCls}>
          <h2 className={sectionCaptionCls}>Target</h2>
          <div className="flex flex-wrap items-center gap-3">
            <label className="flex items-center gap-2">Address
              <input className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={input.address} onChange={e => set({ address: e.target.value })} placeholder={about.placeholder} />
            </label>
            <label className="flex items-center gap-2">Wait at each step (seconds)
              <input type="number" min={1} max={600} className={cn(fieldCls, 'w-20')} value={input.timeoutSeconds} onChange={e => set({ timeoutSeconds: Number(e.target.value) })} />
            </label>
          </div>
          <p className={mutedCls}>{about.hint}</p>
          {kind === 'ws' && (
            <label className="flex items-center gap-2">Subprotocol (optional)
              <input className={cn(fieldCls, 'w-64 font-mono')} value={input.subprotocol} onChange={e => set({ subprotocol: e.target.value })} />
            </label>
          )}
          <TokenField value={token} onChange={setToken} />
          <details>
            <summary className="cursor-pointer w-fit">Other headers</summary>
            <div className="mt-2 flex flex-col gap-2">
              <p className={mutedCls}>Sent only to the host above. Not saved and not written into a report. A token is usually <span className="font-mono">Authorization</span> with <span className="font-mono">Bearer …</span></p>
              {input.headers.map((h, i) => (
                <div key={i} className="flex flex-wrap gap-2">
                  <input aria-label={`Header name ${i + 1}`} className={cn(fieldCls, 'w-48 font-mono')} placeholder="Authorization" value={h.name} onChange={e => setHeader(i, { name: e.target.value })} />
                  <input aria-label={`Header value ${i + 1}`} type="password" autoComplete="off" className={cn(fieldCls, 'w-72 font-mono')} value={h.value} onChange={e => setHeader(i, { value: e.target.value })} />
                  <button type="button" aria-label={`Remove header ${i + 1}`} className={smallButtonCls} onClick={() => set({ headers: input.headers.filter((_, k) => k !== i) })}><X size={12} aria-hidden /></button>
                </div>
              ))}
              <button type="button" className={cn(smallButtonCls, 'w-fit flex items-center gap-1.5')} onClick={() => set({ headers: [...input.headers, { name: '', value: '' }] })}><Plus size={12} aria-hidden /> Add header</button>
            </div>
          </details>
          <HeaderVariables headers={input.headerVars} onChange={headerVars => set({ headerVars })} />
          <details>
            <summary className="cursor-pointer w-fit">Certificates (your own CA, mutual TLS)</summary>
            <div className="mt-2 flex flex-col gap-2">
              {file('caFile', 'CA certificate')}
              {file('clientCertFile', 'Client certificate')}
              {file('clientKeyFile', 'Client key')}
            </div>
          </details>
        </section>

        <div className="flex gap-2">
          <button type="submit" className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')} disabled={!ready}>Check</button>
          {running && <button type="button" className={smallButtonCls} onClick={() => void cancel()}>Cancel</button>}
          {running && <Checking kind={kind} />}
        </div>

        {kind === 'ws' && (
          <section aria-label="Send a message" className={cardCls}>
            <h2 className={sectionCaptionCls}>Send a message (optional)</h2>
            <p className={mutedCls}>Nothing is sent until you press Send message. A message can make an agent act.</p>
            <label className="flex flex-col gap-1">Message
              <textarea rows={3} className={cn(fieldCls, 'font-mono')} value={input.message} onChange={e => set({ message: e.target.value })} />
            </label>
            <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.showReply} onChange={e => set({ showReply: e.target.checked })} /> Show the reply (likely secrets are masked; it may hold personal data)</label>
            <button type="button" className={cn(smallButtonCls, 'w-fit')} disabled={!ready || !input.message.trim()} onClick={() => void run(true)}>Send message</button>
          </section>
        )}
      </form>

      {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
      {report && (
        <div ref={resultRef}>
          <InteropResult testId={kind} report={report} onDownload={format => void download(format)}>
            {report.call && (
              <section aria-label="Reply" className={cardCls}>
                <h2 className="font-medium">The message got {report.call.status}</h2>
                {report.call.reply && <pre className="whitespace-pre-wrap break-words font-mono">{report.call.reply}</pre>}
              </section>
            )}
          </InteropResult>
        </div>
      )}
    </div>
  )
}
