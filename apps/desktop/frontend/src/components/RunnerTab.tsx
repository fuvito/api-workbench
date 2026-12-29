import { EnvPicker } from '@/components/EnvPicker'
import { useEffect, useRef, useState } from 'react'
import { CheckCircle2, ChevronDown, ChevronRight, XCircle, Loader2, Play, Download } from 'lucide-react'
import { cn } from '@/lib/utils'
import { exportRunReport, saveContentToFile, openInSystemViewer } from '@/lib/bridge'
import type { RunReportFormat } from '@/lib/bridge'
import type { RunAllState } from '@/types'
import { primaryButtonCls, buttonCls } from '@/lib/styles'
import { PageHeader } from '@/components/PageHeader'
import { Verdict } from '@/components/Verdict'
import { HEADING } from '@/lib/purposes'

type RunnerTabProps = {
  runAllState: RunAllState | null
  onSelectScenario?: (path: string, name: string) => void
  onCancel?: () => void
  onDismiss?: () => void
  onRunAll?: () => void
  onNewScenario?: () => void
  onBrowseTemplates?: () => void
}

const EXPORTS: { format: RunReportFormat; label: string; file: string }[] = [
  { format: 'html', label: 'HTML report', file: '' },
  { format: 'junit', label: 'JUnit XML', file: 'run-results.xml' },
  { format: 'json', label: 'JSON', file: 'run-results.json' },
  { format: 'markdown', label: 'Markdown', file: 'run-results.md' },
  { format: 'text', label: 'Plain text', file: 'run-results.txt' },
]

// The reports are built by the Go core, the same renderers the CLI uses; this menu only saves or
// opens what comes back.
function ExportMenu({ paths }: { paths: string[] }) {
  const [open, setOpen] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    function onDown(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [open])

  async function run(item: (typeof EXPORTS)[number]) {
    setOpen(false)
    setError(null)
    try {
      const res = await exportRunReport(item.format, paths)
      if (res.error) {
        setError(res.error)
        return
      }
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
    <div ref={ref} className="relative flex items-center gap-2">
      {error && <span role="alert" className="text-caption text-red-400 max-w-[220px] truncate" title={error}>{error}</span>}
      <button
        type="button"
        onClick={() => setOpen(o => !o)}
        className="flex items-center gap-1.5 px-3 py-1 text-xs font-medium text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] border border-[var(--color-border)] rounded transition-colors"
      >
        <Download size={12} />
        Export report
      </button>
      {open && (
        <div className="absolute right-0 top-full mt-1 z-50 min-w-[150px] rounded border border-[var(--color-border)] bg-[var(--color-card)] shadow-lg py-1 text-xs">
          {EXPORTS.map(item => (
            <button
              key={item.format}
              type="button"
              onClick={() => run(item)}
              className="w-full text-left px-3 py-1.5 hover:bg-[var(--color-muted)] text-[var(--color-foreground)] transition-colors"
            >
              {item.label}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

export function RunnerTab({ runAllState, onSelectScenario, onCancel, onDismiss, onRunAll, onNewScenario, onBrowseTemplates }: RunnerTabProps) {
  // null: open when nothing failed, folded otherwise
  const [passedOpen, setPassedOpen] = useState<boolean | null>(null)
  if (!runAllState) {
    return (
      <div className="flex-1 overflow-auto px-8 pt-6 pb-6 flex flex-col gap-5">
        <PageHeader purpose={HEADING.scenarios} title="Check that what worked still works" />
        <div className="flex flex-wrap items-center gap-2">
          {onNewScenario && (
            <button type="button" onClick={onNewScenario} className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')}>New scenario</button>
          )}
          {onBrowseTemplates && (
            <button type="button" onClick={onBrowseTemplates} className={cn(buttonCls, 'px-4 py-1.5')}>Browse templates</button>
          )}
          {onRunAll && (
            <button type="button" onClick={onRunAll} className={cn(buttonCls, 'px-4 py-1.5 flex items-center gap-1.5')}>
              <Play size={12} aria-hidden /> Run All Scenarios
            </button>
          )}
          <EnvPicker />
        </div>
      </div>
    )
  }

  const { running, done, total, passed, results } = runAllState
  const nothingChecked = results.filter(r => r.nothingChecked).length
  const failed = results.filter(r => !r.passed && !r.nothingChecked).length
  const allPassed = failed === 0 && nothingChecked === 0
  const totalDurationMs = results.reduce((s, r) => s + (r.durationMs ?? 0), 0)

  // while running, the rows stay in the order they arrive; afterwards what needs a look comes first
  const problems = running ? results : [...results.filter(r => !r.passed && !r.nothingChecked), ...results.filter(r => !r.passed && r.nothingChecked)]
  const passedRows = running ? [] : results.filter(r => r.passed)
  const showPassed = passedOpen ?? problems.length === 0

  const row = (r: RunAllState['results'][number], i: number) => (
      <tr
        key={r.path || i}
        onClick={() => onSelectScenario?.(r.path, r.name)}
        className="border-b border-[var(--color-border)]/50 hover:bg-[var(--color-muted)] cursor-pointer transition-colors"
        title={r.error ?? 'Click to open scenario'}
      >
        <td className="px-6 py-2.5">
          {r.error
            ? <XCircle size={13} className="text-red-400" />
            : r.passed
              ? <CheckCircle2 size={13} className="text-emerald-400" />
              : <XCircle size={13} className={r.nothingChecked ? 'text-amber-400' : 'text-red-400'} />}
        </td>
        <td className="px-2 py-2.5">
          <span className="font-medium text-[var(--color-foreground)]">
            {r.name}
          </span>
          {r.nothingChecked && (
            <span className="ml-2 text-amber-400 text-label">nothing checked: no step was run</span>
          )}
          {r.error && (
            <span className="ml-2 text-red-400 text-label">{r.error}</span>
          )}
          {!r.error && r.reason && (
            <p className="mt-0.5 text-red-400 text-label break-words">{r.reason}</p>
          )}
        </td>
        <td className="px-6 py-2.5 text-right text-[var(--color-muted-foreground)] tabular-nums">
          {r.durationMs != null ? `${r.durationMs}ms` : '—'}
        </td>
      </tr>
  )

  return (
    <div className="flex flex-col h-full overflow-hidden">
      <div className="shrink-0 px-8 pt-6 pb-4 flex flex-col gap-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <PageHeader purpose={HEADING.scenarios} title="Check that what worked still works" />
          <div className="shrink-0 flex flex-wrap items-center justify-end gap-2">
            {running && onCancel && (
              <button
                type="button"
                onClick={onCancel}
                className="px-3 py-1 text-xs font-medium text-amber-400 hover:text-amber-300 border border-amber-400/30 rounded transition-colors"
              >
                Stop
              </button>
            )}
            <EnvPicker />
            {!running && results.length > 0 && <ExportMenu paths={results.map(r => r.path)} />}
            {!running && onRunAll && (
              <button
                type="button"
                onClick={onRunAll}
                className={cn(primaryButtonCls, 'px-3 py-1 text-xs')}
              >
                Run Again
              </button>
            )}
            {!running && onDismiss && (
              <button
                type="button"
                onClick={onDismiss}
                className="text-label text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] px-2 py-1 rounded transition-colors"
              >
                Clear
              </button>
            )}
          </div>
        </div>
        {running ? (
          <div className="flex items-center gap-3">
            <Loader2 size={16} className="animate-spin text-[var(--color-accent-text)]" />
            <div>
              <p className="text-sm font-semibold text-[var(--color-foreground)]">Running {done + 1} / {total}…</p>
              <p className="text-xs text-[var(--color-muted-foreground)]">{passed} passed so far</p>
            </div>
          </div>
        ) : (
          <Verdict tone={allPassed ? 'good' : failed > 0 ? 'bad' : 'warn'} detail={`${passed}/${total} scenarios · ${totalDurationMs}ms total`}>
            {allPassed ? 'All passed' : [failed > 0 && `${failed} failed`, nothingChecked > 0 && `${nothingChecked} checked nothing`].filter(Boolean).join(', ')}
          </Verdict>
        )}
      </div>

      {/* Progress bar */}
      {running && (
        <div className="shrink-0 h-1 bg-[var(--color-border)]">
          <div
            className="h-full bg-[var(--color-accent)] transition-all duration-300"
            style={{ width: total > 0 ? `${(done / total) * 100}%` : '0%' }}
          />
        </div>
      )}

      {/* Results list */}
      <div className="flex-1 overflow-auto pt-2">
        {results.length === 0 && running && (
          <div className="flex items-center justify-center h-32">
            <p className="text-xs text-[var(--color-muted-foreground)]">Waiting for first result…</p>
          </div>
        )}
        <table className="w-full text-xs">
          <tbody>
            {problems.map(row)}
            {passedRows.length > 0 && (
              <tr className="border-b border-[var(--color-border)]/50">
                <td colSpan={3} className="px-6 py-2">
                  <button type="button" aria-expanded={showPassed} onClick={() => setPassedOpen(!showPassed)} className="flex items-center gap-2 text-xs font-semibold text-emerald-400">
                    {showPassed ? <ChevronDown size={12} aria-hidden /> : <ChevronRight size={12} aria-hidden />} Passed ({passedRows.length})
                  </button>
                </td>
              </tr>
            )}
            {showPassed && passedRows.map(row)}
          </tbody>
        </table>
      </div>
    </div>
  )
}
