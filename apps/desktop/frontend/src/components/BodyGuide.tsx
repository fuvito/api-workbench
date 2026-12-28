import { useEffect, useState } from 'react'
import { checkBody, viewBodySpec } from '@/lib/bridge'
import type { BodyGuide as Guide, BodyGuideRequest } from '@/lib/bridge'
import { sectionCaptionCls } from '@/lib/styles'
import { cn } from '@/lib/utils'
import { ViewInSpecLink } from './SpecButtons'

const quietCls = 'text-caption text-[var(--color-muted-foreground)]'

// What the workspace's main spec says about this body, shown by itself while it is written. It only
// reads: the body is not changed and sending is never stopped.
export function BodyGuide({ request }: { request: BodyGuideRequest }) {
  const [guide, setGuide] = useState<Guide | null>(null)
  const key = JSON.stringify(request)

  useEffect(() => {
    let current = true
    // after the reader stops typing
    const timer = setTimeout(() => {
      checkBody(JSON.parse(key) as BodyGuideRequest)
        .then(result => { if (current) setGuide(result) })
        .catch(() => { if (current) setGuide(null) })
    }, 400)
    return () => { current = false; clearTimeout(timer) }
  }, [key])

  if (!guide?.show) return null
  const json = request.body?.type === 'json'
  const line = guide.error
    || (!guide.found ? 'This operation is not in the spec.' : !guide.declares && json ? 'The spec declares no JSON body for this operation.' : '')
  if (line) return <p data-testid="body-guide" className={`shrink-0 ${quietCls}`}>{line}</p>
  if (!guide.declares) return null

  return (
    <section aria-label="From the spec" data-testid="body-guide" className="shrink-0 flex max-h-[45%] flex-col gap-1 overflow-auto">
      <div className="flex flex-wrap items-center gap-x-2">
        <h3 className={cn(sectionCaptionCls, 'mr-auto')}>From the spec</h3>
        <ViewInSpecLink button load={() => viewBodySpec(guide.method, guide.path)} />
        <code className="w-full break-all text-caption">{guide.method} {guide.path}</code>
      </div>
      <ul aria-label="Body check" aria-live="polite" className="text-caption">
        {guide.problems.map(p => <li key={p} className="text-red-400">✕ {p}</li>)}
        {guide.unknown.map(n => <li key={n} className="text-amber-500"><code>{n}</code> is not in the spec (it may be a spelling mistake)</li>)}
        {guide.unfilled.length > 0 && <li className={quietCls}>Not checked: no value for {guide.unfilled.map(n => `{{${n}}}`).join(', ')}.</li>}
      </ul>
      {guide.shapes && <p className={quietCls}>This body can take one of several shapes: see the spec.</p>}
      {guide.fields.length > 0 && (
        <ul aria-label="Fields" className="grid grid-cols-[repeat(auto-fill,minmax(15rem,1fr))] gap-x-4 text-caption">
          {guide.fields.map(f => (
            <li key={f.name} className="flex items-baseline gap-2">
              <code className="min-w-0 truncate" title={f.name}>{f.name}</code>
              <span className={quietCls}>{f.type}</span>
              {f.required && <span className="text-caption font-semibold">required</span>}
            </li>
          ))}
        </ul>
      )}
      <p className={quietCls}>A body that fits the spec can still be refused by the server.</p>
    </section>
  )
}
