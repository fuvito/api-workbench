import { createContext, useContext } from 'react'
import { Globe, Pencil } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { EnvInfo } from '@/lib/bridge'

export type EnvChoice = {
  environments: EnvInfo[]
  activeEnv: EnvInfo | null
  onEnvChange: (path: string) => void
  onEditEnv: () => void
}

export const EnvContext = createContext<EnvChoice | null>(null)

// The environment a request or scenario is sent to, shown beside the button that sends it.
export function EnvPicker() {
  const choice = useContext(EnvContext)
  if (!choice) return null
  const { environments, activeEnv, onEnvChange, onEditEnv } = choice
  const editLabel = activeEnv ? `Edit environment: ${activeEnv.name}` : 'Create environment'
  return (
    <span className="flex items-center gap-1 min-w-0 text-xs" title="Environment">
      <Globe size={13} aria-hidden className="shrink-0 text-[var(--color-muted-foreground)]" />
      {environments.length > 0 && (
        <select
          aria-label="Environment"
          value={activeEnv?.path ?? ''}
          onChange={e => onEnvChange(e.target.value)}
          className={cn(
            'min-w-0 max-w-[140px] bg-[var(--color-background)] rounded border border-[var(--color-button-border)] px-1.5 py-1 outline-none focus:border-[var(--color-accent)] cursor-pointer text-xs font-medium',
            activeEnv ? 'text-[var(--color-accent-text)]' : 'text-[var(--color-muted-foreground)]',
          )}
        >
          <option value="">No environment</option>
          {environments.map(env => (
            <option key={env.path} value={env.path}>{env.name}</option>
          ))}
        </select>
      )}
      <button
        type="button"
        onClick={onEditEnv}
        title={editLabel}
        aria-label={editLabel}
        className="shrink-0 p-1 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] transition-colors leading-none"
      >
        {environments.length > 0 ? <Pencil size={11} /> : 'Add environment'}
      </button>
    </span>
  )
}
