import { useCallback, useEffect, useState } from 'react'
import { Plus, X } from 'lucide-react'
import { listSavedAgents, loadSavedAgent, saveAgent, saveAgentBaseline } from '@/lib/bridge'
import type { AgentHeader, OverviewInput, OverviewReport, SavedAgentsOutput } from '@/lib/bridge'
import { cardCls, fieldCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'
import { cn } from '@/lib/utils'
import { sectionCaptionCls } from '@/lib/styles'

type PickerProps = {
  input: OverviewInput
  workspacePath?: string
  busy: boolean
  onLoad: (input: OverviewInput) => void
  onNew: () => void
  onError: (message: string) => void
}

// The agents saved in the workspace: open one, or save what is in the form.
export function SavedAgentPicker({ input, workspacePath, busy, onLoad, onNew, onError }: PickerProps) {
  const [list, setList] = useState<SavedAgentsOutput>({ agents: [], workspace: false })
  const [name, setName] = useState('')
  const [note, setNote] = useState('')

  const refresh = useCallback(async () => {
    try {
      const res = await listSavedAgents()
      setList(res)
      if (res.error) onError(res.error)
    } catch (e) {
      onError(String(e))
    }
  }, [onError])
  useEffect(() => { void refresh() }, [refresh, workspacePath])
  useEffect(() => { setName(input.agentName) }, [input.agentName, input.agentPath])

  async function open(path: string) {
    setNote('')
    if (!path) return onNew()
    try {
      const res = await loadSavedAgent(path)
      if (res.error) onError(res.error)
      else onLoad(res.input)
    } catch (e) {
      onError(String(e))
    }
  }

  async function save() {
    setNote('')
    try {
      const res = await saveAgent({ ...input, agentName: name })
      if (res.error) return onError(res.error)
      // the typed token stays for this run; it is not in the file
      onLoad({ ...res.input, token: input.token })
      setNote('Saved. A typed token is not saved.')
      await refresh()
    } catch (e) {
      onError(String(e))
    }
  }

  return (
    <section aria-label="Saved agents" className={cardCls}>
      <h2 className={sectionCaptionCls}>Saved agents</h2>
      {!list.workspace ? <p className={mutedCls}>Open a workspace to save an agent and see later what changed.</p> : (
        <div className="flex flex-wrap items-center gap-3">
          <label className="flex items-center gap-2">Saved agent
            <select className={fieldCls} value={input.agentPath} disabled={busy} onChange={e => void open(e.target.value)}>
              <option value="">New agent</option>
              {list.agents.map(a => <option key={a.path} value={a.path}>{a.name}</option>)}
            </select>
          </label>
          <label className="flex items-center gap-2">Name
            <input className={cn(fieldCls, 'w-56')} value={name} onChange={e => setName(e.target.value)} />
          </label>
          <button type="button" className={smallButtonCls} disabled={busy || !name.trim() || !input.address.trim()} onClick={() => void save()}>Save agent</button>
          {note && <p role="status" className={mutedCls}>{note}</p>}
        </div>
      )}
    </section>
  )
}

export function HeaderVariables({ headers, onChange }: { headers: AgentHeader[]; onChange: (headers: AgentHeader[]) => void }) {
  const set = (index: number, change: Partial<AgentHeader>) => onChange(headers.map((h, i) => (i === index ? { ...h, ...change } : h)))
  return (
    <details open={headers.length > 0 || undefined}>
      <summary className="cursor-pointer w-fit">Headers from environment variables</summary>
      <div className="mt-2 flex flex-col gap-2">
        <p className={mutedCls}>A saved agent keeps the name of the variable, never its value. For a token: header <span className="font-mono">Authorization</span>, and a variable holding <span className="font-mono">Bearer …</span></p>
        {headers.map((h, i) => (
          <div key={i} className="flex flex-wrap gap-2">
            <input aria-label={`Header from variable, name ${i + 1}`} className={cn(fieldCls, 'w-48 font-mono')} placeholder="Authorization" value={h.name} onChange={e => set(i, { name: e.target.value })} />
            <input aria-label={`Environment variable ${i + 1}`} className={cn(fieldCls, 'w-64 font-mono')} placeholder="AGENT_TOKEN" value={h.env} onChange={e => set(i, { env: e.target.value })} />
            <button type="button" aria-label={`Remove header from variable ${i + 1}`} className={smallButtonCls} onClick={() => onChange(headers.filter((_, k) => k !== i))}><X size={12} aria-hidden /></button>
          </div>
        ))}
        <button type="button" className={cn(smallButtonCls, 'w-fit flex items-center gap-1.5')} onClick={() => onChange([...headers, { name: '', env: '' }])}><Plus size={12} aria-hidden /> Add header from a variable</button>
      </div>
    </details>
  )
}

export function Changes({ report, canRecord, onError }: { report: OverviewReport; canRecord: boolean; onError: (message: string) => void }) {
  const [recorded, setRecorded] = useState(false)
  useEffect(() => setRecorded(false), [report])

  async function record() {
    try {
      const res = await saveAgentBaseline()
      if (res.error) onError(res.error)
      else setRecorded(true)
    } catch (e) {
      onError(String(e))
    }
  }

  if (!canRecord) return null
  return (
    <section aria-label="Changes" className={cardCls}>
      <h2 className="font-medium">Changes since the baseline</h2>
      {!report.compared && <p className={mutedCls}>No baseline yet. Record one, and later runs say what changed.</p>}
      {report.compared && !report.changes?.length && <p>Nothing changed.</p>}
      {!!report.changes?.length && (
        <ul className="flex flex-col gap-1">
          {report.changes.map((c, i) => (
            <li key={i} className="break-words">
              <span className={cn('font-medium', c.kind === 'failure' ? 'text-red-400' : mutedCls)}>{c.kind === 'failure' ? 'Failed' : 'Note'}</span> {c.check}: {c.text} <span className={cn('font-mono', mutedCls)}>{c.checkId}</span>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-wrap items-center gap-3">
        <button type="button" className={smallButtonCls} onClick={() => void record()}>{report.compared ? 'Record again' : 'Save as baseline'}</button>
        {recorded && <p role="status" className={mutedCls}>Recorded. The next run is compared with this one.</p>}
      </div>
    </section>
  )
}
