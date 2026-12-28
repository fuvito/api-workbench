import { useEffect, useRef } from 'react'
import { X } from 'lucide-react'
import type { Advice } from '@/lib/specPanel'
import { sectionCaptionCls } from '@/lib/styles'

/** What to do about one finding, where the spec is otherwise shown: the two are never open together. */
export function FixPanel({ id, advice, onViewSpec, onClose }: { id: number; advice: Advice; onViewSpec?: () => void; onClose: () => void }) {
  const close = useRef<HTMLButtonElement>(null)
  useEffect(() => { close.current?.focus() }, [id])
  const parts = [
    { name: 'What was found', text: [advice.what, advice.evidence].filter(Boolean).join('\n') },
    { name: 'Why it matters', text: advice.why },
    { name: 'How to fix it', text: advice.fix },
  ]
  return (
    <div role="complementary" aria-label="How to fix" className="flex h-full min-h-0 w-full flex-col bg-[var(--color-card)] text-[var(--color-foreground)] text-xs">
      <div className="shrink-0 flex items-start gap-2 px-3 py-2">
        <div className="min-w-0 flex-1">
          <p className="font-semibold">{advice.title}</p>
          <p className="font-mono text-caption text-[var(--color-muted-foreground)]">{advice.check}{advice.line ? ` · line ${advice.line}` : ''}</p>
        </div>
        <button ref={close} type="button" onClick={onClose} aria-label="Close how to fix" title="Close (Esc)" className="rounded p-1 hover:bg-[var(--color-muted)]"><X size={14} aria-hidden /></button>
      </div>
      {onViewSpec && (
        <button type="button" onClick={onViewSpec} className="shrink-0 self-start mx-3 mb-2 rounded border border-[var(--color-button-border)] px-2 py-1 hover:bg-[var(--color-muted)]">View in spec</button>
      )}
      <div className="min-h-0 flex-1 overflow-auto px-3 py-2 flex flex-col gap-4">
        {parts.map(p => p.text && (
          <section key={p.name} aria-label={p.name}>
            <h3 className={sectionCaptionCls}>{p.name}</h3>
            <p className="mt-1 whitespace-pre-wrap break-words">{p.text}</p>
          </section>
        ))}
        {advice.heuristic && <p className="text-caption text-[var(--color-muted-foreground)]">This finding is a judgement from names and shapes, and may be wrong.</p>}
      </div>
    </div>
  )
}
