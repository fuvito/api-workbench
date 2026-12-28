import { cn } from '@/lib/utils'
import { inputCls, sectionCaptionCls } from '@/lib/styles'
import type { SpecStartNeeded } from '@/lib/bridge'

type Props = {
  needed: SpecStartNeeded[]
  values: Record<string, string>
  onChange: (name: string, value: string) => void
}

const reads = (v: SpecStartNeeded) => v.usedBy.length === 0 || v.usedBy.some(o => /^(GET|HEAD) /.test(o))

function UsedBy({ value }: { value: SpecStartNeeded }) {
  if (value.usedBy.length === 0) return null
  return (
    <span className="text-caption text-[var(--color-muted-foreground)]">
      used by {value.usedBy.slice(0, 2).join(', ')}{value.usedBy.length > 2 ? ` and ${value.usedBy.length - 2} more` : ''}
    </span>
  )
}

// The values the requests take and the spec does not give. A credential is never typed here: only the
// reference to an environment variable is written into the project.
export function SpecStartValues({ needed, values, onChange }: Props) {
  if (needed.length === 0) return null
  const first = needed.filter(reads)
  const writeOnly = needed.filter(v => !reads(v))

  const field = (v: SpecStartNeeded) => (
    <li key={v.name} className="flex flex-col gap-0.5">
      {v.secret ? (
        <label className="flex items-start gap-2 text-xs">
          <input type="checkbox" checked={!!values[v.name]} onChange={e => onChange(v.name, e.target.checked ? `\${${v.envName}}` : '')} className="mt-0.5" />
          <span><code>{v.name}</code> is a credential: read it from the environment variable <code>{v.envName}</code></span>
        </label>
      ) : (
        <label className="flex items-center gap-2 text-xs">
          <code className="w-40 shrink-0 truncate" title={v.name}>{v.name}</code>
          <input value={values[v.name] ?? ''} spellCheck={false} onChange={e => onChange(v.name, e.target.value)}
            className={cn(inputCls, 'flex-1 min-w-0 px-2 py-1 font-mono')} />
        </label>
      )}
      <UsedBy value={v} />
    </li>
  )

  return (
    <div role="group" aria-label="Values the requests need" className="flex flex-col gap-1.5">
      <span className={sectionCaptionCls}>Values the requests need</span>
      <p className="text-caption text-[var(--color-muted-foreground)]">
        All optional. An operation without its value is not sent. What you give goes into <code>environments/local.yaml</code>.
      </p>
      <ul className="flex max-h-48 flex-col gap-2 overflow-auto p-0.5">{first.map(field)}</ul>
      {writeOnly.length > 0 && (
        <details>
          <summary className="cursor-pointer text-xs font-medium">Only used by operations that change data ({writeOnly.length})</summary>
          <ul className="mt-1 flex flex-col gap-2">{writeOnly.map(field)}</ul>
        </details>
      )}
    </div>
  )
}
