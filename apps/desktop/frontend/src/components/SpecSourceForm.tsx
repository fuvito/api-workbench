import { useCallback, useEffect, useState, useRef } from 'react'
import { FolderOpen } from 'lucide-react'
import { getConformContext, pickSpecFile, viewSpec } from '@/lib/bridge'
import { ViewSpecButton } from './SpecButtons'
import { useMainSpec } from '@/lib/mainSpec'
import type { CliFile, SpecSource } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { buttonCls as baseButtonCls, inputCls, primaryButtonCls, sectionCaptionCls, selectCls } from '@/lib/styles'
import { LargeSpecsNote } from './LargeSpecsNote'

/** A spec another page asks a spec page to read. A new id asks again. */
export type SpecRequest = SpecSource & { id: number; /** Only choose the spec, as the sidebar does: the page reads it when asked */ select?: boolean }

// where the spec comes from: one at a time, so it is clear what the button will read
export type SpecWhere = 'workspace' | 'address' | 'file'
const WHERE: { id: SpecWhere; label: string }[] = [
  { id: 'workspace', label: 'In this workspace' },
  { id: 'address', label: 'Web address' },
  { id: 'file', label: 'File on disk' },
]

const fieldCls = cn(inputCls, 'px-2.5 py-1.5')
export const specButton = cn(baseButtonCls, 'px-2.5 py-1.5')
export const specCard = 'rounded-lg border border-[var(--color-border)] bg-[var(--color-section)]'

/**
 * What the spec pages (Spec Report, Agent Readiness) share about choosing a spec: the three places it can be, what
 * is chosen in each, and what the button will read. The page keeps the answer; this tells it when to forget it.
 */
export function useSpecSource({ workspacePath, request, onSelectionChange, onAsk, onError }: {
  workspacePath: string
  request?: SpecRequest | null
  /** Tells the sidebar which workspace spec is shown */
  onSelectionChange?: (specPath: string) => void
  /** The spec to read now, or null when the choice changed and nothing is read until the button is pressed */
  onAsk: (source: SpecSource | null) => void
  onError: (message: string) => void
}) {
  const [specs, setSpecs] = useState<CliFile[]>([])
  const [tooLarge, setTooLarge] = useState<string[]>([])
  const [leftOut, setLeftOut] = useState(0)
  const [where, setWhere] = useState<SpecWhere>('workspace')
  const [typed, setTyped] = useState('')
  const [picked, setPicked] = useState('')
  const [choice, setChoice] = useState('')

  const readSpecs = useCallback(() => {
    getConformContext().then(c => { setSpecs(c.specs); setTooLarge(c.specsTooLarge ?? []); setLeftOut(c.specsLeftOut ?? 0) }).catch(() => setSpecs([]))
  }, [])
  useEffect(() => { readSpecs() }, [workspacePath, readSpecs])

  // the workspace's main spec is where the form starts; what was chosen on the page is kept
  const main = useMainSpec(workspacePath)
  const touched = useRef(false)
  useEffect(() => {
    if (!main?.spec || touched.current || choice || typed || picked) return
    if (main.address) {
      setWhere('address')
      setTyped(main.spec)
    } else if (!main.missing) {
      setChoice(main.spec)
    }
  }, [main, specs]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!request) return
    touched.current = true
    setWhere('workspace')
    setTyped('')
    setPicked('')
    setChoice(request.specPath ?? '')
    onAsk(request.select ? null : { specPath: request.specPath, scenarioPath: request.scenarioPath })
  }, [request?.id]) // eslint-disable-line react-hooks/exhaustive-deps

  // a spec the scan does not list, named as the main spec or asked for by another page, is offered too
  const listed = [...specs]
  for (const path of [main && !main.address && !main.missing ? main.spec : '', choice]) {
    if (path && !listed.some(f => f.path === path)) listed.push({ path, label: path })
  }
  const chosen = choice
  const toRead = where === 'workspace' ? chosen : where === 'address' ? typed.trim() : picked
  const readLabel = where === 'workspace' ? (listed.find(f => f.path === chosen)?.label ?? chosen) : toRead
  useEffect(() => { onSelectionChange?.(chosen) }, [chosen]) // eslint-disable-line react-hooks/exhaustive-deps

  function chooseWhere(next: SpecWhere) {
    touched.current = true
    setWhere(next)
    onAsk(null)
    onError('')
  }
  function edit(set: (v: string) => void, value: string) {
    touched.current = true
    set(value)
    onAsk(null)
  }

  async function browse() {
    try {
      const file = await pickSpecFile()
      if (file.error) onError(file.error)
      else if (file.path) edit(setPicked, file.path)
    } catch (e) {
      onError(String(e))
    }
  }

  return {
    specs: listed, tooLarge, leftOut, readSpecs, where, chooseWhere, typed, picked, chosen, toRead, readLabel, browse,
    setTyped: (v: string) => edit(setTyped, v),
    setChoice: (v: string) => edit(setChoice, v),
  }
}

export type SpecSourceState = ReturnType<typeof useSpecSource>

/** Where the spec comes from, as one choice of a few. */
export function SpecWhereSwitch<T extends SpecWhere>({ labelledBy, options, value, onChange }: {
  labelledBy: string
  options: { id: T; label: string }[]
  value: T
  onChange: (next: T) => void
}) {
  return (
    <div role="radiogroup" aria-labelledby={labelledBy} className="inline-flex self-start rounded border border-[var(--color-button-border)] overflow-hidden">
      {options.map(w => (
        <button
          key={w.id}
          type="button"
          role="radio"
          aria-checked={value === w.id}
          onClick={() => onChange(w.id)}
          className={cn('px-3 py-1.5 text-xs transition-colors', value === w.id ? 'bg-[var(--color-muted)] font-semibold ring-2 ring-inset ring-[var(--color-accent)]' : 'hover:bg-[var(--color-muted)]')}
        >
          {w.label}
        </button>
      ))}
    </div>
  )
}

/** The form that asks where the spec is, then which one, with the one main button. */
export function SpecSourceForm({ label, idPrefix, submitLabel, source, onSubmit }: {
  label: string
  idPrefix: string
  submitLabel: string
  source: SpecSourceState
  onSubmit: () => void
}) {
  const s = source
  return (
    <form
      aria-label={label}
      className={cn('shrink-0 flex flex-col gap-4 max-w-3xl p-4', specCard)}
      onSubmit={e => { e.preventDefault(); if (s.toRead) onSubmit() }}
    >
      <div className="flex flex-col gap-2">
        <span id={`${idPrefix}-where`} className={sectionCaptionCls}>1. Where is the spec?</span>
        <SpecWhereSwitch labelledBy={`${idPrefix}-where`} options={WHERE} value={s.where} onChange={s.chooseWhere} />
      </div>

      <div className="flex flex-col gap-1.5">
        <span className={sectionCaptionCls}>2. Choose it</span>
        {s.where === 'workspace' && (
          <>
            <label htmlFor={`${idPrefix}-workspace`} className="font-medium">Spec in this workspace</label>
            <select id={`${idPrefix}-workspace`} value={s.chosen} onFocus={s.readSpecs} onChange={e => s.setChoice(e.target.value)} className={cn(selectCls, 'px-2.5 py-1.5')}>
              <option value="">{s.specs.length === 0 ? 'No spec found in the workspace' : 'Choose a spec…'}</option>
              {s.specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
            <LargeSpecsNote names={s.tooLarge} leftOut={s.leftOut} />
          </>
        )}
        {s.where === 'address' && (
          <>
            <label htmlFor={`${idPrefix}-address`} className="font-medium">Web address of the spec</label>
            <input
              id={`${idPrefix}-address`}
              value={s.typed}
              spellCheck={false}
              onChange={e => s.setTyped(e.target.value)}
              placeholder="https://example.com/openapi.json"
              className={cn(fieldCls, 'font-mono')}
            />
            <span className="text-caption text-[var(--color-muted-foreground)]">Paste the address of the spec file itself.</span>
          </>
        )}
        {s.where === 'file' && (
          <>
            <span className="font-medium">File on this computer</span>
            <div className="flex items-center gap-2">
              <output data-testid="spec-source-file" className={cn(fieldCls, 'flex-1 min-w-0 truncate font-mono', !s.picked && 'text-[var(--color-muted-foreground)]')}>
                {s.picked || 'No file chosen'}
              </output>
              <button type="button" onClick={() => void s.browse()} className={cn(specButton, 'flex items-center gap-1.5 shrink-0')}>
                <FolderOpen size={12} aria-hidden /> Choose file…
              </button>
            </div>
            <span className="text-caption text-[var(--color-muted-foreground)]">Up to 64 MB.</span>
          </>
        )}
      </div>

      <div className="flex justify-end gap-2 border-t border-[var(--color-border)] pt-3">
        <ViewSpecButton load={() => viewSpec({ specPath: s.toRead })} disabled={!s.toRead} />
        <button type="submit" disabled={!s.toRead} className={cn(primaryButtonCls, 'px-4 py-1.5 text-xs')}>{submitLabel}</button>
      </div>
    </form>
  )
}

/** The one line a form folds into once a report shows. */
export function SpecReadSummary({ label, again, onAgain, onChange }: { label: string; again: string; onAgain: () => void; onChange: () => void }) {
  return (
    <div data-testid="spec-read-summary" className={cn('shrink-0 flex flex-wrap items-center gap-3 px-4 py-2.5', specCard)}>
      <span className={sectionCaptionCls}>Spec</span>
      <span className="flex-1 min-w-[12rem] font-mono break-all">{label}</span>
      <button type="button" onClick={onChange} className={specButton}>Change spec</button>
      <button type="button" onClick={onAgain} className={specButton}>{again}</button>
    </div>
  )
}
