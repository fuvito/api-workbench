import { cn } from '@/lib/utils'
import { workspaceName } from '@/lib/workspaceName'

/** Which workspace is open. A local server's temporary one stands out, so the switch is noticed. */
export function WorkspaceBadge({ path, className }: { path: string; className?: string }) {
  const { name, temporary } = workspaceName(path)
  return (
    <span
      data-testid="workspace-badge"
      title={temporary ? `${name}: a temporary workspace (${path})` : path}
      className={cn(
        'block truncate text-left text-caption font-semibold ml-auto px-3 max-w-[18rem] select-none',
        temporary ? 'text-amber-500' : 'text-[var(--color-foreground)]',
        className,
      )}
    >
      {name}
    </span>
  )
}
