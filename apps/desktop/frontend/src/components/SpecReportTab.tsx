import { useEffect, useState } from 'react'
import { Download, Loader2 } from 'lucide-react'
import { HEADING } from '@/lib/purposes'
import { PageHeader } from '@/components/PageHeader'
import { getSpecReport, exportSpecReport, saveContentToFile, viewReportSpec } from '@/lib/bridge'
import type { SpecPlace, SpecReport, SpecSource } from '@/lib/bridge'
import { HowToFixLink, ViewInSpecLink } from './SpecButtons'
import { cn } from '@/lib/utils'
import { SpecPageFinder } from './SpecPageFinder'
import { SpecReadSummary, SpecSourceForm, specButton as button, useSpecSource } from './SpecSourceForm'
import type { SpecRequest } from './SpecSourceForm'

/** A spec another page asks this one to report on. A new id asks again. */
export type SpecReportRequest = SpecRequest

type Props = {
  workspacePath?: string
  request?: SpecReportRequest | null
  /** Tells the sidebar which workspace spec is shown */
  onSelectionChange?: (specPath: string) => void
}

const DOWNLOADS = [
  { format: 'html', label: 'Download HTML', file: 'spec-report.html' },
  { format: 'markdown', label: 'Download Markdown', file: 'spec-report.md' },
] as const

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

// The part of the spec a finding names, when the report knows where it is.
function placeOf(i: { line: number; operation?: string; where?: string }): SpecPlace | null {
  if (i.line <= 0) return null
  if (i.operation) {
    const [method, path] = i.operation.split(' ')
    return { method, path }
  }
  if (!i.where) return null
  return i.where.startsWith('/') ? { path: i.where.split(' and ')[0] } : { component: i.where }
}

export function SpecReportTab({ workspacePath = '', request, onSelectionChange }: Props) {
  // a new object for each request, so asking again reads the spec again
  const [source, setSource] = useState<SpecSource | null>(null)
  const [report, setReport] = useState<SpecReport | null>(null)
  const [error, setError] = useState('')
  const [changing, setChanging] = useState(false)
  const spec = useSpecSource({ workspacePath, request, onSelectionChange, onAsk: setSource, onError: setError })
  const folded = !!report && !changing

  useEffect(() => {
    setReport(null)
    setError('')
    if (!source) return
    let current = true
    getSpecReport(source)
      .then(r => { if (current) { if (r.error) setError(r.error); else { setReport(r); setChanging(false) } } })
      .catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [source])

  async function download(item: typeof DOWNLOADS[number]) {
    if (!source) return
    setError('')
    try {
      const res = await exportSpecReport(source, item.format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, item.file)
    } catch (e) {
      setError(String(e))
    }
  }

  const verdictBad = !!report && (!report.loads || report.errors > 0)

  return (
    <div data-testid="spec-report-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-8 pt-6 pb-2">
        <PageHeader purpose={HEADING.specreport} title="Check a spec for problems" />
      </div>

      <div className="flex-1 min-h-0 overflow-y-auto px-8 py-6 flex flex-col gap-6 text-xs">
        {!folded && <SpecSourceForm label="Spec to report on" idPrefix="spec-report" submitLabel="Show report" source={spec} onSubmit={() => setSource({ specPath: spec.toRead })} />}
        {folded && <SpecReadSummary label={spec.readLabel} again="Show report again" onAgain={() => setSource({ specPath: spec.toRead })} onChange={() => setChanging(true)} />}

        {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
        {spec.where === 'address' && (
          <SpecPageFinder address={spec.typed} error={error} onChoose={address => { spec.setTyped(address); setError('') }} />
        )}
        {source && !report && !error && <p className="flex items-center gap-2 text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
        {report && (
          <section data-testid="spec-report-result" aria-label="Result" className="shrink-0 flex flex-col rounded-lg border border-[var(--color-border)] overflow-hidden">
            <div className={cn('flex flex-wrap items-center gap-2 px-4 py-3 border-l-4', verdictBad ? 'border-l-red-400 bg-red-400/10' : 'border-l-emerald-400 bg-emerald-400/10')}>
              <p data-testid="spec-report-verdict" className={cn('flex-1 min-w-[12rem] font-semibold text-sm', verdictBad ? 'text-red-400' : 'text-emerald-400')}>
                {!report.loads ? 'The spec does not load' : report.errors > 0 ? 'The spec loads, with errors' : 'The spec loads'}
                : {plural(report.errors, 'error')}, {plural(report.warnings, 'warning')}{report.possible > 0 && `, ${plural(report.possible, 'possible problem')}`}
              </p>
              <div className="flex gap-2 shrink-0">
                {DOWNLOADS.map(item => (
                  <button key={item.format} type="button" onClick={() => void download(item)} className={cn(button, 'flex items-center gap-1.5 whitespace-nowrap')}>
                    <Download size={12} aria-hidden /> {item.label}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex flex-col gap-3 px-4 py-4">
              <p className="font-mono text-[var(--color-muted-foreground)] break-all">{report.source}</p>
              {!report.loads && <p className="text-[var(--color-muted-foreground)]">These were found in one pass; there may be more. Correct them and read the report again.</p>}
              {report.possible > 0 && <p className="text-sky-400">Possible problems may or may not be errors: they are often intended, and they change neither the verdict nor an exit code.</p>}
              {report.groups.map(g => (
                <details key={report.source + g.severity + g.check} open={g.severity === 'error'} className="rounded border border-[var(--color-border)] bg-[var(--color-section)] px-4 py-3">
                  <summary className="cursor-pointer font-medium">
                    <span className={g.severity === 'error' ? 'text-red-400' : g.severity === 'possible' ? 'text-sky-400' : 'text-amber-400'}>{plural(g.total, g.severity === 'possible' ? 'possible problem' : g.severity)}</span>
                    <span className="ml-1.5 font-mono text-[var(--color-muted-foreground)]">{g.check}</span> {g.title}
                  </summary>
                  <ul className="mt-2 flex flex-col gap-1.5">
                    {g.items.map((i, k) => {
                      const place = placeOf(i)
                      const load = place ? () => viewReportSpec(place) : undefined
                      const advice = { check: g.check, title: g.title, what: i.what, why: g.why, fix: g.fix || i.fix, line: i.line }
                      return (
                        <li key={k} className="flex flex-wrap items-start gap-2">
                          <span className="flex-1 min-w-[12rem] break-words">
                            {i.line > 0 && <span className="mr-1.5 font-mono text-[var(--color-muted-foreground)]">line {i.line}</span>}
                            {i.what}
                          </span>
                          <span className="ml-auto flex gap-2">
                            {load && <ViewInSpecLink button label={`View in spec: ${i.what}`} advice={advice} load={load} />}
                            <HowToFixLink label={`How to fix: ${i.what}`} advice={advice} load={load} />
                          </span>
                        </li>
                      )
                    })}
                  </ul>
                  {g.total > g.items.length && <p className="mt-2 text-amber-400">{g.total - g.items.length} more are in the downloaded report.</p>}
                </details>
              ))}
              <p className="text-caption text-[var(--color-muted-foreground)]">A line number is where the operation, path or component starts.</p>
            </div>
          </section>
        )}
      </div>
    </div>
  )
}
