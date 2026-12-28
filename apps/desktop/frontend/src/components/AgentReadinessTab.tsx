import { useEffect, useState } from 'react'
import { Download, Loader2 } from 'lucide-react'
import { HEADING } from '@/lib/purposes'
import { PageHeader } from '@/components/PageHeader'
import { getAgentReadiness, exportAgentReadiness, saveContentToFile } from '@/lib/bridge'
import type { AgentGroup, AgentReadiness, SpecSource } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { badgeCls } from '@/lib/styles'
import { SpecPageFinder } from './SpecPageFinder'
import { SpecReadSummary, SpecSourceForm, specButton as button, useSpecSource } from './SpecSourceForm'
import type { SpecRequest } from './SpecSourceForm'
import { HowToFixLink, ViewInSpecLink } from './SpecButtons'
import { viewAgentSpec } from '@/lib/bridge'
import { parseOp } from '@/lib/coverage-report'

/** A spec another page asks this one to read. A new id asks again. */
export type AgentReadinessRequest = SpecRequest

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

const severityColor = { failure: 'text-red-400', warning: 'text-amber-400', note: 'text-sky-400' } as const
const verdictBand = { 'not-ready': 'border-l-red-400 bg-red-400/10', 'needs-work': 'border-l-amber-400 bg-amber-400/10', ready: 'border-l-emerald-400 bg-emerald-400/10' } as const
const verdictColor = { 'not-ready': 'text-red-400', 'needs-work': 'text-amber-400', ready: 'text-emerald-400' } as const

export function AgentReadinessTab({ workspacePath = '', request, onSelectionChange }: Props) {
  // a new object for each request, so asking again reads the spec again
  const [source, setSource] = useState<SpecSource | null>(null)
  const [report, setReport] = useState<AgentReadiness | null>(null)
  const [error, setError] = useState('')
  const [changing, setChanging] = useState(false)
  const spec = useSpecSource({ workspacePath, request, onSelectionChange, onAsk: setSource, onError: setError })
  const folded = !!report && !changing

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
        <PageHeader purpose={HEADING.agentreadiness} title={<>Check a spec for AI agents <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
      </div>

      <div className="flex-1 min-h-0 overflow-y-auto px-8 py-6 flex flex-col gap-6 text-xs">
        {!folded && <SpecSourceForm label="Spec to check" idPrefix="agent-readiness" submitLabel="Check readiness" source={spec} onSubmit={() => setSource({ specPath: spec.toRead })} />}
        {folded && <SpecReadSummary label={spec.readLabel} again="Check again" onAgain={() => setSource({ specPath: spec.toRead })} onChange={() => setChanging(true)} />}

        {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
        {spec.where === 'address' && (
          <SpecPageFinder address={spec.typed} error={error} onChoose={address => { spec.setTyped(address); setError('') }} />
        )}
        {source && !report && !error && <p className="flex items-center gap-2 text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
        {report && <Report report={report} onDownload={item => void download(item)} />}
      </div>
    </div>
  )
}

function Report({ report, onDownload }: { report: AgentReadiness; onDownload: (item: typeof DOWNLOADS[number]) => void }) {
  const name = [report.title, report.version].filter(Boolean).join(' ')
  return (
    <section data-testid="agent-readiness-result" aria-label="Result" className="shrink-0 flex flex-col rounded-lg border border-[var(--color-border)] overflow-hidden">
      <div className={cn('flex flex-wrap items-center gap-2 px-4 py-3 border-l-4', verdictBand[report.verdict])}>
        <p data-testid="agent-readiness-verdict" className={cn('flex-1 min-w-[12rem] font-semibold text-sm', verdictColor[report.verdict])}>
          {report.verdictText.charAt(0).toUpperCase() + report.verdictText.slice(1)}
          : {plural(report.failures, 'failure')}, {plural(report.warnings, 'warning')}, {plural(report.notes, 'note')}
        </p>
        <div className="flex gap-2 shrink-0">
          {DOWNLOADS.map(item => (
            <button key={item.format} type="button" onClick={() => onDownload(item)} className={cn(button, 'flex items-center gap-1.5 whitespace-nowrap')}>
              <Download size={12} aria-hidden /> {item.label}
            </button>
          ))}
        </div>
      </div>
      <div className="flex flex-col gap-4 px-4 py-4">
      <p className="font-mono text-[var(--color-muted-foreground)] break-all">{name && `${name} · `}{report.source} · {plural(report.operations, 'operation')}</p>
      <details className="text-[var(--color-muted-foreground)]">
        <summary className="cursor-pointer w-fit">How to read this</summary>
        <p className="mt-1">
          A failure means not ready, a warning means needs work, and notes alone are ready as far as a spec can show. A spec shows how well an API is
          described; it does not show that the server behaves as described or that an adapter built from it is correct.
        </p>
      </details>

      {report.safety.length > 0 && (
        <section aria-label="Safety classes" className="rounded bg-[var(--color-section)] px-4 py-3 flex flex-col gap-2">
          <h2 className="font-medium">
            Safety classes: {report.safety.map(s => `${s.count} ${s.text}`).join(', ')}
          </h2>
          <details className="text-[var(--color-muted-foreground)]">
            <summary className="cursor-pointer w-fit">How this is decided</summary>
            <p className="mt-1">From the method and the words of the path and summary. It is not a judgement of the application: a spec does not show whether a change can be undone.</p>
          </details>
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
                <ul className="mt-2 flex flex-col gap-1.5">
                  {g.items.map((i, k) => {
                    const load = i.operation.includes(' /') ? () => viewAgentSpec(parseOp(i.operation)) : undefined
                    const advice = { check: g.check, title: g.title, what: i.operation, evidence: i.evidence, why: g.why, fix: g.fix, line: i.line, heuristic: g.heuristic }
                    return (
                      <li key={k} className="flex flex-wrap items-start gap-2">
                        <span className="flex-1 min-w-[12rem] break-words">
                          {i.line > 0 && <span className="mr-1.5 font-mono text-[var(--color-muted-foreground)]">line {i.line}</span>}
                          <span className="font-mono">{i.operation}</span>
                          <span className="block text-[var(--color-muted-foreground)]">{i.evidence}</span>
                        </span>
                        <span className="ml-auto flex gap-2">
                          {load && <ViewInSpecLink button label={`View in spec: ${i.operation}, ${g.title}`} about={i.evidence} advice={advice} load={load} />}
                          <HowToFixLink label={`How to fix: ${i.operation}, ${g.title}`} advice={advice} load={load} />
                        </span>
                      </li>
                    )
                  })}
                </ul>
                {g.total > g.items.length && <p className="mt-2 text-amber-400">{g.total - g.items.length} more are in the downloaded report.</p>}
              </details>
            ))}
          </section>
        )
      })}
      <p className="text-caption text-[var(--color-muted-foreground)]">A note marked heuristic is a judgement from names and shapes and may be wrong. A line number is where the operation starts.</p>
      </div>
    </section>
  )
}
