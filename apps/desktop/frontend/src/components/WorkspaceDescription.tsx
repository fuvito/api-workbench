import { useCallback, useEffect, useState } from 'react'
import { getWorkspaceDescriptions, setWorkspaceDescription } from '@/lib/bridge'
import { inputCls, sectionCaptionCls } from '@/lib/styles'
import { cn } from '@/lib/utils'

const button = 'rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]'

/** The Workspace page's card for the description: shown only, no command reads it. */
export function WorkspaceDescription({ workspacePath, onChanged }: { workspacePath: string; onChanged: () => void }) {
  const [saved, setSaved] = useState('')
  const [draft, setDraft] = useState<string | null>(null)
  const [error, setError] = useState('')

  const read = useCallback(() => getWorkspaceDescriptions([workspacePath]).then(d => d[workspacePath] ?? ''), [workspacePath])
  useEffect(() => {
    let current = true
    setSaved('')
    setDraft(null)
    setError('')
    read().then(text => { if (current) setSaved(text) }).catch(() => {})
    return () => { current = false }
  }, [read])

  async function save() {
    setError('')
    try {
      const problem = await setWorkspaceDescription(draft ?? '')
      if (problem) { setError(problem); return }
      setSaved(await read())
      setDraft(null)
      onChanged()
    } catch (e) {
      setError(String(e))
    }
  }

  return (
    <section aria-label="Description" className="rounded bg-[var(--color-section)] px-4 py-4 text-xs">
      <h2 className={cn(sectionCaptionCls, 'mb-1')}>Description</h2>
      {draft === null ? (
        <>
          <p className={cn('whitespace-pre-wrap break-words', !saved && 'text-[var(--color-muted-foreground)]')}>{saved || 'None.'}</p>
          <button type="button" onClick={() => setDraft(saved)} aria-label={saved ? 'Edit the description' : 'Add a description'} className={cn(button, 'mt-2')}>{saved ? 'Edit' : 'Add'}</button>
        </>
      ) : (
        <>
          <textarea aria-label="Description of the workspace" autoFocus rows={3} value={draft} onChange={e => setDraft(e.target.value)} className={cn(inputCls, 'w-full resize-y px-2 py-1 text-xs')} />
          <div className="mt-2 flex gap-2">
            <button type="button" onClick={() => void save()} className={button}>Save</button>
            <button type="button" onClick={() => { setDraft(null); setError('') }} className={button}>Cancel</button>
          </div>
        </>
      )}
      {error && <p role="alert" className="mt-2 text-red-400 break-words">{error}</p>}
    </section>
  )
}
