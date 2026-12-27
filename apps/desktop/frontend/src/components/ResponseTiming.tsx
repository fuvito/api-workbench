import { useEffect } from 'react'
import { Clock, X } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { ResponseData } from '@/lib/bridge'
import { sectionCaptionCls } from '@/lib/styles'

// ---- Timing bar ----

type TimingSegment = { label: string; ms: number; color: string; barColor: string }

const TIMING_SEGMENTS: Array<{ key: keyof NonNullable<ResponseData['timing']>; label: string; color: string; barColor: string }> = [
  { key: 'dnsMs',      label: 'DNS',      color: 'bg-purple-500',  barColor: 'bg-purple-500' },
  { key: 'connectMs',  label: 'Connect',  color: 'bg-blue-500',    barColor: 'bg-blue-500'   },
  { key: 'tlsMs',      label: 'TLS',      color: 'bg-yellow-500',  barColor: 'bg-yellow-500' },
  { key: 'ttfbMs',     label: 'TTFB',     color: 'bg-emerald-500', barColor: 'bg-emerald-500'},
  { key: 'transferMs', label: 'Transfer', color: 'bg-cyan-500',    barColor: 'bg-cyan-500'   },
]

function buildSegments(timing: NonNullable<ResponseData['timing']>): TimingSegment[] {
  return TIMING_SEGMENTS
    .map(({ key, label, color, barColor }) => ({ label, ms: timing[key], color, barColor }))
    .filter(s => s.ms > 0)
}

// ---- Timing detail dialog ----

export function TimingDialog({ timing, total, onClose }: {
  timing: NonNullable<ResponseData['timing']>
  total: number
  onClose: () => void
}) {
  const segments = buildSegments(timing)
  const sum = segments.reduce((a, s) => a + s.ms, 0)
  const denom = Math.max(sum, 1)

  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [onClose])

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60"
      onClick={e => { if (e.target === e.currentTarget) onClose() }}
    >
      <div className="bg-[var(--color-section)] rounded-lg shadow-2xl w-[480px] flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between px-5 py-3">
          <div className="flex items-center gap-2">
            <Clock size={14} className="text-[var(--color-muted-foreground)]" />
            <span className="text-sm font-semibold text-[var(--color-foreground)]">Request Timing</span>
          </div>
          <button type="button" onClick={onClose} className="text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] transition-colors">
            <X size={15} />
          </button>
        </div>

        {/* Rows */}
        <div className="flex flex-col gap-3 p-5">
          {segments.map(s => {
            const pct = (s.ms / denom) * 100
            return (
              <div key={s.label} className="flex flex-col gap-1">
                <div className="flex items-center justify-between text-xs">
                  <div className="flex items-center gap-2">
                    <span className={cn('inline-block w-2.5 h-2.5 rounded-sm shrink-0', s.color)} />
                    <span className="font-medium text-[var(--color-foreground)] w-14">{s.label}</span>
                  </div>
                  <div className="flex items-center gap-4 font-mono text-[var(--color-muted-foreground)]">
                    <span className="w-16 text-right">{s.ms} ms</span>
                    <span className="w-12 text-right">{pct.toFixed(1)}%</span>
                  </div>
                </div>
                <div className="h-2 w-full rounded bg-[var(--color-muted)] overflow-hidden">
                  <div
                    className={cn('h-full rounded transition-all', s.barColor)}
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </div>
            )
          })}

          {/* Divider + total */}
          <div className="pt-3 flex items-center justify-between text-xs font-mono">
            <span className={sectionCaptionCls}>Total</span>
            <div className="flex items-center gap-4 text-[var(--color-foreground)] font-semibold">
              <span className="w-16 text-right">{total} ms</span>
              <span className="w-12 text-right text-[var(--color-muted-foreground)]">100%</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
