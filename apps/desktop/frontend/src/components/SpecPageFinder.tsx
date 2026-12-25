import { useEffect, useState } from 'react'
import { findSpecBehindPage } from '@/lib/bridge'
import type { SpecDiscovery } from '@/lib/bridge'
import { buttonCls } from '@/lib/styles'
import { cn } from '@/lib/utils'

// The Go core says (HTML) in the message it gives for a web page, and for GitHub's page about a file.
export function isWebPageError(message: string): boolean {
  return message.includes('(HTML)')
}

// Under a spec address that was refused because it is a documentation page: looks for the spec file behind
// the page, lists what it found and lets the person choose. It chooses nothing itself.
export function SpecPageFinder({ address, error, onChoose }: {
  address: string
  error: string
  onChoose: (address: string) => void
}) {
  const [busy, setBusy] = useState(false)
  const [found, setFound] = useState<SpecDiscovery | null>(null)

  // what was found belongs to the address it was found for
  useEffect(() => { setFound(null) }, [address])

  if (!isWebPageError(error)) return null

  async function find() {
    setBusy(true)
    try {
      setFound(await findSpecBehindPage(address.trim()))
    } catch (err) {
      setFound({ candidates: [], tried: [], error: String(err) })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div data-testid="spec-page-finder" className="flex flex-col gap-2 text-xs">
      {!found && (
        <div className="flex flex-wrap items-center gap-2">
          <button type="button" onClick={() => void find()} disabled={busy || !address.trim()} className={cn(buttonCls, 'px-2.5 py-1')}>
            {busy ? 'Looking…' : 'Find the spec behind this page'}
          </button>
          <span className="text-caption text-[var(--color-muted-foreground)]">Reads the page and the places such pages keep their spec. Nothing is chosen for you.</span>
        </div>
      )}
      {found?.error && <p role="alert" className="text-red-400">{found.error}</p>}
      {found && !found.error && found.candidates.length > 0 && (
        <div className="flex flex-col gap-1.5">
          <p className="font-medium">Found {found.candidates.length === 1 ? 'one possible spec' : `${found.candidates.length} possible specs`}. Choose the one that is your API's.</p>
          <ul className="flex flex-col gap-1.5">
            {found.candidates.map(c => (
              <li key={c.address} className="flex flex-wrap items-center gap-2 rounded border border-[var(--color-border)] px-2.5 py-1.5">
                <div className="flex-1 min-w-[12rem]">
                  <div className="font-medium">
                    {c.checked ? `${c.title || 'Untitled'} ${c.version}`.trim() : 'Not checked'}
                    {c.checked && <span className="font-normal text-[var(--color-muted-foreground)]"> · {c.operations} {c.operations === 1 ? 'operation' : 'operations'}</span>}
                  </div>
                  <div className="font-mono break-all text-[var(--color-muted-foreground)]">{c.address}</div>
                  {c.example && <div className="text-amber-400">Swagger's example (the Petstore): not this page's own API.</div>}
                  {c.otherHost && !c.example && <div className="text-[var(--color-muted-foreground)]">On another host: it was not read.</div>}
                </div>
                <button type="button" onClick={() => onChoose(c.address)} className={cn(buttonCls, 'px-2.5 py-1')}>Use this address</button>
              </li>
            ))}
          </ul>
        </div>
      )}
      {found && !found.error && found.candidates.length === 0 && (
        <div className="flex flex-col gap-1">
          <p className="font-medium">No spec found behind this page.</p>
          <p className="text-[var(--color-muted-foreground)]">Look for a link to it under the page's title, or open the browser's developer tools, reload the page and filter the Network tab by json or yaml. What was tried:</p>
          <ul className="font-mono text-caption text-[var(--color-muted-foreground)]">
            {found.tried.map((a, i) => <li key={i} className="break-all">{a.address}: {a.result}</li>)}
          </ul>
        </div>
      )}
    </div>
  )
}
