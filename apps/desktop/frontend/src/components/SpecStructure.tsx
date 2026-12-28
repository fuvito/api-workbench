import { useEffect, useRef, useState } from 'react'
import { ChevronDown, ChevronRight } from 'lucide-react'
import { viewSpecFields } from '@/lib/bridge'
import type { SpecField, SpecSection } from '@/lib/bridge'
import { cn } from '@/lib/utils'

const markedCls = 'border-[var(--color-accent)] bg-[var(--color-accent)]/15'

// One field and what is below it. Fields that are written out are open; those of a referenced part
// are read when asked for, so a schema that holds itself stays finite.
function FieldRow({ field, depth }: { field: SpecField; depth: number }) {
  const [open, setOpen] = useState(!!field.children?.length)
  const [read, setRead] = useState<SpecField[] | null>(null)
  const children = field.children ?? read ?? []
  const expandable = !!field.ref || children.length > 0

  function toggle() {
    if (!open && field.ref && !field.children && !read) {
      viewSpecFields(field.ref).then(setRead).catch(() => setRead([]))
    }
    setOpen(o => !o)
  }

  return (
    <li>
      <div data-marked={field.marked || undefined} className={cn('flex items-baseline gap-1.5 border-l-2 py-0.5 pr-3', field.marked ? markedCls : 'border-transparent')} style={{ paddingLeft: 8 + depth * 14 }}>
        {expandable
          ? <button type="button" onClick={toggle} aria-expanded={open} aria-label={`Fields of ${field.name}`} className="shrink-0 self-center rounded hover:bg-[var(--color-muted)]">{open ? <ChevronDown size={12} aria-hidden /> : <ChevronRight size={12} aria-hidden />}</button>
          : <span className="w-3 shrink-0" />}
        <span className="break-all font-mono">{field.name}</span>
        <span className="min-w-0 break-words text-[var(--color-muted-foreground)]">{field.type}</span>
        {field.required && <span className="ml-auto shrink-0 text-caption text-[var(--color-muted-foreground)]">required</span>}
      </div>
      {open && children.length > 0 && <ul>{children.map((c, i) => <FieldRow key={`${c.name} ${i}`} field={c} depth={depth + 1} />)}</ul>}
    </li>
  )
}

function Section({ section, open: initial }: { section: SpecSection; open: boolean }) {
  const [open, setOpen] = useState(initial)
  return (
    <section className="border-b border-[var(--color-border)]">
      <button type="button" onClick={() => setOpen(o => !o)} aria-expanded={open} data-marked={section.marked || undefined} className={cn('flex w-full items-center gap-1.5 border-l-2 px-2 py-1 text-left font-semibold hover:bg-[var(--color-muted)]', section.marked ? markedCls : 'border-transparent')}>
        {open ? <ChevronDown size={12} aria-hidden /> : <ChevronRight size={12} aria-hidden />}
        {section.title}
      </button>
      {open && (section.fields.length > 0
        ? <ul className="pb-1">{section.fields.map((f, i) => <FieldRow key={`${f.name} ${i}`} field={f} depth={0} />)}</ul>
        : <p className="px-7 pb-1 text-caption text-[var(--color-muted-foreground)]">Nothing is declared.</p>)}
    </section>
  )
}

/** The parameters, request body and responses of an operation as a tree of fields. */
export function SpecStructure({ sections }: { sections: SpecSection[] }) {
  const box = useRef<HTMLDivElement>(null)
  const about = sections.some(s => s.open || s.marked)

  useEffect(() => {
    box.current?.querySelector('[data-marked]')?.scrollIntoView?.({ block: 'center' })
  }, [sections])

  return (
    <div ref={box} tabIndex={0} role="region" aria-label="Spec fields" className="flex-1 min-h-0 overflow-auto border-t border-[var(--color-border)] text-xs focus:outline-none focus-visible:ring-1 focus-visible:ring-[var(--color-accent)]">
      {sections.map(s => <Section key={s.title} section={s} open={!about || !!s.open || !!s.marked} />)}
    </div>
  )
}
