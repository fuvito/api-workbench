import { FolderOpen, Save, FilePlus, CopyPlus } from 'lucide-react'
import { cn } from '@/lib/utils'
import { PanelMenu } from '@/components/PanelMenu'
import { SnippetButton } from '@/components/SnippetButton'
import { isTabDirty } from '@/lib/tabState'
import type { TabState } from '@/lib/tabState'
import { methodClass } from '@/lib/methodColors'

type AppToolbarProps = {
  activeTab: TabState
  activeTabId: string
  updateTab: (id: string, patch: Partial<TabState>) => void
  onOpenRequest: () => void
  onSaveRequest: () => void
  onNewRequest: () => void
  onDuplicateTab: () => void
}

export function AppToolbar({
  activeTab, activeTabId, updateTab,
  onOpenRequest, onSaveRequest, onNewRequest, onDuplicateTab,
}: AppToolbarProps) {
  return (
    <header className="flex items-center gap-2 px-3 py-1.5 bg-[var(--color-chrome)] shrink-0">
      <div className="min-w-0 flex-1 flex items-center gap-1.5">
          {isTabDirty(activeTab) && (
            <span className="shrink-0 w-2 h-2 rounded-full bg-amber-400" title="Unsaved changes" />
          )}
          {activeTab.name !== null && (
            <span className={cn('text-xs font-mono font-bold shrink-0', methodClass(activeTab.method))}>
              {activeTab.method}
            </span>
          )}
          {activeTab.editingName ? (
            <input
              autoFocus
              type="text"
              value={activeTab.name ?? ''}
              onChange={e => updateTab(activeTabId, { name: e.target.value })}
              onBlur={() => {
                if (!activeTab.name?.trim()) updateTab(activeTabId, { name: null, editingName: false })
                else updateTab(activeTabId, { editingName: false })
              }}
              onKeyDown={e => {
                if (e.key === 'Enter' || e.key === 'Escape') {
                  if (!activeTab.name?.trim()) updateTab(activeTabId, { name: null, editingName: false })
                  else updateTab(activeTabId, { editingName: false })
                }
              }}
              className={cn(
                'text-xs font-medium bg-transparent outline-none',
                'border-b border-[var(--color-accent)]',
                'text-[var(--color-foreground)] w-40',
              )}
            />
          ) : activeTab.name !== null ? (
            <button
              type="button"
              onClick={() => updateTab(activeTabId, { editingName: true, saveError: null })}
              title="Click to rename"
              className="text-xs font-medium text-[var(--color-foreground)] hover:text-[var(--color-accent-text)] truncate transition-colors text-left"
            >
              {activeTab.name}
            </button>
          ) : (
            <button
              type="button"
              onClick={() => updateTab(activeTabId, { name: '', editingName: true })}
              title="Click to name this request"
              className="text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] transition-colors"
            >
              New Request
            </button>
          )}
          {activeTab.saveError && (
            <span className="text-label text-[var(--color-destructive-text)] truncate ml-1">
              {activeTab.saveError}
            </span>
          )}
      </div>

      <div className="ml-auto flex items-center gap-1 shrink-0">
        <button type="button" onClick={onSaveRequest} title="Save request (Ctrl+S)"
          className="flex items-center gap-1.5 px-2.5 py-1 rounded border border-[var(--color-button-border)] bg-[var(--color-muted)] text-xs text-[var(--color-foreground)] hover:bg-[var(--color-card)] transition-colors">
          <Save size={13} />
          <span>Save</span>
        </button>
        <SnippetButton tab={activeTab} />
        <PanelMenu label="More request actions" items={[
          { label: 'Open request file…', icon: FolderOpen, onSelect: onOpenRequest },
          { label: 'New request', hint: 'Ctrl+N', icon: FilePlus, onSelect: onNewRequest },
          { label: 'Duplicate tab', icon: CopyPlus, onSelect: onDuplicateTab },
        ]} />
      </div>
    </header>
  )
}
