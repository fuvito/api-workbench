import { ArrowDown, ArrowUp, X } from 'lucide-react'
import type { FindOptions } from '@/lib/findInLines'
import { inputCls } from '@/lib/styles'
import { cn } from '@/lib/utils'

const OPTIONS: { key: keyof FindOptions; text: string; label: string; keys: string; code: string }[] = [
  { key: 'matchCase', text: 'Cc', label: 'Match case', keys: 'Alt+C', code: 'KeyC' },
  { key: 'words', text: 'W', label: 'Words', keys: 'Alt+W', code: 'KeyW' },
  { key: 'regex', text: '.*', label: 'Regex', keys: 'Alt+X', code: 'KeyX' },
]
const button = 'rounded p-1 hover:bg-[var(--color-muted)] disabled:opacity-40'

export function SpecFindBar({ inputRef, query, options, at, total, more, bad, onQuery, onOptions, onMove, onClose }: {
  inputRef: React.Ref<HTMLInputElement>
  query: string
  options: FindOptions
  at: number
  total: number
  more: boolean
  bad: boolean
  onQuery: (query: string) => void
  onOptions: (options: FindOptions) => void
  onMove: (step: 1 | -1) => void
  onClose: () => void
}) {
  const toggle = (key: keyof FindOptions) => onOptions({ ...options, [key]: !options[key] })

  function onKeyDown(e: React.KeyboardEvent) {
    const option = e.altKey ? OPTIONS.find(o => o.code === e.code) : undefined
    if (option) { e.preventDefault(); toggle(option.key) }
    else if (e.key === 'Enter') { e.preventDefault(); onMove(e.shiftKey ? -1 : 1) }
  }

  return (
    <div role="search" aria-label="Search in the spec" onKeyDown={onKeyDown} className="shrink-0 flex items-center gap-1 px-3 pb-2">
      <input ref={inputRef} data-spec-search autoFocus aria-label="Search text" value={query} onChange={e => onQuery(e.target.value)} placeholder="Search" spellCheck={false} className={cn(inputCls, 'min-w-0 flex-1 px-2 py-1 font-mono text-xs')} />
      {OPTIONS.map(o => (
        <button key={o.key} type="button" aria-label={o.label} aria-pressed={options[o.key]} title={`${o.label} (${o.keys})`} onClick={() => toggle(o.key)} className={cn('rounded border px-1.5 py-0.5 font-mono text-caption', options[o.key] ? 'border-[var(--color-accent)] bg-[var(--color-accent)]/20' : 'border-transparent text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)]')}>{o.text}</button>
      ))}
      <span data-testid="spec-search-count" role="status" className={cn('shrink-0 px-1 text-caption tabular-nums', (bad || (query && !total)) && 'text-red-400')}>
        {bad ? 'bad pattern' : !query ? '' : !total ? 'no results' : `${at + 1}/${total}${more ? '+' : ''}`}
      </span>
      <button type="button" aria-label="Previous match" title="Previous (Shift+Enter)" disabled={!total} onClick={() => onMove(-1)} className={button}><ArrowUp size={13} aria-hidden /></button>
      <button type="button" aria-label="Next match" title="Next (Enter)" disabled={!total} onClick={() => onMove(1)} className={button}><ArrowDown size={13} aria-hidden /></button>
      <button type="button" aria-label="Close the search" title="Close (Esc)" onClick={onClose} className={button}><X size={13} aria-hidden /></button>
    </div>
  )
}
