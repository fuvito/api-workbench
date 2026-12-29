import type { ReactNode } from 'react'
import { AlertTriangle, CheckCircle2, CircleDashed, XCircle } from 'lucide-react'
import { cn } from '@/lib/utils'

export type VerdictTone = 'good' | 'bad' | 'warn' | 'neutral'

const LOOK = {
  good: { icon: CheckCircle2, cls: 'text-emerald-400' },
  bad: { icon: XCircle, cls: 'text-red-400' },
  warn: { icon: AlertTriangle, cls: 'text-amber-400' },
  neutral: { icon: CircleDashed, cls: 'text-[var(--color-foreground)]' },
} as const

// The answer of a page that reports a result. Every such page starts with this, then lists what failed,
// then the rest, so the answer is always found in the same place.
export function Verdict({ tone, children, detail, testId }: {
  tone: VerdictTone
  children: ReactNode
  detail?: ReactNode
  testId?: string
}) {
  const { icon: Icon, cls } = LOOK[tone]
  return (
    <div className="flex items-start gap-3 min-w-0">
      <Icon size={20} className={cn('mt-1 shrink-0', cls)} aria-hidden />
      <div className="min-w-0">
        <h2 data-testid={testId} className={cn('text-xl font-bold tracking-tight break-words', cls)}>{children}</h2>
        {detail && <div className="mt-0.5 text-xs text-[var(--color-muted-foreground)]">{detail}</div>}
      </div>
    </div>
  )
}
