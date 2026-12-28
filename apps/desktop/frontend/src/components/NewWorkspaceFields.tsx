import { useEffect, useState } from 'react'
import { FolderOpen } from 'lucide-react'
import { newWorkspaceLocation, pickWorkspaceLocation, workspaceFolder } from '@/lib/bridge'
import type { NewWorkspace } from '@/lib/bridge'
import { inputCls, sectionCaptionCls } from '@/lib/styles'
import { cn } from '@/lib/utils'

const button = 'inline-flex items-center gap-1.5 shrink-0 whitespace-nowrap rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]'

export type NewWorkspaceForm = ReturnType<typeof useNewWorkspaceForm>

/**
 * Name, location and description of a workspace that is about to be made. suggestedName is offered
 * until the reader types a name of their own.
 */
export function useNewWorkspaceForm({ initialName = '', initialLocation = '', suggestedName = '' } = {}) {
  const [typed, setTyped] = useState<string | null>(initialName || null)
  const [location, setLocation] = useState(initialLocation)
  const [description, setDescription] = useState('')
  const [checked, setChecked] = useState<{ of: string; result: NewWorkspace } | null>(null)
  // a title may hold what a folder name cannot
  const name = typed ?? suggestedName.replace(/[<>:"/\\|?*]+/g, ' ').replace(/\s+/g, ' ').replace(/^[ .]+|[ .]+$/g, '').slice(0, 100)
  const of = JSON.stringify([location, name])

  useEffect(() => {
    if (initialLocation) return
    newWorkspaceLocation().then(path => setLocation(now => now || path)).catch(() => {})
  }, [initialLocation])

  useEffect(() => {
    if (!name || !location.trim()) return
    let current = true
    workspaceFolder(location, name)
      .then(result => { if (current) setChecked({ of, result }) })
      .catch(e => { if (current) setChecked({ of, result: { folder: '', error: String(e) } }) })
    return () => { current = false }
  }, [of, name, location])

  // only an answer about what is in the fields now counts
  const check = name && location.trim() && checked?.of === of ? checked.result : null

  return { name, setName: setTyped, location, setLocation, description, setDescription, check, folder: check && !check.error ? check.folder : '' }
}

/** The three fields, with the folder that will be made under them. */
export function NewWorkspaceFields({ form, existing }: { form: NewWorkspaceForm; existing: 'refused' | 'kept' }) {
  const [error, setError] = useState('')

  async function choose() {
    setError('')
    try {
      const path = await pickWorkspaceLocation()
      if (path) form.setLocation(path)
    } catch (e) {
      setError(String(e))
    }
  }

  const input = cn(inputCls, 'w-full px-2.5 py-1.5 text-xs')
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <label htmlFor="ws-name" className={sectionCaptionCls}>Name</label>
        <input id="ws-name" autoFocus value={form.name} spellCheck={false} placeholder="shop-api" onChange={e => form.setName(e.target.value)} className={input} />
      </div>
      <div className="flex flex-col gap-1.5">
        <label htmlFor="ws-location" className={sectionCaptionCls}>Location</label>
        <div className="flex gap-2">
          <input id="ws-location" value={form.location} spellCheck={false} onChange={e => form.setLocation(e.target.value)} className={cn(input, 'flex-1 min-w-0 font-mono')} />
          <button type="button" onClick={() => void choose()} className={button}><FolderOpen size={12} aria-hidden /> Choose…</button>
        </div>
        {form.check?.error
          ? <p role="alert" className="text-caption text-red-400">{form.check.error}</p>
          : form.folder && (form.check?.notEmpty
            ? <p data-testid="ws-folder" className="text-caption text-amber-400 break-all">
                {existing === 'refused'
                  ? `${form.folder} is not empty: use Open Workspace for it, or choose another name.`
                  : `${form.folder} is not empty: the files in it are kept.`}
              </p>
            : <p data-testid="ws-folder" className="text-caption text-[var(--color-muted-foreground)] break-all">Will be created: {form.folder}</p>)}
        {error && <p role="alert" className="text-caption text-red-400">{error}</p>}
      </div>
      <div className="flex flex-col gap-1.5">
        <label htmlFor="ws-description" className={sectionCaptionCls}>Description (optional)</label>
        <textarea id="ws-description" rows={2} value={form.description} onChange={e => form.setDescription(e.target.value)} className={cn(input, 'resize-y')} />
      </div>
    </div>
  )
}
