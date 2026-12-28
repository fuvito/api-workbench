import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { ArrowLeft, Loader2, X } from 'lucide-react'
import { viewSpecRef } from '@/lib/bridge'
import type { SpecView } from '@/lib/bridge'
import { methodClass, methodLabel } from '@/lib/methodColors'
import { inputCls } from '@/lib/styles'
import { SpecStructure } from './SpecStructure'
import { cn } from '@/lib/utils'

const ROW = 18
const OVERSCAN = 20
// drawn when the height is not known yet, so the first lines are there before it is measured
const UNMEASURED_ROWS = 80

// The lines of a spec. Only those on screen are drawn, so a spec of any length scrolls.
function SourceLines({ view, mark, goTo, onRef }: {
  view: SpecView
  mark: [number, number]
  goTo: { line: number; id: number }
  onRef: (ref: { ref: string; target: number }) => void
}) {
  const box = useRef<HTMLDivElement>(null)
  const [top, setTop] = useState(0)
  const [height, setHeight] = useState(0)

  useEffect(() => {
    const el = box.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const watch = new ResizeObserver(() => setHeight(el.clientHeight))
    watch.observe(el)
    return () => watch.disconnect()
  }, [])

  useLayoutEffect(() => {
    const at = goTo.line > 0 ? Math.max(0, (goTo.line - view.first - 2) * ROW) : 0
    if (box.current) box.current.scrollTop = at
    setTop(at)
  }, [view, goTo])

  const from = Math.max(0, Math.floor(top / ROW) - OVERSCAN)
  const rows = height ? Math.ceil(height / ROW) + 2 * OVERSCAN : UNMEASURED_ROWS
  const to = Math.min(view.lines.length, from + rows)
  const digits = String(view.first + view.lines.length).length

  return (
    <div ref={box} tabIndex={0} role="region" aria-label="Spec source" onScroll={e => setTop(e.currentTarget.scrollTop)} className="flex-1 min-h-0 overflow-auto border-t border-[var(--color-border)] py-1 font-mono text-caption focus:outline-none focus-visible:ring-1 focus-visible:ring-[var(--color-accent)]">
      <div style={{ height: view.lines.length * ROW, position: 'relative' }} className="min-w-full w-max">
        <div style={{ position: 'absolute', top: from * ROW, left: 0 }} className="min-w-full">
          {view.lines.slice(from, to).map((text, i) => {
            const n = view.first + from + i
            const marked = n >= mark[0] && n <= mark[1]
            const ref = view.refs.find(r => r.line === n)
            const at = ref ? text.indexOf(ref.ref) : -1
            return (
              <div key={n} data-line={n} data-marked={marked || undefined} style={{ height: ROW, lineHeight: `${ROW}px` }} className={cn('flex whitespace-pre border-l-2 pr-4', marked ? 'border-[var(--color-accent)] bg-[var(--color-accent)]/15' : 'border-transparent')}>
                <span aria-hidden className="select-none shrink-0 pr-3 pl-2 text-right text-[var(--color-muted-foreground)]" style={{ minWidth: `${digits + 3}ch` }}>{n}</span>
                {ref && at >= 0
                  ? <span>{text.slice(0, at)}<button type="button" onClick={() => onRef(ref)} title="Show what this refers to" className="underline text-[var(--color-accent-text)]">{ref.ref}</button>{text.slice(at + ref.ref.length)}</span>
                  : <span>{text}</span>}
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}

// A box to jump to an operation. Its list opens over the text only while it is used, so the spec has
// the height of the panel.
function Operations({ view, onPick }: { view: SpecView; onPick: (line: number) => void }) {
  const [filter, setFilter] = useState('')
  const [open, setOpen] = useState(false)
  const wanted = filter.trim().toLowerCase()
  const shown = view.operations.filter(o => `${o.method} ${o.path}`.toLowerCase().includes(wanted))

  function pick(line: number) {
    setOpen(false)
    setFilter('')
    onPick(line)
  }

  return (
    <div className="relative shrink-0 px-3 pb-2" onBlur={e => { if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false) }}>
      <input
        aria-label="Find an operation"
        aria-expanded={open}
        data-spec-find
        value={filter}
        onFocus={() => setOpen(true)}
        onClick={() => setOpen(true)}
        onChange={e => { setFilter(e.target.value); setOpen(true) }}
        onKeyDown={e => {
          if (e.key === 'Enter' && shown.length > 0) pick(shown[0].line)
          if (e.key === 'Escape') setOpen(false)
        }}
        placeholder={`Jump to an operation (${view.operations.length})`}
        spellCheck={false}
        className={cn(inputCls, 'w-full px-2 py-1 text-xs')}
      />
      {open && (
        // the press must not take the focus from the box, or the list would close before the click
        <ul aria-label="Operations" onMouseDown={e => e.preventDefault()} className="absolute left-3 right-3 top-full -mt-1 z-10 max-h-[50vh] overflow-y-auto rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] py-1 shadow-xl">
          {shown.slice(0, 200).map(o => (
            <li key={`${o.method} ${o.path}`}>
              <button type="button" onClick={() => pick(o.line)} className="w-full flex gap-2 px-2 py-0.5 text-left font-mono text-caption hover:bg-[var(--color-muted)]">
                <span className={cn('w-12 shrink-0 font-semibold', methodClass(o.method))}>{methodLabel(o.method)}</span>
                <span className="truncate">{o.path}</span>
              </button>
            </li>
          ))}
          {shown.length === 0 && <li className="px-2 text-caption text-[var(--color-muted-foreground)]">No operation matches.</li>}
          {shown.length > 200 && <li className="px-2 text-caption text-[var(--color-muted-foreground)]">{shown.length - 200} more: type to narrow them.</li>}
        </ul>
      )}
    </div>
  )
}

/** What the panel shows; `load.id` changes with every request. */
export function SpecPanel({ load, onClose }: { load: { id: number; run: () => Promise<SpecView>; about?: string }; onClose: () => void }) {
  const [stack, setStack] = useState<SpecView[]>([])
  const [error, setError] = useState('')
  const [mark, setMark] = useState<[number, number]>([0, 0])
  const [goTo, setGoTo] = useState({ line: 0, id: 0 })
  const close = useRef<HTMLButtonElement>(null)
  const view = stack[stack.length - 1]
  const [tab, setTab] = useState<'structured' | 'source'>('structured')
  const structured = tab === 'structured' && !!view?.sections?.length

  const present = useCallback((v: SpecView) => {
    setMark([v.markFrom, v.markTo])
    setGoTo(g => ({ line: v.markFrom, id: g.id + 1 }))
  }, [])

  useEffect(() => {
    let current = true
    setStack([])
    setError('')
    setTab('structured')
    load.run()
      .then(v => { if (current) { if (v.error) setError(v.error); else { setStack([v]); present(v) } } })
      .catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [load, present])

  useEffect(() => { close.current?.focus() }, [load])

  function jump(line: number) {
    setMark([line, line])
    setGoTo(g => ({ line, id: g.id + 1 }))
  }

  function follow(ref: { ref: string; target: number }) {
    // a whole spec holds what is referred to; a part is asked for it
    if (view.operations.length > 0) { jump(ref.target); return }
    viewSpecRef(ref.ref)
      .then(v => { if (v.error) setError(v.error); else { setTab('source'); setStack(s => [...s, v]); present(v) } })
      .catch(e => setError(String(e)))
  }

  function back() {
    present(stack[stack.length - 2])
    setStack(s => s.slice(0, -1))
  }

  return (
    <div role="complementary" aria-label="Spec" className="flex h-full min-h-0 w-full flex-col bg-[var(--color-card)] text-[var(--color-foreground)]">
      <div className="shrink-0 flex items-start gap-2 px-3 py-2">
        {stack.length > 1 && (
          <button type="button" onClick={back} aria-label="Back" title="Back" className="rounded p-1 hover:bg-[var(--color-muted)]"><ArrowLeft size={14} aria-hidden /></button>
        )}
        <div className="min-w-0 flex-1">
          <p className="truncate text-xs font-semibold" title={view?.name}>{view?.name ?? 'Spec'}</p>
          {view?.title && <p data-testid="spec-panel-title" className="break-all font-mono text-caption text-[var(--color-muted-foreground)]">{view.title} · line {view.first}{view.reformatted && ' (of the indented text)'}</p>}
        </div>
        <button ref={close} type="button" onClick={onClose} aria-label="Close the spec" title="Close (Esc)" className="rounded p-1 hover:bg-[var(--color-muted)]"><X size={14} aria-hidden /></button>
      </div>
      {load.about && <p className="shrink-0 truncate px-3 pb-2 text-caption" title={load.about}>{load.about}</p>}
      {!!view?.sections?.length && (
        <div role="tablist" aria-label="View of the spec" className="shrink-0 flex gap-1 px-3 pb-2">
          {(['structured', 'source'] as const).map(t => (
            <button key={t} type="button" role="tab" aria-selected={tab === t} onClick={() => setTab(t)} className={cn('rounded px-2 py-0.5 text-xs', tab === t ? 'bg-[var(--color-muted)] font-semibold' : 'text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)]')}>
              {t === 'structured' ? 'Structured' : 'Source'}
            </button>
          ))}
        </div>
      )}
      {view?.note && <p data-testid="spec-panel-note" className="shrink-0 px-3 pb-2 text-caption text-amber-400">{view.note}</p>}
      {error && <p role="alert" className="shrink-0 px-3 pb-2 text-xs text-red-400 break-words">{error}</p>}
      {!view && !error && <p className="flex items-center gap-2 px-3 text-xs text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
      {view && view.operations.length > 0 && <Operations key={view.name} view={view} onPick={jump} />}
      {view && (structured
        ? <SpecStructure key={`${load.id} ${stack.length}`} sections={view.sections!} />
        : <SourceLines view={view} mark={mark} goTo={goTo} onRef={follow} />)}
    </div>
  )
}
