import { FileText, Folder, X } from 'lucide-react'
import { cn, shortenPath } from '@/lib/utils'
import { workspaceName } from '@/lib/workspaceName'

type StatusBarProps = {
  workspacePath: string
  activeFilePath?: string | null
  demoRunning: boolean
  demoPort: number
  conformancePort?: number
  onStopConformance?: () => void
  contractPort?: number
  onStopContract?: () => void
  onStopDemo: () => void
}

// Each thing on the bar sits in its own raised box, so that neighbours are not read as one.
const chipCls = 'flex items-center gap-1.5 h-5 px-2 rounded border border-[var(--color-button-border)] bg-[var(--color-muted)] shadow-[inset_0_1px_0_rgb(255_255_255/0.12),0_1px_2px_rgb(0_0_0/0.25)]'

export function StatusBar({
  workspacePath, activeFilePath,
  demoRunning, demoPort, conformancePort = 0, onStopConformance, contractPort = 0, onStopContract,
  onStopDemo,
}: StatusBarProps) {
  const name = workspacePath ? workspaceName(workspacePath).name : null

  return (
    <footer className="flex items-center gap-2 px-2 h-7 shrink-0 border-t border-[var(--color-border)] bg-[var(--color-card)]">
      <div className="flex items-center gap-1.5 min-w-0 flex-1 text-xs">
        {demoRunning && (
          <span className={cn(chipCls, 'shrink-0')}>
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
            <button
              type="button"
              onClick={() => navigator.clipboard.writeText(`http://localhost:${demoPort}`).catch(() => {})}
              title={`Copy base URL · http://localhost:${demoPort}`}
              className="text-emerald-400 font-mono hover:text-emerald-300 transition-colors"
            >
              Demo :{demoPort}
            </button>
            <button
              type="button"
              onClick={onStopDemo}
              title="Stop demo server"
              className="text-[var(--color-muted-foreground)] hover:text-red-400 transition-colors leading-none"
            >
              <X size={10} />
            </button>
          </span>
        )}

        {conformancePort > 0 && (
          <span className={cn(chipCls, 'shrink-0')}>
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
            <button
              type="button"
              onClick={() => navigator.clipboard.writeText(`http://localhost:${conformancePort}`).catch(() => {})}
              title={`Copy base URL · http://localhost:${conformancePort}`}
              className="text-emerald-400 font-mono hover:text-emerald-300 transition-colors"
            >
              Conformance :{conformancePort}
            </button>
            <button
              type="button"
              onClick={onStopConformance}
              title="Stop conformance server"
              className="text-[var(--color-muted-foreground)] hover:text-red-400 transition-colors leading-none"
            >
              <X size={10} />
            </button>
          </span>
        )}

        {contractPort > 0 && (
          <span className={cn(chipCls, 'shrink-0')}>
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
            <button
              type="button"
              onClick={() => navigator.clipboard.writeText(`http://localhost:${contractPort}`).catch(() => {})}
              title={`Copy base URL · http://localhost:${contractPort}`}
              className="text-emerald-400 font-mono hover:text-emerald-300 transition-colors"
            >
              Contract :{contractPort}
            </button>
            <button
              type="button"
              onClick={onStopContract}
              title="Stop contract validation server"
              className="text-[var(--color-muted-foreground)] hover:text-red-400 transition-colors leading-none"
            >
              <X size={10} />
            </button>
          </span>
        )}

        {activeFilePath && (
          <span
            data-testid="status-file-path"
            className={cn(chipCls, 'ml-auto min-w-0 font-mono text-caption text-[var(--color-muted-foreground)] select-text')}
            title={activeFilePath}
          >
            <FileText size={11} aria-hidden="true" className="shrink-0" />
            <span className="truncate">{shortenPath(activeFilePath)}</span>
          </span>
        )}
      </div>

      {name && (
        <span
          className={cn(chipCls, 'ml-auto min-w-0 text-xs text-[var(--color-foreground)] select-none')}
          title={workspacePath}
        >
          <Folder size={11} aria-hidden="true" className="shrink-0" />
          <span className="truncate max-w-[200px]">{name}</span>
        </span>
      )}
    </footer>
  )
}
