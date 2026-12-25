import { useCallback, useEffect, useState } from 'react'
import { Bot, Download, Loader2 } from 'lucide-react'
import { getConformContext, getAgentReadiness, exportAgentReadiness, pickSpecFile, saveContentToFile } from '@/lib/bridge'
import type { AgentGroup, AgentReadiness, CliFile, SpecSource } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { buttonCls as baseButtonCls, badgeCls } from '@/lib/styles'
import { LargeSpecsNote } from './LargeSpecsNote'
import { SpecPageFinder } from './SpecPageFinder'

/** A spec another page asks this one to read. A new id asks again. */
export type AgentReadinessRequest = SpecSource & { id: number; /** Only choose the spec, as the sidebar does: the page reads it when asked */ select?: boolean }

type Props = {
  workspacePath?: string
  request?: AgentReadinessRequest | null
  /** Tells the sidebar which workspace spec is shown */
  onSelectionChange?: (specPath: string) => void
}

const DOWNLOADS = [
  { format: 'html', label: 'Download HTML', file: 'agent-readiness.html' },
  { format: 'markdown', label: 'Download Markdown', file: 'agent-readiness.md' },
] as const

const DIMENSIONS: { id: AgentGroup['dimension']; label: string; question: string }[] = [
  { id: 'discoverability', label: 'Discoverability', question: 'Can an agent tell the operations apart and choose one?' },
  { id: 'input', label: 'Input', question: 'Can an agent build a valid request?' },
  { id: 'output', label: 'Output', question: 'Can an agent read the result and an error?' },
  { id: 'safety', label: 'Safety', question: 'What can a call change, and who should confirm it?' },
]

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

const field = 'rounded bg-[var(--color-section)] px-2 py-1'
const button = cn(baseButtonCls, 'px-2 py-1')

const severityColor = { failure: 'text-red-400', warning: 'text-amber-400', note: 'text-sky-400' } as const
const verdictColor = { 'not-ready': 'text-red-400', 'needs-work': 'text-amber-400', ready: 'text-emerald-400' } as const

export function AgentReadinessTab({ workspacePath = '', request, onSelectionChange }: Props) {
  const [specs, setSpecs] = useState<CliFile[]>([])
  const [tooLarge, setTooLarge] = useState<string[]>([])
  const [typed, setTyped] = useState('')
  // the workspace spec chosen in the list or the sidebar: it is read when the button is pressed
  const [choice, setChoice] = useState('')
  // a new object for each request, so asking again reads the spec again
  const [source, setSource] = useState<SpecSource | null>(null)
  const [report, setReport] = useState<AgentReadiness | null>(null)
  const [error, setError] = useState('')
  const [changing, setChanging] = useState(false)

  const readSpecs = useCallback(() => {
    getConformContext().then(c => { setSpecs(c.specs); setTooLarge(c.specsTooLarge ?? []) }).catch(() => setSpecs([]))
  }, [])
  useEffect(() => { readSpecs() }, [workspacePath, readSpecs])

  useEffect(() => {
    if (!request) return
    setTyped('')
    if (request.select) {
      setChoice(request.specPath ?? '')
      setSource(null)
      return
    }
    setChoice(request.specPath ?? '')
    setSource({ specPath: request.specPath, scenarioPath: request.scenarioPath })
  }, [request?.id]) // eslint-disable-line react-hooks/exhaustive-deps

  const chosen = specs.some(f => f.path === choice) ? choice : ''
  // an address or file typed wins over the list: it is what the button reads
  const toRead = typed.trim() || chosen
  const folded = !!report && !changing
  const readLabel = typed.trim() || (specs.find(f => f.path === chosen)?.label ?? chosen)
  useEffect(() => { onSelectionChange?.(chosen) }, [chosen]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    setReport(null)
    setError('')
    if (!source) return
    let current = true
    getAgentReadiness(source)
      .then(r => { if (current) { if (r.error) setError(r.error); else { setReport(r); setChanging(false) } } })
      .catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [source])

  async function browse() {
    try {
      const picked = await pickSpecFile()
      if (picked.error) setError(picked.error)
      else if (picked.path) {
        setTyped(picked.path)
        setChoice('')
        setSource(null)
      }
    } catch (e) {
      setError(String(e))
    }
  }

  async function download(item: typeof DOWNLOADS[number]) {
    if (!source) return
    setError('')
    try {
      const res = await exportAgentReadiness(source, item.format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, item.file)
    } catch (e) {
      setError(String(e))
    }
  }

  return (
    <div data-testid="agent-readiness-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-8 pt-6 pb-2">
        <h1 className="flex items-center gap-2 text-sm font-semibold text-[var(--color-foreground)]">
          <Bot size={15} className="text-sky-400" aria-hidden />
          Agent Readiness
          <span className={badgeCls('neutral')}>experimental</span>
        </h1>
        <p className="mt-0.5 text-xs text-[var(--color-muted-foreground)]">
          Is an OpenAPI spec described well enough to offer its operations to AI agents as tools, for MCP and other tool-calling?
          Only the spec is read: nothing is sent to the API it describes, and no language model is used. A spec shows how well an
          API is described; it does not show that the server behaves as described or that an adapter built from it is correct.
        </p>
      </div>

      <div className="flex-1 min-h-0 overflow-y-auto px-8 py-6 flex flex-col gap-6 text-xs">
        {!folded && (
        <form className="shrink-0 flex flex-col gap-3 max-w-3xl" onSubmit={e => { e.preventDefault(); if (toRead) setSource({ specPath: toRead }) }}>
          <label className="flex flex-col gap-1">
            <span className="font-medium">Spec in this workspace</span>
            <select
              value={chosen}
              onFocus={readSpecs}
              onChange={e => { setTyped(''); setChoice(e.target.value); setSource(null) }}
              className={field}
            >
              <option value="">{specs.length === 0 ? 'No spec found in the workspace' : 'Choose a spec…'}</option>
              {specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
          </label>
          <LargeSpecsNote names={tooLarge} />
          <div className="flex flex-col gap-1">
            <label htmlFor="agent-readiness-address" className="font-medium">Or any spec, by address or file</label>
            <div className="flex flex-wrap items-center gap-2">
              <input
                id="agent-readiness-address"
                value={typed}
                onChange={e => { setTyped(e.target.value); setChoice(''); setSource(null) }}
                placeholder="https://example.com/openapi.json, or choose a file"
                className={cn(field, 'flex-1 min-w-[12rem] font-mono')}
              />
              <button type="button" onClick={() => void browse()} className={button}>Browse…</button>
            </div>
            <span className="text-caption text-[var(--color-muted-foreground)]">Up to 64 MB. A workspace is not needed. Nothing is read until you press the button.</span>
          </div>
          <div>
            <button type="submit" disabled={!toRead} className={cn(button, 'font-medium')}>Check readiness</button>
          </div>
        </form>
        )}
        {folded && (
          <div data-testid="spec-read-summary" className="shrink-0 flex flex-wrap items-center gap-2">
            <span className="font-mono break-all">{readLabel}</span>
            <button type="button" onClick={() => { if (toRead) setSource({ specPath: toRead }) }} className={cn(button, 'font-medium')}>Check again</button>
            <button type="button" onClick={() => setChanging(true)} className={button}>Change spec</button>
          </div>
        )}

        {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
        <SpecPageFinder address={typed} error={error} onChoose={address => { setTyped(address); setChoice(''); setSource(null); setError('') }} />
        {source && !report && !error && <p className="flex items-center gap-2 text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
        {report && <Report report={report} onDownload={item => void download(item)} />}
      </div>
    </div>
  )
}

function Report({ report, onDownload }: { report: AgentReadiness; onDownload: (item: typeof DOWNLOADS[number]) => void }) {
  const name = [report.title, report.version].filter(Boolean).join(' ')
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-2">
        <p data-testid="agent-readiness-verdict" className={cn('flex-1 min-w-[16rem] font-semibold text-sm', verdictColor[report.verdict])}>
          {report.verdictText.charAt(0).toUpperCase() + report.verdictText.slice(1)}
          : {plural(report.failures, 'failure')}, {plural(report.warnings, 'warning')}, {plural(report.notes, 'note')}
        </p>
        {DOWNLOADS.map(item => (
          <button key={item.format} type="button" onClick={() => onDownload(item)} className={cn(button, 'flex items-center gap-1.5')}>
            <Download size={12} aria-hidden /> {item.label}
          </button>
        ))}
      </div>
      <p className="font-mono text-[var(--color-muted-foreground)] break-all">{name && `${name} · `}{report.source} · {plural(report.operations, 'operation')}</p>
      <p className="text-[var(--color-muted-foreground)]">
        A failure means not ready, a warning means needs work, and notes alone are ready as far as a spec can show. A note marked heuristic is a judgement
        from names and shapes and may be wrong. A line number is where the operation starts.
      </p>

      {report.safety.length > 0 && (
        <section aria-label="Safety classes" className="rounded bg-[var(--color-section)] px-4 py-3 flex flex-col gap-2">
          <h2 className="font-medium">
            Safety classes: {report.safety.map(s => `${s.count} ${s.text}`).join(', ')}
          </h2>
          <p className="text-[var(--color-muted-foreground)]">
            From the method and the words of the path and summary. It is not a judgement of the application: a spec does not show whether a change can be undone.
          </p>
          {report.confirm.length > 0 && (
            <details>
              <summary className="cursor-pointer text-amber-400">{plural(report.confirm.length, 'operation')} a person should confirm before an agent may call {report.confirm.length === 1 ? 'it' : 'them'}</summary>
              <ul className="mt-2 flex flex-col gap-1 font-mono">
                {report.confirm.map(c => <li key={c} className="break-all">{c}</li>)}
              </ul>
            </details>
          )}
        </section>
      )}

      {report.groups.length === 0 && (
        <p className="text-emerald-400">No findings. This says how well the spec describes the API, not that the server or an adapter is correct.</p>
      )}
      {DIMENSIONS.map(dim => {
        const groups = report.groups.filter(g => g.dimension === dim.id)
        if (groups.length === 0) return null
        return (
          <section key={dim.id} aria-label={dim.label} className="flex flex-col gap-2">
            <h2 className="font-medium text-[var(--color-foreground)]">
              {dim.label} <span className="font-normal text-[var(--color-muted-foreground)]">· {dim.question}</span>
            </h2>
            {groups.map(g => (
              <details key={g.check} open={g.severity === 'failure'} className="rounded bg-[var(--color-section)] px-4 py-3">
                <summary className="cursor-pointer font-medium">
                  <span className={severityColor[g.severity]}>{plural(g.total, g.severity)}</span>
                  <span className="ml-1.5 font-mono text-[var(--color-muted-foreground)]">{g.check}</span> {g.title}
                  {g.heuristic && <span className="ml-1.5 font-normal text-[var(--color-muted-foreground)]">(heuristic)</span>}
                </summary>
                <p className="mt-1 text-[var(--color-muted-foreground)]">Why: {g.why} Fix: {g.fix}</p>
                <ul className="mt-2 flex flex-col gap-1.5">
                  {g.items.map((i, k) => (
                    <li key={k} className="break-words">
                      {i.line > 0 && <span className="mr-1.5 font-mono text-[var(--color-muted-foreground)]">line {i.line}</span>}
                      <span className="font-mono">{i.operation}</span>
                      <span className="block text-[var(--color-muted-foreground)]">{i.evidence}</span>
                    </li>
                  ))}
                </ul>
                {g.total > g.items.length && <p className="mt-2 text-amber-400">{g.total - g.items.length} more are in the downloaded report.</p>}
              </details>
            ))}
          </section>
        )
      })}
    </div>
  )
}
