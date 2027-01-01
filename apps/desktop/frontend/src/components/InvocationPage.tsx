import { useEffect, useRef, useState } from 'react'
import * as bridge from '@/lib/bridge'
import type { AgentCall, CallProtocol, InteropReport, InteropStatus, SavedAgent } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { primaryButtonCls } from '@/lib/styles'
import { cardCls, fieldCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'

const EMPTY_VALUE: Record<string, unknown> = { string: '', integer: 0, number: 0, boolean: false, object: {}, array: [] }

// 'not-applicable' does not come for a call
const OUTCOME: Record<InteropStatus, [string, string]> = {
  passed: ['Passed', 'text-emerald-400'], failed: ['Failed', 'text-red-400'], warning: ['Warning', 'text-amber-400'],
  'not-checked': ['Not checked', 'text-amber-400'], 'not-applicable': ['Not checked', 'text-amber-400'],
}

const PROTOCOLS: [CallProtocol, string, string][] = [['mcp', 'MCP', 'tool'], ['rest', 'REST', 'operation'], ['grpc', 'gRPC', 'method'], ['a2a', 'A2A', 'message']]

// What a listing of a protocol offers to call.
function names(protocol: CallProtocol, report: InteropReport | null): string[] {
  if (!report) return []
  if (protocol === 'mcp') return (report.offer?.tools ?? []).map(t => t.name)
  if (protocol === 'rest') return (report.shapes ?? []).filter(s => s.direction === 'input').map(s => s.name)
  if (protocol === 'grpc') return (report.contract?.services ?? []).flatMap(s => s.methods.map(m => `${s.name}/${m.name}`))
  return []
}

// A first call: the required fields of the input, empty.
function starter(protocol: CallProtocol, name: string, report: InteropReport | null): AgentCall {
  const shape = report?.shapes?.find(s => s.name === name && s.direction === 'input')
  const fields = protocol === 'a2a' ? { text: '' } : Object.fromEntries((shape?.fields ?? []).filter(f => f.required).map(f => [f.name, EMPTY_VALUE[(f.type ?? '').split(' ')[0]] ?? '']))
  return { protocol, name, input: JSON.stringify(fields), expect: 'success', contains: '', wrongInput: false, changesData: false, again: false, same: '', idempotencyKey: false, cancel: false }
}

const reads = (call: AgentCall) => /^(GET|HEAD) /.test(call.name)

type Props = { active: boolean; onOverview: () => void; onResult: (report: InteropReport) => void }

// Whether another agent can call this one and get what it expects. Only the calls listed
// here are made, and only when asked.
export function InvocationPage({ active, onOverview, onResult }: Props) {
  const [agents, setAgents] = useState<SavedAgent[]>([])
  const [path, setPath] = useState('')
  const [address, setAddress] = useState('')
  const [token, setToken] = useState('')
  const [calls, setCalls] = useState<AgentCall[]>([])
  const [listed, setListed] = useState<InteropReport | null>(null)
  const [result, setResult] = useState<InteropReport | null>(null)
  const [tool, setTool] = useState('')
  const [protocol, setProtocol] = useState<CallProtocol>('mcp')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState('')
  const [running, setRunning] = useState(false)
  const [dirty, setDirty] = useState(false)
  // the agent asked for while the calls on screen are not saved
  const [leaving, setLeaving] = useState<string | null>(null)
  // an answer counts only for the agent and the calls it was asked about
  const chosen = useRef('')
  const edits = useRef(0)

  // an agent may have been saved on Overview since the page was last open
  useEffect(() => {
    if (!active) return
    let current = true
    void bridge.listSavedAgents().then(out => { if (current) setAgents(out.agents) }).catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [active])

  function edit(next: AgentCall[]) {
    setCalls(next)
    // results belong to the calls as they were sent
    setResult(null)
    setSaved('')
    setDirty(true)
    edits.current++
  }
  async function load(next: string) {
    chosen.current = next
    setPath(next)
    setAddress('')
    setListed(null)
    setTool('')
    setError('')
    setCalls([])
    setResult(null)
    setSaved('')
    setDirty(false)
    setLeaving(null)
    if (!next) return
    try {
      const out = await bridge.loadAgentCalls(next)
      if (chosen.current !== next) return
      setAddress(out.address)
      setCalls(out.calls)
      setError(out.error ?? '')
    } catch (e) {
      if (chosen.current === next) setError(String(e))
    }
  }
  function choose(next: string) {
    if (next === path) setLeaving(null)
    else if (dirty) setLeaving(next)
    else void load(next)
  }
  async function send(request: () => Promise<{ report?: InteropReport; error?: string }>, done: (report: InteropReport, current: boolean) => void) {
    const at = chosen.current
    setRunning(true)
    setError('')
    try {
      const out = await request()
      const current = chosen.current === at
      if (out.report && !out.error) done(out.report, current)
      else if (current) setError(out.error ?? 'nothing came back')
    } catch (e) {
      if (chosen.current === at) setError(String(e))
    } finally {
      setRunning(false)
    }
  }
  const list = () => send(() => bridge.listAgentOperations(path, token, protocol), (report, current) => { if (current) setListed(report) })
  // the calls were made, so the other pages hear of them whichever agent is on screen by now
  const run = () => send(() => bridge.runAgentCalls(path, token, calls), (report, current) => { if (current) setResult(report); onResult(report) })
  async function save() {
    const at = chosen.current
    const before = edits.current
    setError('')
    const out = await bridge.saveAgentCalls(path, calls)
    if (chosen.current !== at) return false
    setError(out.error ?? '')
    setSaved(out.error ? '' : 'Saved in the agent file.')
    if (!out.error && edits.current === before) setDirty(false)
    return !out.error
  }
  async function saveAndLeave(next: string) {
    if (await save()) await load(next)
    else setLeaving(null)
  }
  const change = (at: number, part: Partial<AgentCall>) => edit(calls.map((c, i) => (i === at ? { ...c, ...part } : c)))
  const offered = names(protocol, listed)
  const noun = PROTOCOLS.find(p => p[0] === protocol)![2]

  if (agents.length === 0) {
    return (
      <div className={cn(cardCls, 'max-w-2xl')}>
        <p>Calls are kept with a saved agent. Open a workspace, then save an agent on Overview.</p>
        <button type="button" className={cn(smallButtonCls, 'w-fit')} onClick={onOverview}>Go to Overview</button>
        {error && <p role="alert" className="text-red-400">{error}</p>}
      </div>
    )
  }
  return (
    <div data-testid="invocation-page" className="flex flex-col gap-4 max-w-3xl">
      <p className={mutedCls}>A call really runs and can change data: list only what you mean to run. Nothing is sent until you press a button.</p>
      <div className="flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1">Agent
          <select aria-label="Agent" className={fieldCls} value={path} onChange={e => choose(e.target.value)}>
            <option value="">Choose a saved agent</option>
            {agents.map(a => <option key={a.path} value={a.path}>{a.name}</option>)}
          </select>
        </label>
        <label className="flex flex-col gap-1">Token (optional, not saved)
          <input type="password" className={fieldCls} value={token} onChange={e => setToken(e.target.value)} />
        </label>
      </div>
      {leaving !== null && (
        <div role="alertdialog" aria-label="Unsaved calls" className={cardCls}>
          <p>The calls of {agents.find(a => a.path === path)?.name} are not saved.</p>
          <div className="flex flex-wrap gap-2">
            <button type="button" className={smallButtonCls} onClick={() => void saveAndLeave(leaving)}>Save and switch</button>
            <button type="button" className={smallButtonCls} onClick={() => void load(leaving)}>Discard and switch</button>
            <button type="button" className={smallButtonCls} onClick={() => setLeaving(null)}>Stay</button>
          </div>
        </div>
      )}
      {path && (
        <>
          <p>Calls go to <span className="font-mono break-all">{address}</span></p>
          <div className="flex flex-wrap items-end gap-2">
            <label className="flex flex-col gap-1">Protocol
              <select aria-label="Protocol" className={fieldCls} value={protocol} onChange={e => { setProtocol(e.target.value as CallProtocol); setListed(null); setTool('') }}>
                {PROTOCOLS.map(([id, label]) => <option key={id} value={id}>{label}</option>)}
              </select>
            </label>
            {protocol === 'a2a' ? (
              <button type="button" className={smallButtonCls} onClick={() => edit([...calls, starter('a2a', '', null)])}>Add message</button>
            ) : (
              <>
                <button type="button" className={smallButtonCls} disabled={running} onClick={() => void list()}>List {noun}s</button>
                {offered.length > 0 && (
                  <>
                    <label className="flex flex-col gap-1">{noun[0].toUpperCase() + noun.slice(1)}
                      <select aria-label={noun[0].toUpperCase() + noun.slice(1)} className={fieldCls} value={tool} onChange={e => setTool(e.target.value)}>
                        <option value="">Choose one</option>
                        {offered.map(name => <option key={name} value={name}>{name}</option>)}
                      </select>
                    </label>
                    <button type="button" className={smallButtonCls} disabled={!tool} onClick={() => edit([...calls, starter(protocol, tool, listed)])}>Add call</button>
                  </>
                )}
                {listed && offered.length === 0 && <p className={mutedCls}>{listed.verdictText}: no {noun} was listed.</p>}
              </>
            )}
          </div>
          {calls.map((c, i) => (
            <Call key={i} number={i + 1} call={c} result={result?.calls?.[i]} onChange={part => change(i, part)} onRemove={() => edit(calls.filter((_, j) => j !== i))} />
          ))}
          <div className="flex flex-wrap items-center gap-2">
            <button type="button" className={primaryButtonCls} disabled={running || calls.length === 0} onClick={() => void run()}>{running ? 'Running…' : 'Run calls'}</button>
            {running && <button type="button" className={smallButtonCls} onClick={() => void bridge.cancelOverview()}>Cancel</button>}
            <button type="button" className={smallButtonCls} disabled={running} onClick={() => void save()}>Save calls</button>
            {saved && <span role="status" className={mutedCls}>{saved}</span>}
          </div>
        </>
      )}
      {error && <p role="alert" className="text-red-400">{error}</p>}
    </div>
  )
}

type CallProps = { number: number; call: AgentCall; result?: NonNullable<InteropReport['calls']>[number]; onChange: (part: Partial<AgentCall>) => void; onRemove: () => void }

function Call({ number, call, result, onChange, onRemove }: CallProps) {
  return (
    <section aria-label={`Call ${number}`} className={cardCls}>
      <div className="flex items-center gap-3">
        <h3 className="font-semibold">{number}. {PROTOCOLS.find(p => p[0] === call.protocol)?.[1]} <span className="font-mono">{call.name || 'message'}</span></h3>
        {result && <span className={OUTCOME[result.status][1]}>{OUTCOME[result.status][0]}</span>}
        <button type="button" className={cn(smallButtonCls, 'ml-auto')} onClick={onRemove}>Remove</button>
      </div>
      {call.protocol === 'rest' && !reads(call) && (
        <label className="flex items-center gap-2 text-amber-400">
          <input type="checkbox" checked={call.changesData} onChange={e => onChange({ changesData: e.target.checked })} />
          This call changes data, and I mean to run it
        </label>
      )}
      <label className="flex flex-col gap-1">Input (JSON)
        <textarea aria-label="Input (JSON)" className={cn(fieldCls, 'font-mono')} rows={3} spellCheck={false} value={call.input} onChange={e => onChange({ input: e.target.value })} />
      </label>
      <div className="flex flex-wrap gap-3">
        <label className="flex flex-col gap-1">Expect
          <select aria-label="Expect" className={fieldCls} value={call.expect} onChange={e => onChange(e.target.value === 'refused' ? { expect: 'refused', again: false, same: '', idempotencyKey: false, cancel: false } : { expect: 'success' })}>
            <option value="success">Success</option>
            <option value="refused">Refused</option>
          </select>
        </label>
        {call.expect === 'success' && !call.cancel && (
          <label className="flex flex-col gap-1 flex-1">Reply contains (optional)
            <input className={fieldCls} value={call.contains} onChange={e => onChange({ contains: e.target.value })} />
          </label>
        )}
      </div>
      {call.expect === 'success' && (call.protocol === 'mcp' || call.protocol === 'rest') && (
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={call.wrongInput} onChange={e => onChange({ wrongInput: e.target.checked })} />
          Also try wrong input, although it may change data (only if that is safe)
        </label>
      )}
      {call.protocol === 'a2a' && call.expect === 'success' && (
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={call.cancel} onChange={e => onChange(e.target.checked ? { cancel: true, contains: '', again: false, same: '', idempotencyKey: false } : { cancel: false })} />
          Cancel its task while it runs
        </label>
      )}
      {call.expect === 'success' && !call.cancel && (
        <>
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={call.again} onChange={e => onChange(e.target.checked ? { again: true } : { again: false, same: '', idempotencyKey: false })} />
            Send it again, as a retry after a lost reply would (the agent may do the work twice)
          </label>
          {call.again && (
            <div className="flex flex-wrap items-end gap-3 pl-6">
              <label className="flex flex-col gap-1">Field that must stay the same (optional)
                <input className={fieldCls} placeholder="order_id" value={call.same} onChange={e => onChange({ same: e.target.value })} />
              </label>
              <label className="flex items-center gap-2">
                <input type="checkbox" checked={call.idempotencyKey} onChange={e => onChange({ idempotencyKey: e.target.checked })} />
                Send one Idempotency-Key with both
              </label>
            </div>
          )}
        </>
      )}
      {result && (
        <>
          <ul aria-label={`Call ${number} results`} className="flex flex-col gap-1">
            {result.steps.map((s, i) => (
              <li key={i} className="break-words">
                <span className={cn(s.status === 'failed' && 'text-red-400', s.status === 'warning' && 'text-amber-400')}>{s.detail}</span> {s.checkId && <span className={cn('font-mono', mutedCls)}>{s.checkId}</span>}
                {s.fix && <p className={mutedCls}>Fix: {s.fix}</p>}
              </li>
            ))}
          </ul>
          {result.reply && (
            <details>
              <summary className="cursor-pointer w-fit">Reply (not stored)</summary>
              <pre className="whitespace-pre-wrap break-all font-mono">{result.reply}</pre>
            </details>
          )}
        </>
      )}
    </section>
  )
}
