import { useEffect, useRef, useState } from 'react'
import { Download, HelpCircle, Plus, X } from 'lucide-react'
import { Checking, Chosen, InteropResult, TokenField } from './InteropParts'
import type { OpenWith } from './OverviewCheck'
import { withToken } from '@/lib/interopStyles'
import { TryServers } from './TryServers'
import { HeaderVariables } from './SavedAgents'
import { SANDBOX_NOTE, SANDBOX_TOKEN } from '@/lib/sandbox'
import type { Again } from './DiscoveryPage'
import { cardCls, fieldCls, mutedCls, smallButtonCls, argFlags } from '@/lib/interopStyles'
import { cancelMcp, checkMcp, exportMcpReport, exportMcpToolList, pickMcpFiles, saveContentToFile } from '@/lib/bridge'
import type { InteropReport, McpHeaderIO, McpInput, RunReport } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { primaryButtonCls, sectionCaptionCls } from '@/lib/styles'

const EMPTY: McpInput = {
  url: '', caFile: '', clientCertFile: '', clientKeyFile: '', timeoutSeconds: 10,
  headers: [], headerVars: [], expectFile: '', tool: '', arguments: '', showReply: false,
}

// Public demo servers. Others run them, so filling one in empties the form first: no token or file
// of the user's goes there by accident.
const SERVERS = [
  {
    name: 'mockmcp demo (newest MCP)',
    url: 'https://app.mockmcp.com/servers/fpFnWsRviXla/mcp',
    about: 'A made-up shop on mockmcp.com that speaks MCP 2026-07-28.',
    examples: [
      { label: 'Fill in a call that works', tool: 'findOrder', arguments: '{"order_id": "1001"}', expect: 'findOrder says the order is shipped' },
      { label: 'Fill in a call that fails', tool: 'findOrder', arguments: '{"order_id": "9001"}', expect: 'findOrder answers that there is no such order' },
    ],
  },
  {
    name: 'Proceptio demo (older MCP)',
    url: 'https://proceptio.com/api/demo/mcp',
    about: 'A fictional distributor on proceptio.com that speaks the older form of MCP, with a handshake.',
    examples: [
      { label: 'Fill in a call', tool: 'get_top_debtors', arguments: '{"limit": 2}', expect: 'get_top_debtors returns made-up demo figures' },
    ],
  },
]

// Test agents of the sandbox. They have no tools, so there is only the check to fill in.
const SANDBOX = [
  { name: 'Test agent (newest MCP, your computer)', url: 'http://127.0.0.1:50070', about: 'Speaks MCP 2026-07-28.', expect: 'it answers, and older clients cannot connect' },
  { name: 'Test agent (older MCP, your computer)', url: 'http://127.0.0.1:50071', about: 'Speaks the older form of MCP, with a handshake.', expect: 'it answers, and clients of 2026-07-28 only cannot connect' },
  { name: 'Test agent (asks for a token, your computer)', url: 'http://127.0.0.1:50072', about: 'Refuses a caller without its token.', expect: 'the public test token is filled in as a header', token: SANDBOX_TOKEN },
  { name: 'Test agent (careless, your computer)', url: 'http://127.0.0.1:50073', about: 'Accepts any web page and answers any method.', expect: 'two warnings' },
  { name: 'Test agent (false claims, your computer)', url: 'http://127.0.0.1:50074', about: 'Claims resources it does not have, and has prompts it does not declare.', expect: 'the Claims table shows both' },
  { name: 'Test agent (faulty schemas, your computer)', url: 'http://127.0.0.1:50075', about: 'Tool schemas that contradict themselves and leave a date open.', expect: 'Schema & Data lists what is wrong' },
  { name: 'Test agent (accepts any token, your computer)', url: 'http://127.0.0.1:50076', about: 'Asks for a token and never checks it. Give any token.', expect: 'a made-up token is accepted' },
  { name: 'Test agent (tools to call, your computer)', url: 'http://127.0.0.1:50077/mcp', about: 'For Invocation & Execution: save it as an agent, then add calls to find_order, find_sloppy and cancel_order.', expect: 'find_sloppy fails' },
]

export function McpCheck({ start, onReport }: { start?: OpenWith; onReport?: (report: InteropReport, again: Again) => void }) {
  const [input, setInput] = useState<McpInput>(EMPTY)
  const [report, setReport] = useState<InteropReport | null>(null)
  const [listRead, setListRead] = useState(false)
  const [error, setError] = useState('')
  const [running, setRunning] = useState(false)
  const [help, setHelp] = useState(false)
  const [token, setToken] = useState('')
  const resultRef = useRef<HTMLDivElement>(null)
  const toolRef = useRef<HTMLInputElement>(null)
  // the form is taller than the window: without this a finished check looks like nothing happened
  useEffect(() => {
    if (report) resultRef.current?.scrollIntoView?.({ block: 'start' })
  }, [report])

  useEffect(() => {
    if (!start) return
    setInput({ ...EMPTY, url: start.address.includes('://') ? start.address : '', caFile: start.caFile, clientCertFile: start.clientCertFile, clientKeyFile: start.clientKeyFile,
      expectFile: start.expectFile, timeoutSeconds: start.timeoutSeconds, headers: [], headerVars: start.headerVars })
    setToken(start.token)
    setReport(null)
    setError('')
  }, [start])

  const set = (change: Partial<McpInput>) => setInput(prev => ({ ...prev, ...change }))

  function fillExample(url: string, tool: string, args: string) {
    setInput({ ...EMPTY, url, tool, arguments: args, showReply: true })
    setToken('')
    setReport(null)
    setError('')
  }

  async function run(call: boolean) {
    setError('')
    setReport(null)
    setRunning(true)
    const filled = { ...input, headers: withToken(input.headers, token) }
    try {
      // a tool is sent only by its own button
      const out = await checkMcp(call ? filled : { ...filled, tool: '', arguments: '', showReply: false })
      if (out.error) setError(out.error)
      else if (out.report) {
        setListRead(out.toolListRead)
        setReport(out.report)
        const quiet = { ...filled, tool: '', arguments: '', showReply: false }
        const again = async () => {
          const next = await checkMcp(quiet)
          // what this screen shows, and downloads, is then the new run
          if (next.report) { setListRead(next.toolListRead); setReport(next.report) }
          return next
        }
        onReport?.(out.report, { run: again, cancel: cancelMcp })
      }
    } catch (e) {
      setError(String(e))
    } finally {
      setRunning(false)
    }
  }

  async function choose(kind: 'toollist' | 'pem', apply: (path: string) => void) {
    try {
      const res = await pickMcpFiles(kind)
      if (res.error) setError(res.error)
      else if (res.paths.length > 0) apply(res.paths[0])
    } catch (e) {
      setError(String(e))
    }
  }

  async function save(content: () => Promise<RunReport>, name: string) {
    try {
      const res = await content()
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, name)
    } catch (e) {
      setError(String(e))
    }
  }

  const file = (key: 'caFile' | 'clientCertFile' | 'clientKeyFile' | 'expectFile', label: string, kind: 'toollist' | 'pem') => (
    <div className="flex flex-wrap items-center gap-2">
      <span className="w-40">{label}</span>
      <button type="button" className={smallButtonCls} aria-label={`Browse for ${label}`} onClick={() => void choose(kind, path => set({ [key]: path }))}>Browse…</button>
      {input[key] && <Chosen path={input[key]} onRemove={() => set({ [key]: '' })} />}
    </div>
  )

  const setHeader = (index: number, change: Partial<McpHeaderIO>) =>
    set({ headers: input.headers.map((h, i) => (i === index ? { ...h, ...change } : h)) })

  const ready = !!input.url.trim() && !running

  return (
    <div data-testid="mcp-check" className="flex flex-col gap-4">
      <button type="button" aria-expanded={help} aria-controls="mcp-help" className={cn(smallButtonCls, 'w-fit flex items-center gap-1.5')} onClick={() => setHelp(h => !h)}>
        <HelpCircle size={13} aria-hidden /> Try it on a test server
      </button>
      {help && (
        <TryServers
          id="mcp-help"
          title="Try it on a test server"
          busy={running}
          servers={[...SERVERS.map(s => ({
            name: s.name,
            about: s.about,
            check: `clrsig mcp check ${s.url}`,
            examples: s.examples.map(x => ({
              label: x.label,
              expect: x.expect,
              command: `clrsig mcp check ${s.url} --call ${x.tool}${argFlags(x.arguments)} --show-reply`,
              fill: () => fillExample(s.url, x.tool, x.arguments),
            })),
          })), ...SANDBOX.map(a => ({
            name: a.name,
            about: a.about,
            note: SANDBOX_NOTE,
            examples: [{
              label: 'Fill in this agent',
              expect: a.expect,
              command: `clrsig mcp check ${a.url}/mcp${a.token ? ` --header "Authorization=${a.token}"` : ''}`,
              fill: () => {
                setInput({ ...EMPTY, url: `${a.url}/mcp`, headers: [] })
                setToken(a.token ?? '')
                setReport(null)
                setError('')
              },
            }],
          }))]}
        >
          <li>Press <strong>Check</strong>: it should answer as MCP and list its tools. A warning or two is expected.</li>
          <li>Where a call was filled in, press <strong>Call tool</strong> to run it.</li>
        </TryServers>
      )}

      <form className="flex flex-col gap-4" onSubmit={e => { e.preventDefault(); if (ready) void run(false) }}>
        <section aria-label="Target" className={cardCls}>
          <h2 className={sectionCaptionCls}>Target</h2>
          <div className="flex flex-wrap items-center gap-3">
            <label className="flex items-center gap-2">Address
              <input className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={input.url} onChange={e => set({ url: e.target.value })} placeholder="https://example.com/mcp" />
            </label>
            <label className="flex items-center gap-2">Wait at each step (seconds)
              <input type="number" min={1} max={600} className={cn(fieldCls, 'w-20')} value={input.timeoutSeconds} onChange={e => set({ timeoutSeconds: Number(e.target.value) })} />
            </label>
          </div>
          <TokenField value={token} onChange={setToken} />
          <details>
            <summary className="cursor-pointer w-fit">Other headers</summary>
            <div className="mt-2 flex flex-col gap-2">
              <p className={mutedCls}>Sent only to the address above. Not saved and not written into a report. A token is usually <span className="font-mono">Authorization</span> with <span className="font-mono">Bearer …</span></p>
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
              {file('caFile', 'CA certificate', 'pem')}
              {file('clientCertFile', 'Client certificate', 'pem')}
              {file('clientKeyFile', 'Client key', 'pem')}
            </div>
          </details>
        </section>

        <section aria-label="Saved tool list" className={cardCls}>
          <h2 className={sectionCaptionCls}>Has it changed? (optional)</h2>
          <p className={mutedCls}>With a tool list saved from an earlier check, tools that are gone or changed are reported.</p>
          {file('expectFile', 'Saved tool list', 'toollist')}
        </section>

        <div className="flex gap-2">
          <button type="submit" className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')} disabled={!ready}>Check</button>
          {running && <button type="button" className={smallButtonCls} onClick={() => void cancelMcp()}>Cancel</button>}
          {running && <Checking kind="mcp" />}
        </div>

        <section aria-label="Call a tool" className={cardCls}>
          <h2 className={sectionCaptionCls}>Call a tool (optional)</h2>
          <p className={mutedCls}>Nothing is called until you press Call tool. What a server says about a tool is not proof of what it does.</p>
          <label className="flex flex-wrap items-center gap-2"><span className="w-40">Tool</span>
            <input ref={toolRef} className={cn(fieldCls, 'w-96 max-w-full font-mono')} placeholder="tool name" value={input.tool} onChange={e => set({ tool: e.target.value })} />
          </label>
          <label className="flex flex-col gap-1">Arguments (JSON)
            <textarea rows={4} className={cn(fieldCls, 'font-mono')} placeholder="{}" value={input.arguments} onChange={e => set({ arguments: e.target.value })} />
          </label>
          <label className="flex items-center gap-1.5"><input type="checkbox" checked={input.showReply} onChange={e => set({ showReply: e.target.checked })} /> Show the reply (likely secrets are masked; it may hold personal data)</label>
          <button type="button" className={cn(smallButtonCls, 'w-fit')} disabled={!ready || !input.tool.trim()} onClick={() => void run(true)}>Call tool</button>
        </section>
      </form>

      {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
      {report && (
        <div ref={resultRef}>
          <InteropResult
            testId="mcp"
            report={report}
            onDownload={format => void save(() => exportMcpReport(format), format === 'json' ? 'mcp-check.json' : 'mcp-check.md')}
            actions={listRead && (
              <button type="button" className={cn(smallButtonCls, 'flex items-center gap-1.5 whitespace-nowrap')} onClick={() => void save(exportMcpToolList, 'tools.json')}>
                <Download size={12} aria-hidden /> Save tool list
              </button>
            )}
          >
            {report.offer && <Offer offer={report.offer} onUse={tool => { set({ tool }); toolRef.current?.focus() }} />}
          </InteropResult>
        </div>
      )}
    </div>
  )
}

function Offer({ offer, onUse }: { offer: NonNullable<InteropReport['offer']>; onUse: (tool: string) => void }) {
  return (
    <>
      {offer.tools.length > 0 && (
        <section aria-label="Tools" className={cardCls}>
          <h2 className="font-medium">Tools ({offer.tools.length})</h2>
          <ul className="flex flex-col gap-2">
            {offer.tools.map((t, i) => (
              <li key={i} className="flex items-start gap-2">
                <button type="button" className={smallButtonCls} aria-label={`Use ${t.name}`} onClick={() => onUse(t.name)}>Use</button>
                <div className="flex flex-col gap-0.5 min-w-0">
                  <span className="font-mono break-all">{t.name}({(t.arguments ?? []).join(', ')})</span>
                  {t.claimsReadOnly && <span className={mutedCls}>Says it only reads.</span>}
                  {t.description && <span className={cn('break-words', mutedCls)}>{t.description}</span>}
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}
      {([['Resources', offer.resources], ['Prompts', offer.prompts]] as const).map(([title, items]) => items.length > 0 && (
        <section key={title} aria-label={title} className={cardCls}>
          <h2 className="font-medium">{title} ({items.length})</h2>
          <ul className="flex flex-col gap-1">{items.map((item, i) => <li key={i} className="font-mono break-all">{item}</li>)}</ul>
        </section>
      ))}
    </>
  )
}
