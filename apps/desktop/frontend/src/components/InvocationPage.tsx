import { useEffect, useState } from 'react'
import * as bridge from '@/lib/bridge'
import type { AgentCall, InteropReport, SavedAgent } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { primaryButtonCls } from '@/lib/styles'
import { cardCls, fieldCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'

const EMPTY_VALUE: Record<string, unknown> = { string: '', integer: 0, number: 0, boolean: false, object: {}, array: [] }

// A first input for a tool: its required fields, empty.
function starter(report: InteropReport | null, tool: string) {
  const shape = report?.shapes?.find(s => s.name === tool && s.direction === 'input')
  return JSON.stringify(Object.fromEntries((shape?.fields ?? []).filter(f => f.required).map(f => [f.name, EMPTY_VALUE[(f.type ?? '').split(' ')[0]] ?? ''])))
}

type Props = { active: boolean; onOverview: () => void; onResult: (report: InteropReport) => void }

// Whether another agent can call this one's tools and get what it expects. Only the calls listed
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
  const [error, setError] = useState('')
  const [saved, setSaved] = useState('')
  const [running, setRunning] = useState(false)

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
  }
  async function choose(next: string) {
    setPath(next)
    setAddress('')
    setListed(null)
    setTool('')
    setError('')
    edit([])
    if (!next) return
    const out = await bridge.loadAgentCalls(next)
    setAddress(out.address)
    setCalls(out.calls)
    setError(out.error ?? '')
  }
  async function run(send: AgentCall[]) {
    setRunning(true)
    setError('')
    try {
      const out = await bridge.runAgentCalls(path, token, send)
      if (out.error || !out.report) {
        setError(out.error ?? 'nothing came back')
        return
      }
      setListed(out.report)
      if (send.length > 0) {
        setResult(out.report)
        onResult(out.report)
      }
    } catch (e) {
      setError(String(e))
    } finally {
      setRunning(false)
    }
  }
  async function save() {
    setError('')
    const out = await bridge.saveAgentCalls(path, calls)
    setError(out.error ?? '')
    setSaved(out.error ? '' : 'Saved in the agent file.')
  }
  const change = (at: number, part: Partial<AgentCall>) => edit(calls.map((c, i) => (i === at ? { ...c, ...part } : c)))
  const tools = listed?.offer?.tools ?? []

  if (agents.length === 0) {
    return (
      <div className={cn(cardCls, 'max-w-2xl')}>
        <p>Calls are kept with a saved agent. Open a workspace, then save an agent on Overview.</p>
        <button type="button" className={cn(smallButtonCls, 'w-fit')} onClick={onOverview}>Go to Overview</button>
        {error && <p role="alert" className="text-red-400">{error}</p>}
      </div>
    )
  }
  const stopped = result?.steps.find(s => s.status === 'failed' && s.name !== 'Calls')
  return (
    <div data-testid="invocation-page" className="flex flex-col gap-4 max-w-3xl">
      <p className={mutedCls}>MCP only for now. A call really runs the tool and can change data: list only what you mean to run. Nothing is sent until you press a button.</p>
      <div className="flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1">Agent
          <select aria-label="Agent" className={fieldCls} value={path} onChange={e => void choose(e.target.value)}>
            <option value="">Choose a saved agent</option>
            {agents.map(a => <option key={a.path} value={a.path}>{a.name}</option>)}
          </select>
        </label>
        <label className="flex flex-col gap-1">Token (optional, not saved)
          <input type="password" className={fieldCls} value={token} onChange={e => setToken(e.target.value)} />
        </label>
      </div>
      {path && (
        <>
          <p>Calls go to <span className="font-mono break-all">{address}</span></p>
          <div className="flex flex-wrap items-end gap-2">
            <button type="button" className={smallButtonCls} disabled={running} onClick={() => void run([])}>List tools</button>
            {tools.length > 0 && (
              <>
                <label className="flex flex-col gap-1">Tool
                  <select aria-label="Tool" className={fieldCls} value={tool} onChange={e => setTool(e.target.value)}>
                    <option value="">Choose a tool</option>
                    {tools.map(t => <option key={t.name} value={t.name}>{t.name}</option>)}
                  </select>
                </label>
                <button type="button" className={smallButtonCls} disabled={!tool}
                  onClick={() => edit([...calls, { tool, input: starter(listed, tool), expect: 'success', contains: '', wrongInput: false }])}>Add call</button>
              </>
            )}
            {listed && tools.length === 0 && <p className={mutedCls}>{listed.verdictText}: no tool was listed.</p>}
          </div>
          {calls.map((c, i) => (
            <Call key={i} number={i + 1} call={c} result={result?.calls?.[i]} onChange={part => change(i, part)} onRemove={() => edit(calls.filter((_, j) => j !== i))} />
          ))}
          <div className="flex flex-wrap items-center gap-2">
            <button type="button" className={primaryButtonCls} disabled={running || calls.length === 0} onClick={() => void run(calls)}>{running ? 'Running…' : 'Run calls'}</button>
            {running && <button type="button" className={smallButtonCls} onClick={() => void bridge.cancelOverview()}>Cancel</button>}
            <button type="button" className={smallButtonCls} disabled={running} onClick={() => void save()}>Save calls</button>
            {saved && <span role="status" className={mutedCls}>{saved}</span>}
          </div>
          {stopped && result?.calls === undefined && <p role="alert" className="text-red-400">No call was made: {stopped.detail}</p>}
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
        <h3 className="font-semibold">{number}. <span className="font-mono">{call.tool}</span></h3>
        {result && <span className={result.status === 'failed' ? 'text-red-400' : result.status === 'warning' ? 'text-amber-400' : 'text-emerald-400'}>{result.status === 'failed' ? 'Failed' : result.status === 'warning' ? 'Warning' : 'Passed'}</span>}
        <button type="button" className={cn(smallButtonCls, 'ml-auto')} onClick={onRemove}>Remove</button>
      </div>
      <label className="flex flex-col gap-1">Input (JSON)
        <textarea aria-label="Input (JSON)" className={cn(fieldCls, 'font-mono')} rows={3} spellCheck={false} value={call.input} onChange={e => onChange({ input: e.target.value })} />
      </label>
      <div className="flex flex-wrap gap-3">
        <label className="flex flex-col gap-1">Expect
          <select aria-label="Expect" className={fieldCls} value={call.expect} onChange={e => onChange({ expect: e.target.value as AgentCall['expect'] })}>
            <option value="success">Success</option>
            <option value="refused">Refused</option>
          </select>
        </label>
        {call.expect === 'success' && (
          <label className="flex flex-col gap-1 flex-1">Reply contains (optional)
            <input className={fieldCls} value={call.contains} onChange={e => onChange({ contains: e.target.value })} />
          </label>
        )}
      </div>
      {call.expect === 'success' && (
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={call.wrongInput} onChange={e => onChange({ wrongInput: e.target.checked })} />
          Also try wrong input, even if the tool is not marked read-only (only if that is safe)
        </label>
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
