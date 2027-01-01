import { useEffect, useRef, useState } from 'react'
import { HelpCircle, Plus, X } from 'lucide-react'
import { Checking, Chosen, InteropResult, TokenField } from './InteropParts'
import type { OpenWith } from './OverviewCheck'
import { TryServers } from './TryServers'
import { HeaderVariables } from './SavedAgents'
import { SANDBOX_NOTE, SANDBOX_TOKEN } from '@/lib/sandbox'
import type { Again } from './DiscoveryPage'
import { cardCls, fieldCls, mutedCls, smallButtonCls, withToken } from '@/lib/interopStyles'
import { cancelA2a, checkA2a, exportA2aReport, pickA2aFiles, saveContentToFile } from '@/lib/bridge'
import type { A2aInput, InteropReport, McpHeaderIO } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { primaryButtonCls, sectionCaptionCls } from '@/lib/styles'

const EMPTY: A2aInput = {
  address: '', caFile: '', clientCertFile: '', clientKeyFile: '', timeoutSeconds: 10,
  headers: [], headerVars: [], message: '', showReply: false, allowHost: false,
}

// No public agent is known to need no sign-in, so these are test agents the user starts.
const AGENTS: { name: string; url: string; about: string; expect: string; token?: string }[] = [
  { name: 'Test agent (correct)', url: 'http://127.0.0.1:50080', about: 'An A2A 1.0 agent that answers as it should.', expect: 'no warning; a message is echoed back' },
  { name: 'Test agent (careless)', url: 'http://127.0.0.1:50084', about: 'An agent with a faulty card that asks callers to sign in and does not check.', expect: 'one failure and some warnings' },
  { name: 'Test agent (card names another host)', url: 'http://127.0.0.1:50085', about: 'Its card sends callers to another host name.', expect: 'a warning; a message is not sent there unless you allow it' },
  { name: 'Test agent (A2A 0.3)', url: 'http://127.0.0.1:50082', about: 'An agent of the older A2A 0.3.', expect: 'it answers, and says that clients of 1.0 only cannot use it' },
  { name: 'Test agent (asks for a token)', url: 'http://127.0.0.1:50083', about: 'An agent that refuses a caller without its token.', expect: 'the public test token is filled in as a header', token: SANDBOX_TOKEN },
  { name: 'Test agent (false claims)', url: 'http://127.0.0.1:50086', about: 'An agent whose card claims streaming and an extended card it does not have.', expect: 'a failure for the false claims' },
]

export function A2aCheck({ start, onReport }: { start?: OpenWith; onReport?: (report: InteropReport, again: Again) => void }) {
  const [input, setInput] = useState<A2aInput>(EMPTY)
  const [report, setReport] = useState<InteropReport | null>(null)
  const [error, setError] = useState('')
  const [running, setRunning] = useState(false)
  const [help, setHelp] = useState(false)
  const [token, setToken] = useState('')
  const resultRef = useRef<HTMLDivElement>(null)
  // the form is taller than the window: without this a finished check looks like nothing happened
  useEffect(() => {
    if (report) resultRef.current?.scrollIntoView?.({ block: 'start' })
  }, [report])

  useEffect(() => {
    if (!start) return
    setInput({ ...EMPTY, address: start.address.includes('://') ? start.address : '', caFile: start.caFile, clientCertFile: start.clientCertFile, clientKeyFile: start.clientKeyFile,
      timeoutSeconds: start.timeoutSeconds, headers: [], headerVars: start.headerVars })
    setToken(start.token)
    setReport(null)
    setError('')
  }, [start])

  const set = (change: Partial<A2aInput>) => setInput(prev => ({ ...prev, ...change }))

  async function run(send: boolean) {
    setError('')
    setReport(null)
    setRunning(true)
    const filled = { ...input, headers: withToken(input.headers, token) }
    try {
      // a message is sent only by its own button
      const out = await checkA2a(send ? filled : { ...filled, message: '', showReply: false, allowHost: false })
      if (out.error) setError(out.error)
      else if (out.report) {
        setReport(out.report)
        const quiet = { ...filled, message: '', showReply: false, allowHost: false }
        const again = async () => {
          const next = await checkA2a(quiet)
          // what this screen shows, and downloads, is then the new run
          if (next.report) { setReport(next.report) }
          return next
        }
        onReport?.(out.report, { run: again, cancel: cancelA2a })
      }
    } catch (e) {
      setError(String(e))
    } finally {
      setRunning(false)
    }
  }

  async function choose(apply: (path: string) => void) {
    try {
      const res = await pickA2aFiles()
      if (res.error) setError(res.error)
      else if (res.paths.length > 0) apply(res.paths[0])
    } catch (e) {
      setError(String(e))
    }
  }

  async function download(format: 'markdown' | 'json') {
    try {
      const res = await exportA2aReport(format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, format === 'json' ? 'a2a-check.json' : 'a2a-check.md')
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
    <div data-testid="a2a-check" className="flex flex-col gap-4">
      <button type="button" aria-expanded={help} aria-controls="a2a-help" className={cn(smallButtonCls, 'w-fit flex items-center gap-1.5')} onClick={() => setHelp(h => !h)}>
        <HelpCircle size={13} aria-hidden /> Try it on a test agent
      </button>
      {help && (
        <TryServers
          id="a2a-help"
          title="Try it on a test agent"
          busy={running}
          note={SANDBOX_NOTE}
          servers={AGENTS.map(a => ({
            name: a.name,
            about: a.about,
            examples: [{
              label: 'Fill in this agent',
              expect: a.expect,
              command: `clrsig a2a check ${a.url}${a.token ? ` --header "Authorization=${a.token}"` : ''} --send "hello" --show-reply`,
              fill: () => {
                setInput({ ...EMPTY, address: a.url, message: 'hello', showReply: true, headers: [] })
                setToken(a.token ?? '')
                setReport(null)
                setError('')
              },
            }],
          }))}
        >
          <li>Press <strong>Check</strong>: it reads the card and sends no message.</li>
          <li>Press <strong>Send message</strong> to send it.</li>
        </TryServers>
      )}

      <form className="flex flex-col gap-4" onSubmit={e => { e.preventDefault(); if (ready) void run(false) }}>
        <section aria-label="Target" className={cardCls}>
          <h2 className={sectionCaptionCls}>Target</h2>
          <div className="flex flex-wrap items-center gap-3">
            <label className="flex items-center gap-2">Address
              <input className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={input.address} onChange={e => set({ address: e.target.value })} placeholder="https://agent.example.com" />
            </label>
            <label className="flex items-center gap-2">Wait at each step (seconds)
              <input type="number" min={1} max={600} className={cn(fieldCls, 'w-20')} value={input.timeoutSeconds} onChange={e => set({ timeoutSeconds: Number(e.target.value) })} />
            </label>
          </div>
          <p className={mutedCls}>The agent’s host, or the address of its card.</p>
          <TokenField value={token} onChange={setToken} />
          <details>
            <summary className="cursor-pointer w-fit">Other headers</summary>
            <div className="mt-2 flex flex-col gap-2">
              <p className={mutedCls}>Sent only to the host above, not to another host its card names. Not saved and not written into a report. A token is usually <span className="font-mono">Authorization</span> with <span className="font-mono">Bearer …</span></p>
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
          {running && <button type="button" className={smallButtonCls} onClick={() => void cancelA2a()}>Cancel</button>}
          {running && <Checking kind="a2a" />}
        </div>

        <section aria-label="Send a message" className={cardCls}>
          <h2 className={sectionCaptionCls}>Send a message (optional)</h2>
          <p className={mutedCls}>Nothing is sent until you press Send message. A message can make an agent act.</p>
          <label className="flex flex-col gap-1">Message
            <textarea rows={3} className={cn(fieldCls, 'font-mono')} placeholder="What can you do?" value={input.message} onChange={e => set({ message: e.target.value })} />
          </label>
          <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.showReply} onChange={e => set({ showReply: e.target.checked })} /> Show the reply (likely secrets are masked; it may hold personal data)</label>
          <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.allowHost} onChange={e => set({ allowHost: e.target.checked })} /> Send it even if the card names another host (your headers are not sent there)</label>
          <button type="button" className={cn(smallButtonCls, 'w-fit')} disabled={!ready || !input.message.trim()} onClick={() => void run(true)}>Send message</button>
        </section>
      </form>

      {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
      {report && (
        <div ref={resultRef}>
          <InteropResult testId="a2a" report={report} onDownload={format => void download(format)}>
            {!!report.offer?.skills?.length && (
              <section aria-label="Skills" className={cardCls}>
                <h2 className="font-medium">Skills ({report.offer.skills.length})</h2>
                <ul className="flex flex-col gap-1">{report.offer.skills.map((skill, i) => <li key={i} className="break-words">{skill}</li>)}</ul>
              </section>
            )}
          </InteropResult>
        </div>
      )}
    </div>
  )
}
