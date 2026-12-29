import { share } from '@/lib/coverage-report'
import { viewRunSpec, viewSpec } from '@/lib/bridge'
import { ViewInSpecLink, ViewSpecButton } from './SpecButtons'
import { useMainSpec } from '@/lib/mainSpec'
import { WhyFix } from '@/components/WhyFix'
import { useEffect, useRef, useState } from 'react'
import { LargeSpecsNote } from './LargeSpecsNote'
import { Terminal, Play, Square, AlertTriangle, Download } from 'lucide-react'
import { HEADING } from '@/lib/purposes'
import { PageHeader } from '@/components/PageHeader'
import { cn } from '@/lib/utils'
import {
  getConformContext, inspectConformSpec, pickSpecFile, runConformance, cancelConformance,
  exportConformReport, recordConformBaseline, saveContentToFile, openInSystemViewer, onConformanceProgress,
} from '@/lib/bridge'
import { isLocalUrl, parseVars, parsePathLimits, splitList, cliValues } from '@/lib/conformHelpers'
import { FindingView } from '@/components/FindingView'
import type { ConformProgress, ConformContext, ConformSpecInfo, ConformRunOutput, ConformOperation, ConformReportFormat, RecordedBaseline, ConformBaseline, SpecIssue } from '@/lib/bridge'
import { primaryButtonCls, badgeCls, inputCls, sectionCaptionTypeCls } from '@/lib/styles'
import { Verdict } from '@/components/Verdict'

const inputClass = cn(inputCls, 'w-full px-2 py-1')

function Tile({ label, value, total, tone }: { label: string; value: number; total: number; tone: 'neutral' | 'good' | 'bad' | 'warn' }) {
  const active = value > 0
  const color = tone === 'neutral' || !active
    ? 'text-[var(--color-foreground)]'
    : tone === 'good' ? 'text-emerald-400' : tone === 'bad' ? 'text-red-400' : 'text-amber-400'
  return (
    <div className="rounded bg-[var(--color-background)] px-3 py-2.5">
      <div className="text-caption text-[var(--color-muted-foreground)]">{label}</div>
      <div className={cn('text-xl font-semibold tabular-nums', color)}>{value}</div>
      <div className="text-caption text-[var(--color-muted-foreground)]">{share(value, total)}% of {total}</div>
    </div>
  )
}

const KIND_LABEL: Record<string, string> = {
  'wrong-type': 'wrong type',
  'missing-field': 'missing field',
  'missing-value': 'missing value',
  'example-not-found': 'example not found',
  'undeclared-status': 'undeclared status',
  'wrong-content-type': 'wrong content type',
  'missing-header': 'missing header',
  'bad-header': 'bad header',
  'request': 'invalid request',
  'no-response': 'no answer',
  'other': 'other difference',
}

// the choice in the spec list that opens the address field
const ADDRESS = 'address:'
const isAddress = (spec: string) => /^https?:\/\/\S/.test(spec)

function isWrite(method: string): boolean {
  const m = method.toUpperCase()
  return m !== 'GET' && m !== 'HEAD'
}

// An operation is named as the spec writes it, like in the reports the page exports.
const shownPath = (op: ConformOperation) => op.specPath || op.path

const opKey = (op: ConformOperation) => `${op.method} ${shownPath(op)}`

function oneLineReason(op: ConformOperation): string {
  const findings = op.findings ?? []
  const first = findings[0]?.summary ?? op.error ?? op.violations[0] ?? ''
  const more = Math.max(findings.length, op.violations.length) - 1
  return more > 0 ? `${first} (+${more} more)` : first
}

function ProblemCard({ op, specPath }: { op: ConformOperation; specPath: string }) {
  const findings = op.findings ?? []
  return (
    <article aria-label={`${op.method} ${shownPath(op)} fails`} className="rounded bg-red-500/10 p-4 flex flex-col gap-3">
      <header className="flex flex-wrap items-baseline gap-x-2 text-xs">
        <span className={badgeCls('bad')}>
          {op.status === 'error' ? 'NO ANSWER' : op.status === 'blocked' ? (op.notFound ? 'NOT CHECKED' : 'NOT SENT') : 'FAILED'}
        </span>
        <span className="font-mono font-semibold">{op.method}</span>
        <span className="font-mono">{shownPath(op)}</span>
        {op.statusCode > 0 && <span className="text-[var(--color-muted-foreground)]">answered {op.statusCode} in {op.durationMs} ms</span>}
      </header>
      {findings.map((f, i) => (
        <div key={i} className="flex flex-col items-start gap-1">
          <FindingView f={f} context={`${op.method} ${shownPath(op)}`} />
          {f.part !== 'network' && (
            <ViewInSpecLink
              label={`View in spec: ${f.summary}`}
              about={f.summary}
              load={() => viewRunSpec(specPath, { method: op.method, path: specStyle(shownPath(op)), status: op.statusCode, part: f.part, where: f.where, pointer: f.pointer })}
            />
          )}
        </div>
      ))}
      {findings.length === 0 && (
        <ul className="list-disc pl-5 font-mono text-caption text-red-400">
          {op.error && <li className="break-all">{op.error}</li>}
          {op.violations.map((v, i) => <li key={i} className="break-all">{v}</li>)}
        </ul>
      )}
    </article>
  )
}

const EXPORTS: { format: ConformReportFormat; label: string; file: string }[] = [
  { format: 'html', label: 'HTML report', file: '' },
  { format: 'junit', label: 'JUnit XML', file: 'conformance.xml' },
  { format: 'json', label: 'JSON', file: 'conformance.json' },
  { format: 'markdown', label: 'Markdown', file: 'conformance.md' },
]

function ExportMenu() {
  const [open, setOpen] = useState(false)
  const [error, setError] = useState('')

  async function run(item: (typeof EXPORTS)[number]) {
    setOpen(false)
    setError('')
    try {
      const res = await exportConformReport(item.format)
      if (res.error) { setError(res.error); return }
      if (item.format === 'html') {
        const err = await openInSystemViewer(res.content, 'html')
        if (err) setError(err)
      } else {
        await saveContentToFile(res.content, item.file)
      }
    } catch (e) {
      setError(String(e))
    }
  }

  return (
    <div className="relative flex items-center gap-2">
      {error && <span role="alert" className="text-caption text-red-400 truncate max-w-[16rem]" title={error}>{error}</span>}
      <button
        type="button"
        onClick={() => setOpen(o => !o)}
        className="flex items-center gap-1.5 rounded border border-[var(--color-button-border)] px-2 py-1 text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
      >
        <Download size={12} aria-hidden /> Export report
      </button>
      {open && (
        <div className="absolute right-0 top-full mt-1 z-50 min-w-[9rem] rounded border border-[var(--color-border)] bg-[var(--color-card)] shadow-lg py-1 text-xs">
          {EXPORTS.map(item => (
            <button key={item.format} type="button" onClick={() => run(item)} className="w-full text-left px-3 py-1.5 hover:bg-[var(--color-muted)]">
              {item.label}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

function SpecHealth({ issues }: { issues: SpecIssue[] }) {
  if (issues.length === 0) return null
  const errors = issues.filter(i => i.severity === 'error').length
  return (
    <details open={errors > 0} role="region" aria-label="Spec health" className="rounded bg-amber-500/10 px-4 py-3 text-xs">
      <summary data-testid="spec-health" className="cursor-pointer font-medium text-amber-400">
        The spec itself has {issues.length} problem{issues.length === 1 ? '' : 's'}{errors > 0 ? ` (${errors} to fix first)` : ''}: response violations blame the server for what the spec got wrong
      </summary>
      <ul className="mt-2 flex flex-col gap-2">
        {issues.map((i, k) => (
          <li key={k}>
            <p><span className={i.severity === 'error' ? 'text-red-400' : 'text-amber-400'}>{i.severity}</span> <span className="font-mono text-[var(--color-muted-foreground)]">{i.check}</span> {i.what}</p>
            <WhyFix why={i.why} fix={i.fix} />
          </li>
        ))}
      </ul>
    </details>
  )
}

// The baseline writes a path as the spec does ({id}); an operation may carry its placeholder ({{id}}).
const specStyle = (operation: string) => operation.replace(/\{\{(.*?)\}\}/g, '{$1}')

type BaselineView = 'all' | 'new' | 'known' | 'fixed'

// The baseline as filters on the failures: all of them, or only the new, known or fixed violations.
function BaselineFilters({ b, failures, keys, onSelect, children }: {
  b: ConformBaseline
  failures: number
  keys: string[]
  onSelect: (key: string) => void
  children: React.ReactNode
}) {
  const [view, setView] = useState<BaselineView>('all')
  const chips: { id: BaselineView; label: string; count: number }[] = [
    { id: 'all', label: 'All failures', count: failures },
    { id: 'new', label: 'New', count: b.new.length },
    { id: 'known', label: 'Known', count: b.known.length },
    { id: 'fixed', label: 'Fixed', count: b.fixed.length },
  ]
  return (
    <div role="region" aria-label="Baseline" className="flex flex-col gap-2 text-xs">
      <div role="group" aria-label="Against the baseline" data-testid="baseline-summary" className="flex flex-wrap items-center gap-1.5">
        {chips.map(c => (
          <button
            key={c.id}
            type="button"
            aria-pressed={view === c.id}
            onClick={() => setView(c.id)}
            className={cn('rounded border px-2 py-0.5 text-caption font-medium', view === c.id ? 'border-[var(--color-accent)] bg-[var(--color-muted)]' : 'border-[var(--color-button-border)] hover:bg-[var(--color-muted)]', c.id === 'new' && c.count > 0 && 'text-red-400')}
          >
            {c.label} {c.count}
          </button>
        ))}
      </div>
      {view === 'all' ? children : (
        <ul className="flex flex-col gap-1">
          {b[view].map((v, i) => {
            const key = keys.find(k => specStyle(k) === v.operation)
            const row = (
              <>
                <span className="font-mono font-semibold shrink-0">{v.operation}</span>
                {v.check && <span className="font-mono shrink-0 text-[var(--color-muted-foreground)]">{v.check}</span>}
                {v.where && <span className="font-mono shrink-0 text-[var(--color-muted-foreground)]">{v.where}</span>}
                <span className="min-w-0 flex-1 break-words">{v.summary}</span>
              </>
            )
            return (
              <li key={i}>
                {key && view !== 'fixed'
                  ? <button type="button" onClick={() => onSelect(key)} className="w-full flex flex-wrap items-baseline gap-2 rounded bg-[var(--color-section)] px-3 py-2 text-left hover:bg-[var(--color-muted)]">{row}</button>
                  : <div className="flex flex-wrap items-baseline gap-2 rounded bg-[var(--color-section)] px-3 py-2">{row}</div>}
              </li>
            )
          })}
          {b[view].length === 0 && <li className="px-3 py-2 text-[var(--color-muted-foreground)]">No {view} violations.</li>}
        </ul>
      )}
      {view === 'fixed' && b.fixed.length > 0 && <p className="text-caption text-[var(--color-muted-foreground)]">Fixed violations stay in the baseline until you record it again.</p>}
      {b.legacy && <p className="text-caption text-amber-400">This baseline uses the old format (written by clrsig 0.8.9 or earlier). It still works; recording a new baseline upgrades it.</p>}
    </div>
  )
}

// A choice made in the Conformance sidebar; `id` changes with every click so the same choice can be made again.
export type ConformRequest = { id: number; specPath?: string; envPath?: string }

type Props = {
  onOpenCliBuilder?: (values: Record<string, string>) => void
  request?: ConformRequest | null
  // The spec and environment now chosen on the page, and the totals of the last run, for the sidebar.
  // Shows the Spec Report page for the chosen spec.
  onOpenSpecReport?: (specPath: string) => void
}

export function ConformanceTab({ onOpenCliBuilder, request, onOpenSpecReport }: Props) {
  const [ctx, setCtx] = useState<ConformContext | null>(null)
  const [loadError, setLoadError] = useState('')
  const [specPath, setSpecPath] = useState('')
  // a spec given by address: what is typed, and whether the address is being chosen. specPath takes
  // it only when the user asks for it to be read.
  const [byAddress, setByAddress] = useState(false)
  const [address, setAddress] = useState('')
  const [info, setInfo] = useState<ConformSpecInfo | null>(null)
  const [baseUrl, setBaseUrl] = useState('')
  const [envPath, setEnvPath] = useState('')
  const [allowWrites, setAllowWrites] = useState(false)
  const [confirmedRemote, setConfirmedRemote] = useState(false)
  const [tagsText, setTagsText] = useState('')
  const [pathsText, setPathsText] = useState('')
  const [timeoutText, setTimeoutText] = useState('')
  const [maxResponseText, setMaxResponseText] = useState('')
  const [pathLimitsText, setPathLimitsText] = useState('')
  const [varsText, setVarsText] = useState('')
  const [optionsOpen, setOptionsOpen] = useState(false)
  const [negative, setNegative] = useState(false)
  const [failFast, setFailFast] = useState(false)
  const [failOnWarning, setFailOnWarning] = useState(false)
  const [setupPath, setSetupPath] = useState('')
  const [baselinePath, setBaselinePath] = useState('')
  const [confirmRecord, setConfirmRecord] = useState(false)
  const [recorded, setRecorded] = useState<RecordedBaseline | null>(null)
  const [recordCoverage, setRecordCoverage] = useState(false)
  const [running, setRunning] = useState(false)
  const [progress, setProgress] = useState<ConformProgress | null>(null)
  const [output, setOutput] = useState<ConformRunOutput | null>(null)
  // the spec of the run shown, which the dropdown may have left since
  const [ranSpec, setRanSpec] = useState('')
  const [formOpen, setFormOpen] = useState(true)
  const [selectedKey, setSelectedKey] = useState<string | null>(null)

  const [defaultsApplied, setDefaultsApplied] = useState(false)
  const [defaultsNote, setDefaultsNote] = useState('')
  const pendingBaseUrl = useRef('')

  const [appliedRequest, setAppliedRequest] = useState<ConformRequest | null>(null)
  if ((request ?? null) !== appliedRequest) {
    setAppliedRequest(request ?? null)
    if (request) {
      if (request.specPath !== undefined) { setSpecPath(request.specPath); setByAddress(false) }
      if (request.envPath !== undefined) setEnvPath(request.envPath)
    }
  }



  useEffect(() => {
    getConformContext().then(setCtx).catch(e => setLoadError(String(e)))
  }, [])

  // The workspace's clrsig.yaml chooses the starting point, once. It never turns on writes.
  useEffect(() => {
    if (!ctx || defaultsApplied) return
    setDefaultsApplied(true)
    const d = ctx.projectDefaults
    if (!d?.found) return
    const parts: string[] = []
    if (d.applied?.length) parts.push(`Starting values from ${d.file ?? 'clrsig.yaml'}: ${d.applied.join(', ')}.`)
    else if (d.note) parts.push(`${d.file ?? 'clrsig.yaml'} was found but gave nothing.`)
    if (d.note) parts.push(d.note + '.')
    setDefaultsNote(parts.join(' '))
    // a file the scan does not list is taken too, but only one inside the workspace
    if (!specPath && d.specPath && !isAddress(d.specPath) && (ctx.specs.some(f => f.path === d.specPath) || d.specPath.startsWith(ctx.workspace))) {
      pendingBaseUrl.current = d.baseUrl ?? ''
      setSpecPath(d.specPath)
    } else if (!specPath && d.specPath && isAddress(d.specPath)) {
      // filled in, not read: opening a workspace must not send a request by itself
      pendingBaseUrl.current = d.baseUrl ?? ''
      setByAddress(true)
      setAddress(d.specPath)
    }
    if (!envPath && d.environmentPath && ctx.environments.some(f => f.path === d.environmentPath)) setEnvPath(d.environmentPath)
    if (d.tags?.length) setTagsText(d.tags.join(', '))
    if (d.paths?.length) setPathsText(d.paths.join(', '))
    if (d.negative) setNegative(true)
    if (d.failOnWarning) setFailOnWarning(true)
    if (d.setupPath && (ctx.scenarios ?? []).some(f => f.path === d.setupPath)) setSetupPath(d.setupPath)
    if (d.baselinePath && (ctx.baselines ?? []).some(f => f.path === d.baselinePath)) setBaselinePath(d.baselinePath)
    if (d.requestTimeoutMs > 0) setTimeoutText(String(d.requestTimeoutMs))
    if (d.maxResponseTimeMs > 0) setMaxResponseText(String(d.maxResponseTimeMs))
    if (d.maxResponseTimeFor?.length) setPathLimitsText(d.maxResponseTimeFor.join('\n'))
    if (d.tags?.length || d.paths?.length || d.negative || d.failOnWarning || d.requestTimeoutMs > 0 || d.maxResponseTimeMs > 0 || d.maxResponseTimeFor?.length || d.setupPath || d.baselinePath) setOptionsOpen(true)
  }, [ctx]) // eslint-disable-line react-hooks/exhaustive-deps

  // the main spec set or changed while the page is open: taken when nothing else was chosen
  const main = useMainSpec(ctx?.workspace)
  const lastMain = useRef<string | null>(null)
  useEffect(() => {
    if (!main) return
    const before = lastMain.current
    lastMain.current = main.spec
    // the first reading is the start, which clrsig.yaml's own values already cover
    if (before === null || before === main.spec || output || !main.spec) return
    const untouched = before !== '' && (specPath === before || (byAddress && address === before))
    if (!untouched && (specPath || byAddress)) return
    getConformContext().then(setCtx).catch(() => {})
    setByAddress(main.address)
    setAddress(main.address ? main.spec : '')
    setSpecPath(main.address ? '' : main.spec)
  }, [main]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!running) return
    return onConformanceProgress(setProgress)
  }, [running])

  useEffect(() => {
    setOutput(null)
    setFormOpen(true)
    setSelectedKey(null)
    setConfirmedRemote(false)
    if (!specPath) { setInfo(null); setBaseUrl(''); return }
    let current = true
    inspectConformSpec(specPath).then(i => {
      if (!current) return
      setInfo(i)
      setBaseUrl(pendingBaseUrl.current || i.serverUrl)
      pendingBaseUrl.current = ''
    }).catch(e => current && setInfo({ title: '', version: '', serverUrl: '', reads: 0, writes: 0, error: String(e) }))
    return () => { current = false }
  }, [specPath])

  if (loadError) return <div className="p-6 text-sm text-red-400" role="alert">Could not load the page: {loadError}</div>
  if (!ctx) return <div className="p-6 text-sm text-[var(--color-muted-foreground)]">Loading…</div>

  const selectedOp = output?.operations.find(o => opKey(o) === selectedKey) ?? null
  const folded = !!output && !output.error && !formOpen
  const remote = baseUrl !== '' && !isLocalUrl(baseUrl)
  const writes = info?.writes ?? 0
  const reads = info?.reads ?? 0
  const filtered = splitList(tagsText).length > 0 || splitList(pathsText).length > 0
  const timeoutMs = Number.parseInt(timeoutText, 10)
  const timeoutBad = timeoutText !== '' && !(timeoutMs > 0)
  const maxResponseMs = Number.parseInt(maxResponseText, 10)
  const maxResponseBad = maxResponseText !== '' && !(maxResponseMs > 0)
  const pathLimits = parsePathLimits(pathLimitsText)
  const parsedVars = parseVars(varsText)
  const canRun = !timeoutBad && !maxResponseBad && pathLimits.bad.length === 0 && parsedVars.bad.length === 0 && !!specPath && !info?.error && baseUrl.trim() !== '' && (!remote || confirmedRemote) && !running

  const sep = ctx.workspace.includes('\\') ? '\\' : '/'
  const recordPath = baselinePath || `${ctx.workspace}${sep}conform-baseline.yaml`
  const baselineExists = (ctx.baselines ?? []).some(f => f.path === recordPath)
  const recordLabel = (ctx.baselines ?? []).find(f => f.path === recordPath)?.label ?? recordPath.slice(ctx.workspace.length + 1)

  const addressShown = byAddress || isAddress(specPath)
  async function chooseFile() {
    try {
      const file = await pickSpecFile()
      if (file.error) setInfo({ title: '', version: '', serverUrl: '', reads: 0, writes: 0, error: file.error })
      else if (file.path) { setByAddress(false); setSpecPath(file.path) }
    } catch (e) {
      setInfo({ title: '', version: '', serverUrl: '', reads: 0, writes: 0, error: String(e) })
    }
  }
  const readAddress = () => {
    if (!isAddress(address.trim())) return
    setSpecPath(address.trim())
    setByAddress(true)
  }

  async function record() {
    setConfirmRecord(false)
    try {
      const r = await recordConformBaseline(recordPath)
      setRecorded(r)
      if (!r.error) {
        setCtx(await getConformContext())
        setBaselinePath(r.path)
      }
    } catch (e) {
      setRecorded({ path: recordPath, violations: 0, replaced: false, error: String(e) })
    }
  }

  async function run() {
    setRunning(true)
    setProgress(null)
    setOutput(null)
    setRecorded(null)
    setRanSpec(specPath)
    setConfirmRecord(false)
    setSelectedKey(null)
    try {
      const result = await runConformance({
        specPath, baseUrl, envPath, allowWrites, confirmedRemote,
        tags: splitList(tagsText), paths: splitList(pathsText), negative, failFast, failOnWarning, setupScenario: setupPath, baselinePath,
        timeoutMs: timeoutBad || !timeoutText ? 0 : timeoutMs,
        maxResponseTimeMs: maxResponseBad || !maxResponseText ? 0 : maxResponseMs,
        maxResponseTimeFor: pathLimits.lines,
        recordCoverage: recordCoverage && !filtered,
        vars: parsedVars.vars,
      })
      setOutput(result)
      if (!result.error) setFormOpen(false)
    } catch (e) {
      setOutput({ error: String(e), specTitle: '', baseUrl, writes: allowWrites, durationMs: 0, operations: [], total: 0, covered: 0, notCovered: 0, passing: 0, failing: 0, probes: [], warnings: [] })
    } finally {
      setRunning(false)
    }
  }

  return (
    <div className="@container flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-8 pt-6 pb-2 flex items-start gap-3">
        <div className="flex-1 min-w-0">
          <PageHeader purpose={HEADING.conformance} title="Check an API against its spec" />
          {defaultsNote && !(output && !output.error) && <p data-testid="project-defaults-note" className="mt-1 text-caption text-sky-400">{defaultsNote}</p>}
        </div>
        {onOpenCliBuilder && (
          <button
            type="button"
            onClick={() => onOpenCliBuilder(cliValues({
              specPath, baseUrl, envPath, activeEnvironment: ctx.activeEnvironment ?? '',
              tags: splitList(tagsText), paths: splitList(pathsText), negative, failFast, failOnWarning, setupPath, timeoutText, maxResponseText, allowWrites, recordCoverage,
            }))}
            title="Open the CLI Command Builder with the choices on this page"
            className="shrink-0 flex items-center gap-1.5 rounded border border-[var(--color-button-border)] px-2 py-1 text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
          >
            <Terminal size={12} aria-hidden /> Get CLI command
          </button>
        )}
        {/* what it runs against, and the button that runs it */}
        <select id="conf-env" aria-label="Environment" value={envPath} onChange={e => setEnvPath(e.target.value)} className={cn(inputClass, 'w-auto min-w-[10rem] max-w-[14rem] shrink-0')}>
          <option value="">Active environment</option>
          {ctx.environments.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
        </select>
        <div className="shrink-0">
          {!running ? (
            <button
              type="button"
              disabled={!canRun}
              onClick={run}
              className={cn(primaryButtonCls, 'flex items-center gap-1.5 px-3 py-1.5 text-xs')}
            >
              <Play size={12} aria-hidden /> {output && !output.error ? 'Run again' : 'Run conformance check'}
            </button>
          ) : (
            <button
              type="button"
              onClick={() => cancelConformance()}
              className="flex items-center gap-1.5 rounded border border-[var(--color-button-border)] px-3 py-1.5 text-xs font-medium hover:bg-[var(--color-muted)]"
            >
              <Square size={12} aria-hidden /> Cancel
            </button>
          )}
        </div>
      </div>

      <div className="flex flex-col @3xl:flex-row flex-1 min-h-0 overflow-y-auto @3xl:overflow-hidden">
      <div className="shrink-0 @3xl:shrink @3xl:flex-1 min-w-0 @3xl:overflow-y-auto px-8 py-6 flex flex-col gap-6">
        {!folded && (
          <>
        <div className="grid gap-5 sm:grid-cols-2">
          <div className="flex flex-col gap-1">
            <label htmlFor="conf-spec" className="text-xs font-medium">Spec <span className="text-red-400">*</span></label>
            <select
              id="conf-spec"
              value={addressShown ? ADDRESS : specPath}
              onChange={e => {
                const chosen = e.target.value
                setByAddress(chosen === ADDRESS)
                if (chosen !== ADDRESS) { setSpecPath(chosen); return }
                // what was there before comes back, so choosing something else loses nothing
                setAddress(a => a || (isAddress(specPath) ? specPath : main?.address ? main.spec : ''))
                setSpecPath('')
              }}
              className={inputClass}
            >
              <option value="">Choose a spec…</option>
              {ctx.specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
              {!addressShown && specPath && !ctx.specs.some(f => f.path === specPath) && <option value={specPath}>{specPath}</option>}
              <option value={ADDRESS}>Web address…</option>
            </select>
            <button type="button" onClick={() => void chooseFile()} className="self-start rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]">Choose file…</button>
            {addressShown && (
              <div className="flex gap-2">
                <input
                  aria-label="Web address of the spec"
                  value={address || (isAddress(specPath) ? specPath : '')}
                  onChange={e => { setAddress(e.target.value); setSpecPath('') }}
                  onKeyDown={e => { if (e.key === 'Enter') readAddress() }}
                  placeholder="https://example.com/openapi.json"
                  spellCheck={false}
                  className={cn(inputClass, 'flex-1 min-w-0 font-mono')}
                />
                <button type="button" onClick={readAddress} disabled={!isAddress(address.trim())} className="shrink-0 rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50">Read spec</button>
              </div>
            )}
            {ctx.specs.length === 0 && !addressShown && (
              <p className="text-caption text-[var(--color-muted-foreground)]">No OpenAPI spec was found in this workspace. Import one from the Requests panel.</p>
            )}
            <LargeSpecsNote names={ctx.specsTooLarge} leftOut={ctx.specsLeftOut} />
            {info?.error && <p role="alert" className="text-caption text-red-400">{info.error}</p>}
            <ViewSpecButton load={() => viewSpec({ specPath })} disabled={!specPath} className="self-start" />
            {specPath && onOpenSpecReport && (
              <button type="button" onClick={() => onOpenSpecReport(specPath)} className="self-start text-caption underline text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]">
                Spec report
              </button>
            )}
          </div>

          <div className="flex flex-col gap-1 sm:col-span-2">
            <label htmlFor="conf-base" className="text-xs font-medium">Base URL{info && !info.serverUrl && <span className="text-red-400"> *</span>}</label>
            <input id="conf-base" value={baseUrl} onChange={e => { setBaseUrl(e.target.value); setConfirmedRemote(false) }} placeholder="http://localhost:8120" className={cn(inputClass, 'font-mono')} />
            <p className="text-caption text-[var(--color-muted-foreground)]">
              {!info ? 'Choose a spec first; the address starts as the first server it declares.'
                : info.serverUrl ? 'Starts as the first server in the spec; change it to test another deployment.'
                : 'The spec declares no server, so enter the address to test.'}
            </p>
          </div>
        </div>

        {info && !info.error && <SpecHealth issues={info.lint ?? []} />}

        {remote && (
          <label className="flex items-start gap-2 rounded bg-amber-500/10 p-4 text-xs cursor-pointer">
            <input type="checkbox" checked={confirmedRemote} onChange={e => setConfirmedRemote(e.target.checked)} className="mt-0.5" />
            <span>
              <span className="font-semibold text-amber-400"><AlertTriangle size={12} className="inline -mt-0.5 mr-1" aria-hidden />This address is not on your computer.</span>{' '}
              Requests will go to <span className="font-mono">{baseUrl}</span>. I confirm I may test it.
            </span>
          </label>
        )}

        <div className="flex flex-col gap-1">
          <label className="flex items-center gap-2 text-xs cursor-pointer">
            <input type="checkbox" checked={allowWrites} onChange={e => setAllowWrites(e.target.checked)} />
            <span className="font-medium">Also send write requests (POST, PUT, PATCH, DELETE)</span>
          </label>
          <p data-testid="conform-send-note" className={cn('text-caption', allowWrites && writes > 0 ? 'text-amber-400' : 'text-[var(--color-muted-foreground)]')}>
            {!specPath
              ? 'By default only read requests (GET, HEAD) are sent.'
              : allowWrites
                ? `Will send ${reads} read and ${writes} write request${writes === 1 ? '' : 's'}. Writes can create, change or delete data.`
                : `Will send ${reads} read request${reads === 1 ? '' : 's'}. ${writes} write operation${writes === 1 ? ' is' : 's are'} skipped.`}
          </p>
        </div>

        <details
          open={optionsOpen}
          onToggle={e => setOptionsOpen((e.currentTarget as HTMLDetailsElement).open)}
          className="rounded bg-[var(--color-section)] px-4 py-3"
        >
          <summary className="cursor-pointer text-xs font-medium">Options</summary>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-setup" className="text-xs font-medium">Run a scenario first</label>
            <select id="conf-setup" value={setupPath} onChange={e => setSetupPath(e.target.value)} className={inputClass}>
              <option value="">None</option>
              {(ctx.scenarios ?? []).map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
            <p className="text-caption text-[var(--color-muted-foreground)]">
              Usually a login. What its steps extract (a token, an id) is available to the generated requests as {'{{name}}'}, so secured operations are sent. If it fails, the check does not start.
            </p>
          </div>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-baseline" className="text-xs font-medium">Baseline</label>
            <select id="conf-baseline" value={baselinePath} onChange={e => setBaselinePath(e.target.value)} className={inputClass}>
              <option value="">None</option>
              {(ctx.baselines ?? []).map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
            <p className="text-caption text-[var(--color-muted-foreground)]">
              Violations recorded in the baseline are accepted and only new ones fail the run, so an API with known problems can adopt the check and improve gradually. After a run, <strong>Record as baseline</strong> saves its violations.
            </p>
          </div>
          <div className="mt-3 grid gap-3 sm:grid-cols-3">
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-tags" className="text-xs font-medium">Tags</label>
              <input id="conf-tags" value={tagsText} onChange={e => setTagsText(e.target.value)} placeholder="users, orders" className={inputClass} />
              <p className="text-caption text-[var(--color-muted-foreground)]">Only operations with one of these OpenAPI tags.</p>
            </div>
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-paths" className="text-xs font-medium">Path prefixes</label>
              <input id="conf-paths" value={pathsText} onChange={e => setPathsText(e.target.value)} placeholder="/users, /orders" className={cn(inputClass, 'font-mono')} />
              <p className="text-caption text-[var(--color-muted-foreground)]">Only paths that start with one of these.</p>
            </div>
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-timeout" className="text-xs font-medium">Request timeout (ms)</label>
              <input id="conf-timeout" value={timeoutText} onChange={e => setTimeoutText(e.target.value)} placeholder="10000" inputMode="numeric" className={cn(inputClass, 'font-mono')} />
              {timeoutBad && <p role="alert" className="text-caption text-red-400">Enter a number above 0, or leave empty.</p>}
            </div>
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-max-response" className="text-xs font-medium">Slowest acceptable response (ms)</label>
              <input id="conf-max-response" value={maxResponseText} onChange={e => setMaxResponseText(e.target.value)} placeholder="no limit" inputMode="numeric" className={cn(inputClass, 'font-mono')} />
              {maxResponseBad
                ? <p role="alert" className="text-caption text-red-400">Enter a number above 0, or leave empty.</p>
                : <p className="text-caption text-[var(--color-muted-foreground)]">A slower operation fails; its response is still compared with the spec. Leave a margin.</p>}
            </div>
          </div>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-path-limits" className="text-xs font-medium">Response-time limits for paths</label>
            <textarea
              id="conf-path-limits" value={pathLimitsText} onChange={e => setPathLimitsText(e.target.value)}
              rows={2} placeholder="/reports=2000" spellCheck={false} className={cn(inputClass, 'font-mono')}
            />
            {pathLimits.bad.length > 0
              ? <p role="alert" className="text-caption text-red-400">Use /path-prefix=ms, tag:name=ms or GET /path=ms, one per line: {pathLimits.bad.join(', ')}</p>
              : <p className="text-caption text-[var(--color-muted-foreground)]">One per line: /prefix=ms, tag:name=ms or GET /path=ms. An operation wins over a path prefix, and a prefix over tags; the strictest tag holds. Each wins over the limit above; 0 turns it off. Not carried into Get CLI command.</p>}
          </div>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-vars" className="text-xs font-medium">Variable overrides</label>
            <textarea
              id="conf-vars"
              value={varsText}
              onChange={e => setVarsText(e.target.value)}
              rows={3}
              placeholder={'id=1\nname=Lamp'}
              spellCheck={false}
              className={cn(inputClass, 'font-mono resize-y')}
            />
            <p className="text-caption text-[var(--color-muted-foreground)]">
              One name=value per line. They replace or add environment variables for this run only; nothing is saved. They are not part of Get CLI command (add <span className="font-mono">--var name=value</span> yourself). Do not put secrets here.
            </p>
            {parsedVars.bad.length > 0 && (
              <p role="alert" className="text-caption text-red-400">Each line must look like name=value: {parsedVars.bad[0]}</p>
            )}
          </div>
          <div className="mt-3 flex flex-col gap-2">
            <label className="flex items-start gap-2 text-xs cursor-pointer">
              <input type="checkbox" checked={negative} onChange={e => setNegative(e.target.checked)} className="mt-0.5" />
              <span><span className="font-medium">Also run negative probes</span> — send malformed or unauthorized requests that the server should reject.</span>
            </label>
            <label className="flex items-center gap-2 text-xs cursor-pointer">
              <input type="checkbox" checked={failFast} onChange={e => setFailFast(e.target.checked)} />
              <span className="font-medium">Stop after the first failure</span>
            </label>
            <label className="flex items-start gap-2 text-xs cursor-pointer">
              <input type="checkbox" checked={failOnWarning} onChange={e => setFailOnWarning(e.target.checked)} className="mt-0.5" />
              <span><span className="font-medium">Fail on warnings</span> — a warning is always shown; with this on it also fails the run, like <code>--fail-on warning</code>.</span>
            </label>
            <label className={cn('flex items-start gap-2 text-xs', filtered ? 'opacity-50' : 'cursor-pointer')}>
              <input type="checkbox" checked={recordCoverage && !filtered} disabled={filtered} onChange={e => setRecordCoverage(e.target.checked)} className="mt-0.5" />
              <span>
                <span className="font-medium">Add this run to Coverage</span> — operations that got a response are counted.
                {filtered && ' Not available while tags or path prefixes are set.'}
              </span>
            </label>
          </div>
        </details>
          </>
        )}

        {folded && (
          <div data-testid="conform-run-summary" className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
            <span className="font-medium">{ctx.specs.find(f => f.path === specPath)?.label ?? specPath}</span>
            <span aria-hidden className="text-[var(--color-muted-foreground)]">·</span>
            <span>{envPath ? (ctx.environments.find(f => f.path === envPath)?.label ?? envPath) : `Active environment${ctx.activeEnvironment ? ` (${ctx.activeEnvironment})` : ''}`}</span>
            <span aria-hidden className="text-[var(--color-muted-foreground)]">·</span>
            <span className="font-mono">{baseUrl}</span>
            <span aria-hidden className="text-[var(--color-muted-foreground)]">·</span>
            <span className={allowWrites ? 'font-medium text-amber-400' : ''}>{allowWrites ? 'reads and writes' : 'read requests only'}</span>
            <button type="button" onClick={() => setFormOpen(true)} className="rounded border border-[var(--color-button-border)] px-2 py-0.5 text-caption hover:bg-[var(--color-muted)]">Change what is checked</button>
          </div>
        )}

        <div className="flex items-center gap-2 empty:hidden">
          {running && (
            <div className="flex items-center gap-2 min-w-0 text-xs text-[var(--color-muted-foreground)]">
              <progress
                aria-label="Conformance run progress"
                value={progress?.done ?? 0}
                max={progress?.total || 1}
                className="w-32 h-1.5 shrink-0 accent-[var(--color-accent)]"
              />
              <span data-testid="conform-progress" className="truncate">
                {progress ? `${progress.done} of ${progress.total} · ${progress.operation}` : 'Starting…'}
              </span>
            </div>
          )}
        </div>

        {output?.error && <p role="alert" className="text-xs text-red-400">{output.error}</p>}

        {output?.setupNote && !output.error && (
          <p data-testid="conform-setup-note" className="text-caption text-[var(--color-muted-foreground)]">{output.setupNote}</p>
        )}

        {output && output.warnings?.length > 0 && (
          <ul aria-label="Environment warnings" className="rounded bg-amber-500/10 p-4 text-xs text-amber-400">
            {output.warnings.map((w, i) => <li key={i}>{w}</li>)}
          </ul>
        )}

        {output && !output.error && (
          <section aria-label="Conformance results" className="flex flex-col gap-6">
            {(() => {
              const problems = output.operations.filter(o => o.status === 'failed' || o.status === 'error' || o.status === 'blocked')
              const blocked = problems.filter(o => o.status === 'blocked').length
              const missing = output.missingValues ?? []
              const passed = output.operations.filter(o => o.status === 'passed')
              const notRun = output.operations.filter(o => o.status === 'skipped')
              const kinds = new Map<string, number>()
              for (const op of problems) {
                for (const kind of new Set((op.findings ?? []).map(f => f.kind))) kinds.set(kind, (kinds.get(kind) ?? 0) + 1)
              }
              const noAnswer = problems.filter(o => o.status === 'error').length
              const broken = problems.length - blocked - noAnswer
              const accepted = !!output.baseline && !output.failed && problems.length > 0
              // A run that judged nothing is not a pass, whatever the counts of problems say.
              const nothingChecked = output.outcome === 'nothing-checked'
              let headline: string
              if (nothingChecked) {
                headline = 'Nothing was checked, so this run proves nothing'
              } else if (problems.length === 0) {
                const withWarnings = passed.filter(o => (o.warnings ?? 0) > 0).length
                headline = `All ${passed.length} checked operations match the spec` + (withWarnings > 0 ? `, ${withWarnings} with warnings` : '')
              } else if (output.covered === 0 && noAnswer > 0) {
                headline = `No operation was reached: is the server running at ${output.baseUrl}?`
              } else if (broken === 0 && noAnswer === 0) {
                headline = `${blocked} of ${output.total} operations could not be checked`
              } else {
                const parts: string[] = []
                if (broken > 0) parts.push(`${broken} of ${output.total} operations break the spec`)
                if (noAnswer > 0) parts.push(`${noAnswer} got no answer`)
                if (blocked > 0) parts.push(`${blocked} could not be checked`)
                headline = parts.join(', ')
              }
              return (
                <>
                  <div>
                    <Verdict testId="conform-headline" tone={accepted || nothingChecked ? 'warn' : problems.length > 0 || output.failed ? 'bad' : 'good'}>
                      {headline}{accepted ? ' (all known to the baseline)' : ''}
                    </Verdict>
                    {notRun.length > 0 && (
                      <p data-testid="conform-skipped" className="mt-1 text-caption text-[var(--color-muted-foreground)]">
                        {notRun.length} skipped (not sent: read-only mode or a filter left them out)
                      </p>
                    )}
                    {kinds.size > 0 && (
                      <p className="mt-1 flex flex-wrap gap-1.5 text-caption">
                        <span className="text-[var(--color-muted-foreground)]">Why they fail:</span>
                        {[...kinds].map(([kind, n]) => (
                          <span key={kind} className="rounded bg-[var(--color-section)] px-1.5 py-0.5">{KIND_LABEL[kind] ?? kind} × {n}</span>
                        ))}
                      </p>
                    )}
                  </div>

                  {missing.length > 0 && (
                    <div role="region" aria-label="Missing values" className="rounded bg-amber-500/10 p-4 text-xs">
                      <p className="font-semibold text-amber-400">
                        {output.blockedOperations ?? blocked} {(output.blockedOperations ?? blocked) === 1 ? 'operation was' : 'operations were'} not sent: no value for {missing.map(m => `{{${m}}}`).join(', ')}
                      </p>
                      <p className="mt-1">Nothing was compared for them, so they are not counted as passing. Add the values to the environment, or give them under Options → Variable overrides.</p>
                      <button
                        type="button"
                        onClick={() => {
                          const have = new Set(parseVars(varsText).vars.map(v => v.slice(0, v.indexOf('=')).trim()))
                          const lines = missing.filter(m => !have.has(m)).map(m => `${m}=`)
                          if (lines.length) setVarsText(t => (t.trim() ? t.replace(/\n*$/, '\n') : '') + lines.join('\n'))
                          setOptionsOpen(true)
                          setFormOpen(true)
                        }}
                        className="mt-2 rounded border border-amber-500/50 px-2 py-1 text-xs hover:bg-amber-500/20"
                      >
                        Add these to Variable overrides
                      </button>
                    </div>
                  )}

                  {(() => {
                    const list = problems.length > 0 && (
                    <div role="region" aria-label="Problems">
                      <ul className="flex flex-col gap-1">
                        {problems.map(op => {
                          const key = opKey(op)
                          return (
                            <li key={key}>
                              <button
                                type="button"
                                aria-pressed={selectedKey === key}
                                aria-label={`${key}: ${oneLineReason(op)}`}
                                onClick={() => setSelectedKey(k => (k === key ? null : key))}
                                className={cn('w-full flex items-baseline gap-2 rounded px-3 py-2 text-left text-xs hover:bg-[var(--color-muted)]', selectedKey === key ? 'bg-[var(--color-muted)]' : 'bg-red-500/10')}
                              >
                                <span className={cn(sectionCaptionTypeCls, 'w-20 shrink-0 text-red-400')}>{op.status === 'error' ? 'No answer' : op.status === 'blocked' ? (op.notFound ? 'Not checked' : 'Not sent') : 'Failed'}</span>
                                <span className="font-mono font-semibold shrink-0">{op.method}</span>
                                <span className="font-mono shrink-0 max-w-[40%] truncate">{shownPath(op)}</span>
                                <span className="min-w-0 flex-1 truncate text-[var(--color-muted-foreground)]">{oneLineReason(op)}</span>
                              </button>
                            </li>
                          )
                        })}
                      </ul>
                    </div>
                  )
                    return output.baseline
                      ? <BaselineFilters b={output.baseline} failures={problems.length} keys={output.operations.map(opKey)} onSelect={setSelectedKey}>{list}</BaselineFilters>
                      : list
                  })()}

                  {passed.length > 0 && (
                    <details open={problems.length === 0} role="region" aria-label="Passing operations" className="rounded bg-[var(--color-section)] px-4 py-3">
                      <summary className="cursor-pointer text-xs font-semibold text-emerald-400">Passing ({passed.length})</summary>
                      <ul className="mt-2 text-xs">
                        {passed.map(op => (
                          <li key={`${op.method} ${shownPath(op)}`} className="flex flex-wrap gap-2 border-b border-[var(--color-border)] py-1 last:border-0">
                            <span className="font-mono font-semibold w-14 shrink-0">{op.method}</span>
                            <span className="font-mono flex-1 min-w-0 break-all">{shownPath(op)}</span>
                            {(op.warnings ?? 0) > 0 && (
                              <span data-testid="op-warnings" className="shrink-0 text-amber-400">⚠ {op.warnings} {op.warnings === 1 ? 'warning' : 'warnings'}</span>
                            )}
                            <span className="font-mono text-[var(--color-muted-foreground)]">{op.statusCode} · {op.durationMs} ms</span>
                            {(op.warnings ?? 0) > 0 && (
                              <div className="basis-full mb-1 flex flex-col gap-1.5">
                                {(op.findings ?? []).filter(f => f.severity === 'warning').map((f, i) => <FindingView key={i} f={f} context={`${op.method} ${shownPath(op)}`} />)}
                              </div>
                            )}
                          </li>
                        ))}
                      </ul>
                    </details>
                  )}

                  {notRun.length > 0 && (
                    <details role="region" aria-label="Not run" className="rounded bg-[var(--color-section)] px-4 py-3">
                      <summary className="cursor-pointer text-xs font-semibold text-[var(--color-muted-foreground)]">Not run ({notRun.length})</summary>
                      <ul className="mt-2 text-xs">
                        {notRun.map(op => (
                          <li key={`${op.method} ${shownPath(op)}`} className="flex gap-2 border-b border-[var(--color-border)] py-1 last:border-0">
                            <span className="font-mono font-semibold w-14 shrink-0">{op.method}</span>
                            <span className="font-mono flex-1 min-w-0 break-all">{shownPath(op)}</span>
                            <span className="text-[var(--color-muted-foreground)]">
                              {isWrite(op.method) && !output.writes ? 'write request, not sent' : 'left out by the tag or path filter'}
                            </span>
                          </li>
                        ))}
                      </ul>
                    </details>
                  )}
                </>
              )
            })()}

            {output.coverageNote && (
              <p data-testid="conform-coverage-note" className="text-caption text-[var(--color-muted-foreground)]">{output.coverageNote}</p>
            )}

            {output.probes.length > 0 && (
              <div role="region" aria-label="Negative probes" className="flex flex-col gap-1.5">
                <h2 className="text-xs font-semibold">Negative probes</h2>
                <p className="text-caption text-[var(--color-muted-foreground)]">
                  {output.probes.filter(p => p.status === 'rejected' && !p.warning).length} rejected as they should be,{' '}
                  <span className={output.probes.some(p => p.status === 'accepted') ? 'text-red-400' : ''}>
                    {output.probes.filter(p => p.status === 'accepted').length} accepted by the server
                  </span>{' '}
                  (it should have refused them).
                  {output.probes.some(p => p.status === 'rejected' && p.warning) && (
                    <span className="text-amber-400"> {output.probes.filter(p => p.status === 'rejected' && p.warning).length} refused, maybe for another reason.</span>
                  )}
                  {output.probes.some(p => p.status === 'not-checked') && (
                    <span className="text-amber-400"> {output.probes.filter(p => p.status === 'not-checked').length} not checked (rate limited).</span>
                  )}
                </p>
                <ul className="text-xs">
                  {output.probes.map((p, i) => (
                    <li key={i} className="flex gap-2 border-b border-[var(--color-border)] py-1">
                      <span className={cn('w-16 shrink-0 font-medium', p.status === 'accepted' || p.status === 'error' ? 'text-red-400' : p.warning ? 'text-amber-400' : p.status === 'rejected' ? 'text-emerald-400' : 'text-[var(--color-muted-foreground)]')}>{p.status === 'rejected' && p.warning ? 'warning' : p.status}</span>
                      <span className="font-mono shrink-0">{p.method} {p.path}</span>
                      <span className="text-[var(--color-muted-foreground)] min-w-0">{p.description}{p.statusCode > 0 ? ` (${p.statusCode})` : ''}{p.error ? `: ${p.error}` : ''}{p.warning && <span className="block text-amber-400">{p.warning}</span>}</span>
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </section>
        )}
      </div>

      <aside role="region" aria-label="Summary" className="@3xl:w-80 shrink-0 @3xl:overflow-y-auto bg-[var(--color-section)] p-6 flex flex-col gap-4">
        {/* nothing to record or export until a run has answered */}
        {output && !output.error && (
          <div className="flex items-center justify-end gap-2">
            <button
              type="button"
              disabled={filtered}
              title={filtered ? 'Not available while tags or path prefixes are set: a baseline from a limited run would drop the other operations' : 'Save the violations of this run as the baseline'}
              onClick={() => (baselineExists ? setConfirmRecord(true) : void record())}
              className="rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50"
            >
              Record as baseline
            </button>
            <ExportMenu />
          </div>
        )}
        {confirmRecord && (
          <div role="alertdialog" aria-label="Replace the baseline" className="rounded bg-amber-500/10 p-3 text-xs">
            <p>Replace <span className="font-mono">{recordLabel}</span> with the violations of this run? Entries for violations that are fixed now are dropped.</p>
            <div className="mt-2 flex gap-2">
              <button type="button" onClick={() => void record()} className="rounded border border-amber-500/50 px-2 py-0.5 hover:bg-amber-500/20">Replace</button>
              <button type="button" onClick={() => setConfirmRecord(false)} className="rounded border border-[var(--color-button-border)] px-2 py-0.5 hover:bg-[var(--color-muted)]">Cancel</button>
            </div>
          </div>
        )}
        {recorded && (
          <p data-testid="baseline-recorded" role="status" className={cn('text-caption', recorded.error ? 'text-red-400' : 'text-emerald-400')}>
            {recorded.error ? recorded.error : `Recorded ${recorded.violations} violation${recorded.violations === 1 ? '' : 's'} in ${recordLabel}${recorded.replaced ? ' (replaced the old file)' : ''}. Later runs can compare with it.`}
          </p>
        )}
        {recorded?.warning && (
          <p data-testid="baseline-warning" role="alert" className="text-caption text-amber-400">{recorded.warning}</p>
        )}
        {output && !output.error ? (
          <>
            <div className="grid grid-cols-2 gap-2">
              <Tile label="Checked" value={output.covered} total={output.total} tone="neutral" />
              <Tile label="Not checked" value={output.notCovered} total={output.total} tone="warn" />
              <Tile label="Passing" value={output.passing} total={output.total} tone="good" />
              <Tile label="Failing" value={output.failing} total={output.total} tone="bad" />
            </div>
            <p className="text-caption text-[var(--color-muted-foreground)]">
              {output.specTitle} at {output.baseUrl} · {output.writes ? 'reads and writes' : 'read requests only'} · {output.durationMs} ms
            </p>
          </>
        ) : (
          <p className="text-xs text-[var(--color-muted-foreground)]">
            After a run, the totals appear here: Checked, Not checked, Passing and Failing.
          </p>
        )}
        {selectedOp && (
          <section aria-label="Details" className="flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <h2 className="text-xs font-semibold">Details</h2>
              <button type="button" onClick={() => setSelectedKey(null)} aria-label="Close details" className="rounded border border-[var(--color-button-border)] px-2 py-0.5 text-caption hover:bg-[var(--color-muted)]">Close</button>
            </div>
            <ProblemCard op={selectedOp} specPath={ranSpec} />
          </section>
        )}
      </aside>
      </div>
    </div>
  )
}
