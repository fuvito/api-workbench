import { useCallback, useEffect, useState } from 'react'
import { Download, FileSearch, FolderOpen, Loader2 } from 'lucide-react'
import { getConformContext, getSpecReport, exportSpecReport, pickSpecFile, saveContentToFile } from '@/lib/bridge'
import type { CliFile, SpecReport, SpecSource } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { buttonCls as baseButtonCls, primaryButtonCls, sectionCaptionCls } from '@/lib/styles'
import { LargeSpecsNote } from './LargeSpecsNote'
import { SpecPageFinder } from './SpecPageFinder'

/** A spec another page asks this one to report on. A new id asks again. */
export type SpecReportRequest = SpecSource & { id: number; /** Only choose the spec, as the sidebar does: the page reads it when asked */ select?: boolean }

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

const field = 'rounded border border-[var(--color-button-border)] bg-[var(--color-background)] px-2.5 py-1.5 focus:outline-none focus:border-[var(--color-accent)]'
const button = cn(baseButtonCls, 'px-2.5 py-1.5')

// where the spec comes from: one at a time, so it is clear what the button will read
type Where = 'workspace' | 'address' | 'file'
const WHERE: { id: Where; label: string }[] = [
  { id: 'workspace', label: 'In this workspace' },
  { id: 'address', label: 'Web address' },
  { id: 'file', label: 'File on disk' },
]

export function SpecReportTab({ workspacePath = '', request, onSelectionChange }: Props) {
  const [specs, setSpecs] = useState<CliFile[]>([])
  const [tooLarge, setTooLarge] = useState<string[]>([])
  const [where, setWhere] = useState<Where>('workspace')
  const [typed, setTyped] = useState('')
  const [picked, setPicked] = useState('')
  // the workspace spec chosen in the list or the sidebar: it is read when the button is pressed
  const [choice, setChoice] = useState('')
  // a new object for each request, so asking again reads the spec again
  const [source, setSource] = useState<SpecSource | null>(null)
  const [report, setReport] = useState<SpecReport | null>(null)
  const [error, setError] = useState('')
  const [changing, setChanging] = useState(false)

  const readSpecs = useCallback(() => {
    getConformContext().then(c => { setSpecs(c.specs); setTooLarge(c.specsTooLarge ?? []) }).catch(() => setSpecs([]))
  }, [])
  useEffect(() => { readSpecs() }, [workspacePath, readSpecs])

  useEffect(() => {
    if (!request) return
    setWhere('workspace')
    setTyped('')
    setPicked('')
    if (request.select) {
      setChoice(request.specPath ?? '')
      setSource(null)
      return
    }
    setChoice(request.specPath ?? '')
    setSource({ specPath: request.specPath, scenarioPath: request.scenarioPath })
  }, [request?.id]) // eslint-disable-line react-hooks/exhaustive-deps

  const chosen = specs.some(f => f.path === choice) ? choice : ''
  const toRead = where === 'workspace' ? chosen : where === 'address' ? typed.trim() : picked
  const folded = !!report && !changing
  const readLabel = where === 'workspace' ? (specs.find(f => f.path === chosen)?.label ?? chosen) : toRead
  useEffect(() => { onSelectionChange?.(chosen) }, [chosen]) // eslint-disable-line react-hooks/exhaustive-deps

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

  async function browse() {
    try {
      const file = await pickSpecFile()
      if (file.error) setError(file.error)
      else if (file.path) {
        setPicked(file.path)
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
      const res = await exportSpecReport(source, item.format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, item.file)
    } catch (e) {
      setError(String(e))
    }
  }

  function chooseWhere(next: Where) {
    setWhere(next)
    setSource(null)
    setError('')
  }

  const verdictBad = !!report && (!report.loads || report.errors > 0)

  return (
    <div data-testid="spec-report-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-8 pt-6 pb-2">
        <h1 className="flex items-center gap-2 text-sm font-semibold text-[var(--color-foreground)]">
          <FileSearch size={15} className="text-amber-400" aria-hidden />
          Spec Report
        </h1>
        <p className="mt-0.5 text-xs text-[var(--color-muted-foreground)]">
          What is wrong or doubtful in an OpenAPI document. Nothing is sent to the API it describes.
        </p>
      </div>

      <div className="flex-1 min-h-0 overflow-y-auto px-8 py-6 flex flex-col gap-6 text-xs">
        {!folded && (
        <form
          aria-label="Spec to report on"
          className="shrink-0 flex flex-col gap-4 max-w-3xl rounded-lg border border-[var(--color-border)] bg-[var(--color-section)] p-4"
          onSubmit={e => { e.preventDefault(); if (toRead) setSource({ specPath: toRead }) }}
        >
          <div className="flex flex-col gap-2">
            <span id="spec-where" className={sectionCaptionCls}>1. Where is the spec?</span>
            <div role="radiogroup" aria-labelledby="spec-where" className="inline-flex self-start rounded border border-[var(--color-button-border)] overflow-hidden">
              {WHERE.map(w => (
                <button
                  key={w.id}
                  type="button"
                  role="radio"
                  aria-checked={where === w.id}
                  onClick={() => chooseWhere(w.id)}
                  className={cn('px-3 py-1.5 transition-colors', where === w.id ? 'bg-[var(--color-muted)] font-semibold ring-2 ring-inset ring-[var(--color-accent)]' : 'hover:bg-[var(--color-muted)]')}
                >
                  {w.label}
                </button>
              ))}
            </div>
          </div>

          <div className="flex flex-col gap-1.5">
            <span className={sectionCaptionCls}>2. Choose it</span>
            {where === 'workspace' && (
              <>
                <label htmlFor="spec-report-workspace" className="font-medium">Spec in this workspace</label>
                <select
                  id="spec-report-workspace"
                  value={chosen}
                  onFocus={readSpecs}
                  onChange={e => { setChoice(e.target.value); setSource(null) }}
                  className={field}
                >
                  <option value="">{specs.length === 0 ? 'No spec found in the workspace' : 'Choose a spec…'}</option>
                  {specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
                </select>
                <LargeSpecsNote names={tooLarge} />
              </>
            )}
            {where === 'address' && (
              <>
                <label htmlFor="spec-report-address" className="font-medium">Web address of the spec</label>
                <input
                  id="spec-report-address"
                  value={typed}
                  spellCheck={false}
                  onChange={e => { setTyped(e.target.value); setSource(null) }}
                  placeholder="https://example.com/openapi.json"
                  className={cn(field, 'font-mono')}
                />
                <span className="text-caption text-[var(--color-muted-foreground)]">Paste the address of the spec file itself.</span>
              </>
            )}
            {where === 'file' && (
              <>
                <span className="font-medium">File on this computer</span>
                <div className="flex items-center gap-2">
                  <output data-testid="spec-report-file" className={cn(field, 'flex-1 min-w-0 truncate font-mono', !picked && 'text-[var(--color-muted-foreground)]')}>
                    {picked || 'No file chosen'}
                  </output>
                  <button type="button" onClick={() => void browse()} className={cn(button, 'flex items-center gap-1.5 shrink-0')}>
                    <FolderOpen size={12} aria-hidden /> Choose file…
                  </button>
                </div>
                <span className="text-caption text-[var(--color-muted-foreground)]">Up to 64 MB.</span>
              </>
            )}
          </div>

          <div className="flex justify-end border-t border-[var(--color-border)] pt-3">
            <button type="submit" disabled={!toRead} className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')}>Show report</button>
          </div>
        </form>
        )}
        {folded && (
          <div data-testid="spec-read-summary" className="shrink-0 flex flex-wrap items-center gap-3 rounded-lg border border-[var(--color-border)] bg-[var(--color-section)] px-4 py-2.5">
            <span className={sectionCaptionCls}>Spec</span>
            <span className="flex-1 min-w-[12rem] font-mono break-all">{readLabel}</span>
            <button type="button" onClick={() => setChanging(true)} className={button}>Change spec</button>
            <button type="button" onClick={() => { if (toRead) setSource({ specPath: toRead }) }} className={button}>Show report again</button>
          </div>
        )}

        {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
        {where === 'address' && (
          <SpecPageFinder address={typed} error={error} onChoose={address => { setTyped(address); setSource(null); setError('') }} />
        )}
        {source && !report && !error && <p className="flex items-center gap-2 text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
        {report && (
          <section data-testid="spec-report-result" aria-label="Result" className="flex flex-col rounded-lg border border-[var(--color-border)] overflow-hidden">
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
                  <p className="mt-1 text-[var(--color-muted-foreground)]">Why: {g.why}{g.fix && ` Fix: ${g.fix}`}</p>
                  <ul className="mt-2 flex flex-col gap-1.5">
                    {g.items.map((i, k) => (
                      <li key={k} className="break-words">
                        {i.line > 0 && <span className="mr-1.5 font-mono text-[var(--color-muted-foreground)]">line {i.line}</span>}
                        {i.what}
                        {!g.fix && <span className="block text-[var(--color-muted-foreground)]">Fix: {i.fix}</span>}
                      </li>
                    ))}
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
