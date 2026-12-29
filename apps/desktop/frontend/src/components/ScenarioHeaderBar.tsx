import { EnvPicker } from '@/components/EnvPicker'
import { PanelMenu } from '@/components/PanelMenu'
import { BarChart2, Play, Loader2, CheckCircle2, Save, X, FileCode, Square, Terminal } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { ScenarioResult } from '@/lib/bridge'
import { primaryButtonCls } from '@/lib/styles'

type Props = {
  title: string
  saving: boolean
  detailLoaded: boolean
  onTitleChange: (title: string) => void
  result: ScenarioResult | null
  running: boolean
  onShowStats: () => void
  onRun: () => void
  onCancel?: () => void
  saveError: string | null
  savedFlash: boolean
  isDirty: boolean
  onDiscard: () => void
  onSave: () => void
  onShowYaml: () => void
  onGetCliCommand?: () => void
  noSteps?: boolean
  coverage?: { covered: number; total: number; percent: number }
  onShowCoverage?: () => void
}

export function ScenarioHeaderBar({
  title, saving, detailLoaded,
  onTitleChange,
  result, running, onShowStats, onRun, onCancel,
  saveError, savedFlash, isDirty,
  onDiscard, onSave, onShowYaml, onGetCliCommand,
  noSteps = false, coverage, onShowCoverage,
}: Props) {
  const steps = result?.steps ?? []
  const passed = steps.filter(s => s.passed && !s.skipped).length
  const failed = steps.filter(s => !s.passed && !s.skipped).length
  const skipped = steps.filter(s => s.skipped).length

  return (
    <div className="shrink-0 flex flex-wrap items-center gap-2 px-4 py-3 bg-[var(--color-section)]">
      <input
        value={title}
        onChange={e => onTitleChange(e.target.value)}
        placeholder="Scenario title"
        className="flex-1 min-w-[8rem] bg-transparent border-b border-[var(--color-border)] hover:border-[var(--color-muted-foreground)] focus:border-[var(--color-accent)] outline-none text-lg font-semibold text-[var(--color-foreground)] py-0.5 transition-colors"
      />

      {result && !running && (
        <button
          type="button"
          onClick={onShowStats}
          title="View run statistics"
          className="shrink-0 flex items-center gap-2 rounded px-1 py-0.5 text-xs hover:bg-[var(--color-muted)] transition-colors"
        >
          <span className={cn(
            'font-semibold px-2 py-0.5 rounded',
            result.nothingChecked ? 'bg-amber-500/15 text-amber-400' : result.passed ? 'bg-emerald-500/15 text-emerald-400' : 'bg-red-500/15 text-red-400',
          )}>
            {result.nothingChecked ? 'NOTHING CHECKED' : result.passed ? 'PASSED' : 'FAILED'}
          </span>
          <span className="text-[var(--color-muted-foreground)]">
            {passed}/{passed + failed + skipped} · {result.durationMs} ms
          </span>
        </button>
      )}

      {isDirty && !savedFlash && (
        <>
          {saveError && (
            <span className="text-xs text-red-400 shrink-0 max-w-[160px] truncate" title={saveError}>
              {saveError}
            </span>
          )}
          <button
            type="button"
            onClick={onDiscard}
            disabled={saving}
            className="shrink-0 flex items-center gap-1 px-2.5 py-1.5 rounded text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors"
          >
            <X size={11} /> Discard
          </button>
          <button
            type="button"
            onClick={onSave}
            disabled={saving}
            className={cn(
              primaryButtonCls, 'shrink-0 flex items-center gap-1.5 px-3 py-1.5 text-xs',
            )}
          >
            {saving
              ? <><Loader2 size={12} className="animate-spin" /> Saving…</>
              : <><Save size={12} /> Save</>}
          </button>
        </>
      )}

      {savedFlash && (
        <span className="shrink-0 flex items-center gap-1.5 px-3 py-1.5 rounded text-xs font-semibold text-emerald-400 bg-emerald-500/10">
          <CheckCircle2 size={12} /> Saved
        </span>
      )}

      {/* one item, so a narrow window never parts the environment from Run */}
      <div className="ml-auto flex items-center gap-2">
        <EnvPicker />

        {running && onCancel ? (
          <button
            type="button"
            onClick={onCancel}
            className="shrink-0 flex items-center gap-1.5 px-3 py-1.5 rounded text-xs font-semibold transition-colors bg-amber-500/15 text-amber-400 hover:bg-amber-500/25"
          >
            <Square size={12} /> Stop
          </button>
        ) : (
          <button
            type="button"
            onClick={onRun}
            disabled={running || !detailLoaded || noSteps}
            title={noSteps ? 'Add a step to run' : undefined}
            className={cn(
              primaryButtonCls, 'shrink-0 flex items-center gap-1.5 px-3 py-1.5 text-xs',
            )}
          >
            {running
              ? <><Loader2 size={12} className="animate-spin" /> Running…</>
              : <><Play size={12} /> Run</>}
          </button>
        )}
        <PanelMenu label="Scenario actions" items={[
          { label: 'Edit YAML', icon: FileCode, onSelect: onShowYaml },
          ...(onGetCliCommand ? [{ label: 'Get CLI command', icon: Terminal, onSelect: onGetCliCommand }] : []),
          ...(coverage && !running && onShowCoverage ? [{ label: 'Spec coverage', hint: `${coverage.covered}/${coverage.total} · ${Math.round(coverage.percent)}%`, icon: BarChart2, onSelect: onShowCoverage }] : []),
        ]} />
      </div>
    </div>
  )
}
