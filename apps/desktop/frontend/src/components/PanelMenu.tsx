import { useEffect, useRef, useState } from 'react'
import type { ComponentType } from 'react'
import { MoreHorizontal } from 'lucide-react'

export type PanelMenuItem = {
  label: string
  hint?: string
  icon?: ComponentType<{ size?: number; 'aria-hidden'?: boolean }>
  onSelect: () => void
}

// The "…" at the end of a side panel's header: the actions that are not the panel's main ones.
export function PanelMenu({ items, label = 'More actions' }: { items: PanelMenuItem[]; label?: string }) {
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!open) return
    function onDown(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false)
    }
    function onKey(e: KeyboardEvent) { if (e.key === 'Escape') setOpen(false) }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => { document.removeEventListener('mousedown', onDown); document.removeEventListener('keydown', onKey) }
  }, [open])
  if (items.length === 0) return null
  return (
    <div ref={ref} className="relative shrink-0">
      <button type="button" aria-haspopup="menu" aria-expanded={open} aria-label={label} title={label}
        onClick={() => setOpen(o => !o)}
        className="p-1 rounded text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors">
        <MoreHorizontal size={14} />
      </button>
      {open && (
        <div role="menu" aria-label={label} className="absolute right-0 top-full z-30 mt-1 w-56 rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] py-1 shadow-xl">
          {items.map(item => (
            <button key={item.label} type="button" role="menuitem" onClick={() => { setOpen(false); item.onSelect() }}
              className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-xs hover:bg-[var(--color-muted)]">
              {item.icon && <item.icon size={13} aria-hidden />}
              <span className="flex-1">{item.label}</span>
              {item.hint && <span className="text-caption text-[var(--color-muted-foreground)]">{item.hint}</span>}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
