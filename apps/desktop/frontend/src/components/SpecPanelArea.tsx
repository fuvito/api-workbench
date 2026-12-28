import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import type { SpecView } from '@/lib/bridge'
import { SpecPanelContext } from '@/lib/specPanel'
import type { Advice } from '@/lib/specPanel'
import { cn } from '@/lib/utils'
import { FixPanel } from './FixPanel'
import { SpecPanel } from './SpecPanel'

const MIN = 320
const MAX = 720
const DEFAULT = 440
// the page beside the panel keeps at least this much; with less the panel goes over the page
const PAGE_MIN = 560
const KEY = 'ui.specPanelWidth'

type Shown = { id: number; overDialog: boolean; about?: string; advice?: Advice; run?: () => Promise<SpecView>; fixing: boolean }

const clamp = (w: number) => Math.min(MAX, Math.max(MIN, w))

/** The page and, on its right, the Spec panel that anything inside can open. */
export function SpecPanelArea({ resetKey, children }: { resetKey: string; children: ReactNode }) {
  const [load, setLoad] = useState<Shown | null>(null)
  const [width, setWidth] = useState(() => clamp(Number.parseInt(localStorage.getItem(KEY) ?? '', 10) || DEFAULT))
  const [room, setRoom] = useState(0)
  const area = useRef<HTMLDivElement>(null)
  const opener = useRef<HTMLElement | null>(null)
  const count = useRef(0)

  const close = useCallback(() => {
    setLoad(null)
    opener.current?.focus()
  }, [])
  const api = useMemo(() => {
    const open = (next: Omit<Shown, 'id'>) => {
      const from = document.activeElement as HTMLElement | null
      if (from && !from.closest('[data-spec-panel]')) opener.current = from
      setLoad({ id: ++count.current, ...next })
    }
    return {
      show: (run: () => Promise<SpecView>, options?: { overDialog?: boolean; about?: string; advice?: Advice }) =>
        open({ run, overDialog: !!options?.overDialog, about: options?.about, advice: options?.advice, fixing: false }),
      advise: (advice: Advice, run?: () => Promise<SpecView>) => open({ advice, run, about: advice.evidence, overDialog: false, fixing: true }),
      close,
    }
  }, [close])

  // the other view of the same finding
  const turn = (fixing: boolean) => setLoad(now => now && { ...now, id: ++count.current, fixing })

  // another tab or workspace: what was shown belongs to the page left behind
  useEffect(() => { setLoad(null) }, [resetKey])

  useEffect(() => {
    const el = area.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const watch = new ResizeObserver(() => setRoom(el.clientWidth))
    watch.observe(el)
    return () => watch.disconnect()
  }, [])

  useEffect(() => {
    if (!load) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      // the open list of operations closes first
      if ((e.target as Element).closest?.('[data-spec-find][aria-expanded="true"]')) return
      // and so does the search
      if ((e.target as Element).closest?.('[data-spec-panel] [role="search"]')) return
      e.stopPropagation()
      close()
    }
    window.addEventListener('keydown', onKey, true)
    return () => window.removeEventListener('keydown', onKey, true)
  }, [load, close])

  function resize(next: number) {
    const w = clamp(next)
    setWidth(w)
    localStorage.setItem(KEY, String(w))
  }

  function drag(e: React.MouseEvent) {
    e.preventDefault()
    const start = e.clientX
    const move = (m: MouseEvent) => resize(width + start - m.clientX)
    const up = () => { window.removeEventListener('mousemove', move); window.removeEventListener('mouseup', up) }
    window.addEventListener('mousemove', move)
    window.addEventListener('mouseup', up)
  }

  const beside = !load?.overDialog && room - width >= PAGE_MIN

  return (
    <SpecPanelContext.Provider value={api}>
      <div ref={area} className="relative flex flex-1 min-w-0 min-h-0">
        {children}
        {load && (
          <div
            data-spec-panel
            data-testid="spec-panel"
            data-placement={beside ? 'beside' : 'over'}
            style={{ width, maxWidth: '100%' }}
            className={cn('flex shrink-0 border-l border-[var(--color-border)]', load.overDialog ? 'fixed inset-y-0 right-0 z-[60] shadow-2xl' : !beside && 'absolute inset-y-0 right-0 z-40 shadow-2xl')}
          >
            <div
              role="separator"
              aria-orientation="vertical"
              aria-label="Width of the spec panel"
              aria-valuenow={width}
              aria-valuemin={MIN}
              aria-valuemax={MAX}
              tabIndex={0}
              onMouseDown={drag}
              onKeyDown={e => { if (e.key === 'ArrowLeft') resize(width + 20); if (e.key === 'ArrowRight') resize(width - 20) }}
              className="w-1 shrink-0 cursor-col-resize hover:bg-[var(--color-accent)] focus:bg-[var(--color-accent)] focus:outline-none"
            />
            <div className="min-w-0 flex-1">
              {load.fixing && load.advice
                ? <FixPanel id={load.id} advice={load.advice} onViewSpec={load.run && (() => turn(false))} onClose={close} />
                : <SpecPanel load={load as Shown & { run: () => Promise<SpecView> }} onFix={load.advice && (() => turn(true))} onClose={close} />}
            </div>
          </div>
        )}
      </div>
    </SpecPanelContext.Provider>
  )
}
