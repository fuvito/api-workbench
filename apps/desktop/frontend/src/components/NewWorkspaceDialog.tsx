import { useEffect, useState } from 'react'
import { FolderPlus, Loader2 } from 'lucide-react'
import { createWorkspace } from '@/lib/bridge'
import { primaryButtonCls } from '@/lib/styles'
import { cn } from '@/lib/utils'
import { NewWorkspaceFields, useNewWorkspaceForm } from './NewWorkspaceFields'

const secondary = 'rounded border border-[var(--color-button-border)] px-3 py-1.5 text-xs text-[var(--color-foreground)] hover:bg-[var(--color-muted)]'

export function NewWorkspaceDialog({ onClose, onCreated }: { onClose: () => void; onCreated: (folder: string) => void }) {
  const form = useNewWorkspaceForm()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const ready = !!form.folder && !form.check?.notEmpty && !busy

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  async function create(e: React.FormEvent) {
    e.preventDefault()
    if (!ready) return
    setBusy(true)
    setError('')
    try {
      const result = await createWorkspace(form.location, form.name, form.description)
      if (result.error) setError(result.error)
      else onCreated(result.folder)
    } catch (err) {
      setError(String(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-6">
      <form role="dialog" aria-modal="true" aria-label="New workspace" onSubmit={e => void create(e)} className="flex flex-col w-full max-w-lg max-h-[90vh] rounded-lg bg-[var(--color-section)] shadow-2xl">
        <div className="flex items-center gap-3 px-5 py-3 shrink-0">
          <FolderPlus size={16} className="text-[var(--color-accent-text)] shrink-0" aria-hidden />
          <h2 className="text-sm font-semibold text-[var(--color-foreground)]">New workspace</h2>
        </div>
        <div className="px-5 py-2 overflow-auto text-[var(--color-foreground)]">
          <NewWorkspaceFields form={form} existing="refused" />
          {error && <p role="alert" className="mt-3 text-xs text-red-400">{error}</p>}
        </div>
        <div className="flex items-center justify-end gap-2 px-5 py-3 shrink-0">
          {busy && <Loader2 size={13} className="animate-spin text-[var(--color-muted-foreground)]" aria-label="Working" />}
          <button type="button" onClick={onClose} className={secondary}>Cancel</button>
          <button type="submit" disabled={!ready} className={cn(primaryButtonCls, 'rounded px-3 py-1.5 text-xs disabled:opacity-50')}>Create</button>
        </div>
      </form>
    </div>
  )
}
