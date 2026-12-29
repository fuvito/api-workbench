import { useEffect, useState, type ReactNode } from 'react'
import { getConformContext, pickSpecFile, viewSpec } from '@/lib/bridge'
import type { CliFile, MainSpec } from '@/lib/bridge'
import { ViewSpecButton } from '@/components/SpecButtons'
import { changeMainSpec } from '@/lib/mainSpec'
import { inputCls } from '@/lib/styles'
import { cn } from '@/lib/utils'

const ADDRESS = 'address:'
const button = 'rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50'

/** The main spec in the Workspace page's Specs card: the one the other pages start with. */
export function MainSpecSection({ workspacePath, main, onChanged, children }: {
  workspacePath: string
  main: MainSpec | null
  onChanged: () => void
  /** How scenarios use it */
  children?: ReactNode
}) {
  const [editing, setEditing] = useState(false)
  const [specs, setSpecs] = useState<CliFile[]>([])
  const [choice, setChoice] = useState('')
  const [address, setAddress] = useState('')
  const [error, setError] = useState('')

  useEffect(() => { setEditing(false); setError('') }, [workspacePath])
  useEffect(() => {
    if (!editing) return
    getConformContext().then(c => setSpecs(c.specs)).catch(() => setSpecs([]))
  }, [editing])

  const value = choice === ADDRESS ? address.trim() : choice
  const valid = choice === ADDRESS ? /^https?:\/\/\S/.test(value) : !!value

  async function save(spec: string) {
    setError('')
    try {
      const result = await changeMainSpec(spec)
      if (result.error) { setError(result.error); return }
      setEditing(false)
      onChanged()
    } catch (e) {
      setError(String(e))
    }
  }

  async function chooseFile() {
    setError('')
    try {
      const file = await pickSpecFile()
      if (file.error) setError(file.error)
      else if (file.path) setChoice(file.path)
    } catch (e) {
      setError(String(e))
    }
  }

  function edit() {
    setChoice(main?.address ? ADDRESS : main?.spec ?? '')
    setAddress(main?.address ? main.spec : '')
    setError('')
    setEditing(true)
  }

  return (
    <section aria-label="Main spec" className="px-4 pb-4 text-xs flex flex-col gap-2">
      <h3 className="font-semibold">Main spec</h3>
      {main?.written
        ? <p className="font-mono break-all">{main.written}{main.missing && <span className="ml-2 font-sans text-amber-400">the file is not there</span>}</p>
        : <p className="text-[var(--color-muted-foreground)]">Optional. The spec the other pages start with.</p>}
      {children}
      {(error || main?.error) && <p role="alert" className="text-red-400 break-words">{error || main?.error}</p>}
      {editing ? (
        <div className="flex flex-col gap-2">
          <select aria-label="Choose the main spec" value={choice} onChange={e => setChoice(e.target.value)} className={cn(inputCls, 'px-2 py-1 text-xs')}>
            <option value="">Choose a spec…</option>
            {specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            {choice && choice !== ADDRESS && !specs.some(f => f.path === choice) && <option value={choice}>{choice}</option>}
            <option value={ADDRESS}>Web address…</option>
          </select>
          <button type="button" onClick={() => void chooseFile()} className={cn(button, 'self-start')}>Choose file…</button>
          {choice === ADDRESS && (
            <input aria-label="Web address of the main spec" value={address} onChange={e => setAddress(e.target.value)} onKeyDown={e => { if (e.key === 'Enter' && valid) void save(value) }} placeholder="https://example.com/openapi.json" spellCheck={false} className={cn(inputCls, 'px-2 py-1 text-xs font-mono')} />
          )}
          <div className="flex gap-2">
            <button type="button" disabled={!valid} onClick={() => void save(value)} className={button}>Save</button>
            <button type="button" onClick={() => { setEditing(false); setError('') }} className={button}>Cancel</button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          <button type="button" onClick={edit} className={button}>{main?.written ? 'Change' : 'Set'}</button>
          {main?.spec && !main.missing && <ViewSpecButton load={() => viewSpec({ specPath: main.spec })} />}
          {main?.written && <button type="button" onClick={() => void save('')} className={button}>Remove</button>}
        </div>
      )}
    </section>
  )
}
