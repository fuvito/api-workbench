import { useEffect, useState } from 'react'
import { Check, Copy, Download, Loader2, X } from 'lucide-react'
import { Verdict } from '@/components/Verdict'
import { onInteropDoing } from '@/lib/bridge'
import type { InteropKind, InteropReport, InteropStatus, InteropStep } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { cardCls, fieldCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'
import { isNote, NOTE } from '@/lib/interopSteps'

const STATUS: Record<InteropStatus, { word: string; color: string }> = {
  passed: { word: 'Passed', color: 'text-emerald-400' },
  failed: { word: 'Failed', color: 'text-red-400' },
  warning: { word: 'Warning', color: 'text-amber-400' },
  'not-checked': { word: 'Not checked', color: mutedCls },
  'not-applicable': { word: 'Does not apply', color: mutedCls },
}

// What the check is waiting for; shown only while one runs, so each run starts empty.
export function Checking({ kind }: { kind: InteropKind }) {
  const [what, setWhat] = useState('')
  useEffect(() => onInteropDoing(kind, setWhat), [kind])
  return (
    <p aria-live="polite" className={cn('flex items-center gap-2', mutedCls)}>
      <Loader2 size={13} className="animate-spin" aria-hidden /> {what ? `Checking: ${what}` : 'Checking…'}
    </p>
  )
}

export function TokenField({ value, onChange }: { value: string; onChange: (token: string) => void }) {
  return (
    <div className="flex flex-col gap-1">
      <label className="flex flex-wrap items-center gap-2"><span className="w-40">Token (optional)</span>
        <input type="password" autoComplete="off" className={cn(fieldCls, 'w-96 max-w-full font-mono')} value={value} onChange={e => onChange(e.target.value)} />
      </label>
      <p className={mutedCls}>Sent as a Bearer token to this address only. Not saved and not written into a report.</p>
    </div>
  )
}

const shownAs = (s: InteropStep) => (isNote(s) ? NOTE : STATUS[s.status])

const fileName = (path: string) => path.split(/[\\/]/).pop() ?? path

export function Chosen({ path, onRemove }: { path: string; onRemove: () => void }) {
  return (
    <span className="flex items-center gap-1 rounded border border-[var(--color-border)] px-2 py-1 font-mono" title={path}>
      {fileName(path)}
      <button type="button" aria-label={`Remove ${fileName(path)}`} onClick={onRemove}><X size={11} aria-hidden /></button>
    </span>
  )
}

// A command that a click copies.
export function Command({ line }: { line: string }) {
  const [state, setState] = useState<'ready' | 'copied' | 'failed'>('ready')
  async function copy() {
    try {
      await navigator.clipboard.writeText(line)
      setState('copied')
    } catch {
      setState('failed')
    }
    setTimeout(() => setState('ready'), 2000)
  }
  return (
    <button type="button" title="Copy the command" onClick={() => void copy()} className="flex w-full cursor-pointer items-start gap-2 rounded border border-[var(--color-button-border)] px-2 py-1 text-left hover:bg-[var(--color-muted)]">
      <code className="flex-1 font-mono break-all">{line}</code>
      <span role="status" className={cn('flex shrink-0 items-center gap-1', state === 'failed' ? 'text-red-400' : mutedCls)}>
        {state === 'copied' ? <><Check size={12} aria-hidden /> Copied</> : state === 'failed' ? 'Could not copy' : <><Copy size={12} aria-hidden /> Copy</>}
      </span>
    </button>
  )
}

type ResultProps = {
  testId: string
  report: InteropReport
  /** Without it the report has no downloads of its own */
  onDownload?: (format: 'markdown' | 'json') => void
  /** More buttons beside the downloads */
  actions?: React.ReactNode
  /** What the target offers, in the protocol's terms */
  children?: React.ReactNode
}

export function InteropResult({ testId, report, onDownload, actions, children }: ResultProps) {
  const failed = report.steps.some(s => s.status === 'failed')
  const warned = report.steps.some(s => s.status === 'warning')
  const words = report.verdictText.charAt(0).toUpperCase() + report.verdictText.slice(1)
  return (
    <section data-testid={`${testId}-result`} aria-label="Result" className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <Verdict testId={`${testId}-verdict`} tone={failed ? 'bad' : warned ? 'warn' : 'good'} detail={<span className="font-mono break-all">{report.target}</span>}>{words}</Verdict>
        <div className="flex flex-wrap gap-2 shrink-0">
          {onDownload && ([['markdown', 'Download Markdown'], ['json', 'Download JSON']] as const).map(([format, label]) => (
            <button key={format} type="button" onClick={() => onDownload(format)} className={cn(smallButtonCls, 'flex items-center gap-1.5 whitespace-nowrap')}><Download size={12} aria-hidden /> {label}</button>
          ))}
          {actions}
        </div>
      </div>

      {report.scope && <p className={mutedCls}>Scope: {report.scope}</p>}

      {report.versions && (
        <section aria-label="Protocol versions" className={cardCls}>
          <p>
            <span className="font-semibold">Versions it speaks:</span> <span className="font-mono">{report.versions.spoken?.join(', ') || 'none found'}</span>
            {report.versions.declared && <span className={mutedCls}> (as the target declares)</span>}
          </p>
          {report.versions.refused && <p className={mutedCls}>Refused: <span className="font-mono">{report.versions.refused.join(', ')}</span></p>}
          {report.versions.note && <p className="text-amber-400">{report.versions.note}</p>}
        </section>
      )}

      <ul aria-label="Steps" className={cardCls}>
        {report.steps.map((s, i) => (
          <li key={i} className="flex flex-col gap-1">
            <div className="flex flex-wrap items-baseline gap-2">
              <span className={cn('w-28 shrink-0 font-medium', shownAs(s).color)}>{shownAs(s).word}</span>
              <span className="w-32 shrink-0">{s.name}</span>
              <span className="flex-1 min-w-[12rem] break-words">{s.detail}</span>
              {s.checkId && <span className={cn('font-mono', mutedCls)}>{s.checkId}</span>}
            </div>
            {s.why && <p className={cn('pl-[7.5rem]', mutedCls)}>Why: {s.why}</p>}
            {s.fix && <p className={cn('pl-[7.5rem]', mutedCls)}>Fix: {s.fix}</p>}
          </li>
        ))}
      </ul>

      {report.call?.reply && (
        <section aria-label="Reply" className={cardCls}>
          <h2 className="font-medium">Reply of <span className="font-mono">{report.call.method}</span></h2>
          <pre className="font-mono whitespace-pre-wrap break-all">{report.call.reply}</pre>
        </section>
      )}

      {children}

      <p className={mutedCls}>Not covered: {report.notCovered.join('; ')}.</p>
    </section>
  )
}
