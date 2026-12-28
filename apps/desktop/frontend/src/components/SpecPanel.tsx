import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { ArrowLeft, ChevronDown, ChevronRight, Loader2, Search, X } from 'lucide-react'
import { viewSpecRef } from '@/lib/bridge'
import type { SpecView } from '@/lib/bridge'
import { methodClass, methodLabel } from '@/lib/methodColors'
import { inputCls } from '@/lib/styles'
import { findInLines } from '@/lib/findInLines'
import { proseLines, specSpans } from '@/lib/specColors'
import type { Span } from '@/lib/specColors'
import { foldRanges, outline, reveal, visibleLines } from '@/lib/specFold'
import type { FindOptions, Match } from '@/lib/findInLines'
import { SpecFindBar } from './SpecFindBar'
import { SpecStructure } from './SpecStructure'
import { cn } from '@/lib/utils'

const ROW = 18
const OVERSCAN = 20
// drawn when the height is not known yet, so the first lines are there before it is measured
const UNMEASURED_ROWS = 80
const foldCls = 'rounded border border-[var(--color-button-border)] px-2 py-0.5 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50'

type Ref = { ref: string; target: number; line: number }

// A line cut where a colour, a match or the reference starts or ends, so all can be shown on it.
// A match is not coloured: its own background is what has to be read.
function LineText({ text, spans, reference, matches, current, onRef }: {
  text: string
  spans: Span[]
  reference?: Ref
  matches?: Match[]
  current?: Match
  onRef: (ref: Ref) => void
}) {
  const refFrom = reference ? text.indexOf(reference.ref) : -1
  const refTo = refFrom < 0 ? -1 : refFrom + reference!.ref.length
  if (!matches && refFrom < 0 && spans.length === 0) return <span>{text}</span>
  const edges = [...spans, ...(matches ?? [])].flatMap(m => [m.from, m.to])
  const cuts = [...new Set([0, text.length, ...edges, ...(refFrom < 0 ? [] : [refFrom, refTo])])].sort((a, b) => a - b)
  const piece = (from: number, to: number) => {
    const match = matches?.find(m => from >= m.from && to <= m.to)
    const part = text.slice(from, to)
    if (!match) return <span key={from} className={spans.find(s => from >= s.from && to <= s.to)?.className}>{part}</span>
    return <mark key={from} data-current={match === current || undefined} className={cn('rounded-sm text-inherit', match === current ? 'bg-amber-400/70 outline outline-1 outline-amber-400' : 'bg-amber-400/30')}>{part}</mark>
  }
  const pieces = (from: number, to: number) => cuts.slice(0, -1).map((c, i) => c >= from && cuts[i + 1] <= to ? piece(c, cuts[i + 1]) : null)
  if (refFrom < 0) return <span>{pieces(0, text.length)}</span>
  return (
    <span>
      {pieces(0, refFrom)}
      <button type="button" onClick={() => onRef(reference!)} title="Show what this refers to" className="underline text-[var(--color-accent-text)]">{pieces(refFrom, refTo)}</button>
      {pieces(refTo, text.length)}
    </span>
  )
}

// The lines of a spec. Only those on screen are drawn, so a spec of any length scrolls.
function SourceLines({ view, mark, goTo, onRef, matches, current, ranges, folded, setFolded }: {
  view: SpecView
  ranges: Map<number, number>
  folded: Set<number>
  setFolded: (next: (now: Set<number>) => Set<number>) => void
  mark: [number, number]
  goTo: { line: number; id: number }
  onRef: (ref: Ref) => void
  matches: Match[]
  current?: Match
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

  const byLine = useMemo(() => {
    const out = new Map<number, Match[]>()
    for (const m of matches) out.set(m.line, [...(out.get(m.line) ?? []), m])
    return out
  }, [matches])

  const prose = useMemo(() => proseLines(view.lines), [view.lines])
  const methods = useMemo(() => {
    const at = new Map(view.operations.map(o => [o.line, o.method]))
    // a part of a spec lists no operations; its title starts with the method of its first line
    const method = view.operations.length === 0 ? /^[A-Z]+(?= \/)/.exec(view.title)?.[0] : undefined
    return method ? at.set(view.first, method) : at
  }, [view])
  const shown = useMemo(() => visibleLines(view.lines.length, ranges, folded), [view.lines, ranges, folded])

  // The line to scroll to, once what held it is open and drawn.
  const want = useRef<{ line: number; match: boolean } | null>(null)
  const [asked, setAsked] = useState(0)
  const show = (line: number, match: boolean) => {
    want.current = { line, match }
    setFolded(now => reveal(now, ranges, line))
    setAsked(n => n + 1)
  }
  useLayoutEffect(() => { show(goTo.line > 0 ? goTo.line - view.first : -1, false) }, [view, goTo])
  // the current match is brought into view, sideways too
  useLayoutEffect(() => { if (current) show(current.line, true) }, [current])

  useLayoutEffect(() => {
    const el = box.current
    if (!el || !want.current) return
    const { line, match } = want.current
    const row = line < 0 ? 0 : shown.indexOf(line)
    if (row < 0) return
    want.current = null
    const y = row * ROW
    if (!match) el.scrollTop = Math.max(0, y - 2 * ROW)
    else if (y < el.scrollTop || y > el.scrollTop + el.clientHeight - 2 * ROW) el.scrollTop = Math.max(0, y - el.clientHeight / 2)
    setTop(el.scrollTop)
  }, [asked, shown])
  useEffect(() => {
    box.current?.querySelector('mark[data-current]')?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
  }, [current, top, shown])

  const from = Math.max(0, Math.min(Math.floor(top / ROW) - OVERSCAN, shown.length - 1))
  const rows = height ? Math.ceil(height / ROW) + 2 * OVERSCAN : UNMEASURED_ROWS
  const to = Math.min(shown.length, from + rows)
  const digits = String(view.first + view.lines.length).length
  const toggle = (line: number) => setFolded(now => {
    const next = new Set(now)
    if (!next.delete(line)) next.add(line)
    return next
  })

  return (
    <div ref={box} tabIndex={0} role="region" aria-label="Spec source" onScroll={e => setTop(e.currentTarget.scrollTop)} className="flex-1 min-h-0 overflow-auto border-t border-[var(--color-border)] py-1 font-mono text-caption focus:outline-none focus-visible:ring-1 focus-visible:ring-[var(--color-accent)]">
      <div style={{ height: shown.length * ROW, position: 'relative' }} className="min-w-full w-max">
        <div style={{ position: 'absolute', top: from * ROW, left: 0 }} className="min-w-full">
          {shown.slice(from, to).map(at => {
            const text = view.lines[at]
            const n = view.first + at
            const isFolded = folded.has(at)
            const marked = n >= mark[0] && n <= mark[1]
            const ref = view.refs.find(r => r.line === n)
            return (
              <div key={n} data-line={n} data-marked={marked || undefined} style={{ height: ROW, lineHeight: `${ROW}px` }} className={cn('flex whitespace-pre border-l-2 pr-4', marked ? 'border-[var(--color-accent)] bg-[var(--color-accent)]/15' : 'border-transparent')}>
                <span aria-hidden className="select-none shrink-0 pr-1 pl-2 text-right text-[var(--color-muted-foreground)]" style={{ minWidth: `${digits + 3}ch` }}>{n}</span>
                {ranges.has(at)
                  ? <button type="button" onClick={() => toggle(at)} aria-expanded={!isFolded} aria-label={`${isFolded ? 'Unfold' : 'Fold'} line ${n}`} className="mr-1 flex w-4 shrink-0 select-none items-center justify-center text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]">{isFolded ? <ChevronRight size={12} aria-hidden /> : <ChevronDown size={12} aria-hidden />}</button>
                  : <span className="mr-1 w-4 shrink-0" />}
                <LineText text={text} spans={prose.has(at) ? [] : specSpans(text, methods.get(n))} reference={ref} matches={byLine.get(at)} current={current} onRef={onRef} />
                {isFolded && <button type="button" onClick={() => toggle(at)} aria-label={`Show the lines folded at line ${n}`} className="ml-2 select-none text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]">…</button>}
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
export function SpecPanel({ load, onFix, onClose }: { load: { id: number; run: () => Promise<SpecView>; about?: string }; onFix?: () => void; onClose: () => void }) {
  const [stack, setStack] = useState<SpecView[]>([])
  const [error, setError] = useState('')
  const [mark, setMark] = useState<[number, number]>([0, 0])
  const [goTo, setGoTo] = useState({ line: 0, id: 0 })
  const close = useRef<HTMLButtonElement>(null)
  const view = stack[stack.length - 1]
  const [tab, setTab] = useState<'source' | 'structured'>('source')
  const [finding, setFinding] = useState(false)
  const [query, setQuery] = useState('')
  const [options, setOptions] = useState<FindOptions>({ matchCase: false, words: false, regex: false })
  const [index, setIndex] = useState(0)
  const search = useRef<HTMLInputElement>(null)
  const lines = view?.lines
  const ranges = useMemo(() => foldRanges(lines ?? []), [lines])
  const [fold, setFold] = useState<{ of: SpecView | undefined; lines: Set<number> }>({ of: undefined, lines: new Set() })
  // what was folded belongs to the text it was folded in
  const folded = fold.of === view ? fold.lines : new Set<number>()
  const setFolded = useCallback((next: (now: Set<number>) => Set<number>) => setFold(f => {
    const now = f.of === view ? f.lines : new Set<number>()
    const lines = next(now)
    return lines === now ? f : { of: view, lines }
  }), [view])
  const found = useMemo(() => findInLines(finding && lines ? lines : [], query, options), [finding, lines, query, options])
  const at = Math.min(index, Math.max(0, found.matches.length - 1))
  const current = found.matches[at]
  const structured = !finding && tab === 'structured' && !!view?.sections?.length

  const openSearch = useCallback(() => {
    const selected = window.getSelection()?.toString() ?? ''
    if (selected && !selected.includes('\n')) setQuery(selected)
    setFinding(true)
    setTab('source')
    search.current?.focus()
    search.current?.select()
  }, [])
  const move = (step: 1 | -1) => setIndex((at + step + found.matches.length) % (found.matches.length || 1))

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f') {
        e.preventDefault()
        e.stopPropagation()
        openSearch()
      } else if (e.key === 'F3' && finding) {
        e.preventDefault()
        move(e.shiftKey ? -1 : 1)
      } else if (e.key === 'Escape' && finding && (e.target as Element).closest?.('[role="search"]')) {
        e.stopPropagation()
        setFinding(false)
        close.current?.focus()
      }
    }
    window.addEventListener('keydown', onKey, true)
    return () => window.removeEventListener('keydown', onKey, true)
  })

  const present = useCallback((v: SpecView) => {
    setMark([v.markFrom, v.markTo])
    setGoTo(g => ({ line: v.markFrom, id: g.id + 1 }))
  }, [])

  useEffect(() => {
    let current = true
    setStack([])
    setError('')
    setTab('source')
    setFinding(false)
    setQuery('')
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
        <button type="button" onClick={openSearch} disabled={!view} aria-label="Search in the spec" title="Search (Ctrl+F)" className="rounded p-1 hover:bg-[var(--color-muted)] disabled:opacity-40"><Search size={14} aria-hidden /></button>
        <button ref={close} type="button" onClick={onClose} aria-label="Close the spec" title="Close (Esc)" className="rounded p-1 hover:bg-[var(--color-muted)]"><X size={14} aria-hidden /></button>
      </div>
      {load.about && <p className="shrink-0 truncate px-3 pb-2 text-caption" title={load.about}>{load.about}</p>}
      {onFix && <button type="button" onClick={onFix} className="shrink-0 self-start mx-3 mb-2 rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]">How to fix</button>}
      {!!view?.sections?.length && (
        <div role="tablist" aria-label="View of the spec" className="shrink-0 self-start mx-3 mb-2 inline-flex overflow-hidden rounded border border-[var(--color-button-border)]">
          {(['source', 'structured'] as const).map(t => (
            <button key={t} type="button" role="tab" aria-selected={tab === t} onClick={() => { setTab(t); if (t === 'structured') setFinding(false) }} className={cn('px-4 py-1 text-xs transition-colors', tab === t ? 'bg-[var(--color-muted)] font-semibold ring-2 ring-inset ring-[var(--color-accent)]' : 'text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)]')}>
              {t === 'structured' ? 'Structured' : 'Source'}
            </button>
          ))}
        </div>
      )}
      {view?.note && <p data-testid="spec-panel-note" className="shrink-0 px-3 pb-2 text-caption text-amber-400">{view.note}</p>}
      {error && <p role="alert" className="shrink-0 px-3 pb-2 text-xs text-red-400 break-words">{error}</p>}
      {!view && !error && <p className="flex items-center gap-2 px-3 text-xs text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
      {finding && view && (
        <SpecFindBar
          inputRef={search} query={query} options={options} at={at} total={found.matches.length} more={found.more} bad={found.bad}
          onQuery={q => { setQuery(q); setIndex(0) }} onOptions={o => { setOptions(o); setIndex(0) }} onMove={move}
          onClose={() => { setFinding(false); close.current?.focus() }}
        />
      )}
      {view && view.operations.length > 0 && <Operations key={view.name} view={view} onPick={jump} />}
      {view && view.operations.length > 0 && !structured && (
        <div className="shrink-0 flex gap-2 px-3 pb-2">
          <button type="button" onClick={() => { setFolded(() => outline(ranges, view.operations.map(o => o.line - view.first))); setGoTo(g => ({ line: 0, id: g.id + 1 })) }} className={foldCls}>Outline</button>
          <button type="button" onClick={() => setFolded(() => new Set())} disabled={folded.size === 0} className={foldCls}>Unfold all</button>
        </div>
      )}
      {view && (structured
        ? <SpecStructure key={`${load.id} ${stack.length}`} sections={view.sections!} />
        : <SourceLines view={view} mark={mark} goTo={goTo} onRef={follow} matches={found.matches} current={current} ranges={ranges} folded={folded} setFolded={setFolded} />)}
    </div>
  )
}
