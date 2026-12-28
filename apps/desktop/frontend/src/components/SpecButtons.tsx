import { BookOpen } from 'lucide-react'
import type { SpecView } from '@/lib/bridge'
import { useSpecPanel } from '@/lib/specPanel'
import type { Advice } from '@/lib/specPanel'
import { cn } from '@/lib/utils'

/** Opens the whole spec, beside the place where it is chosen. */
export function ViewSpecButton({ load, disabled, overDialog, className }: { load: () => Promise<SpecView>; disabled?: boolean; overDialog?: boolean; className?: string }) {
  const panel = useSpecPanel()
  if (!panel) return null
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={() => panel.show(load, { overDialog })}
      className={cn('inline-flex items-center gap-1.5 shrink-0 whitespace-nowrap rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50 disabled:hover:bg-transparent', className)}
    >
      <BookOpen size={12} aria-hidden /> View spec
    </button>
  )
}

/** Opens the part of the spec a message is about. */
export function ViewInSpecLink({ load, label, about, advice, className }: { load: () => Promise<SpecView>; label?: string; about?: string; advice?: Advice; className?: string }) {
  const panel = useSpecPanel()
  if (!panel) return null
  return (
    <button type="button" aria-label={label} onClick={() => panel.show(load, { about, advice })} className={cn('text-caption underline text-[var(--color-accent-text)] hover:opacity-80', className)}>
      View in spec
    </button>
  )
}

/** Says how to fix one finding, in the panel where the spec is shown. */
export function HowToFixLink({ advice, load, label, className }: { advice: Advice; load?: () => Promise<SpecView>; label?: string; className?: string }) {
  const panel = useSpecPanel()
  if (!panel) return null
  return (
    <button type="button" aria-label={label} onClick={() => panel.advise(advice, load)} className={cn('text-caption underline text-[var(--color-accent-text)] hover:opacity-80', className)}>
      How to fix
    </button>
  )
}
