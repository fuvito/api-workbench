import { useCallback, useEffect, useState } from 'react'
import { getWorkspaceDescriptions, setWorkspaceDescription } from '@/lib/bridge'
import { inputCls } from '@/lib/styles'
import { cn } from '@/lib/utils'

const button = 'rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]'

/** The description under the workspace's name: shown only, no command reads it. */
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
    <section aria-label="Description" className="max-w-2xl text-xs">
      {draft === null ? (
        <div className="flex items-baseline gap-2">
          {saved && <p className="min-w-0 whitespace-pre-wrap break-words">{saved}</p>}
          <button type="button" onClick={() => setDraft(saved)} aria-label={saved ? 'Edit the description' : 'Add a description'} className="shrink-0 underline text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]">{saved ? 'Edit' : 'Add a description'}</button>
        </div>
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
