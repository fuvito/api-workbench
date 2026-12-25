import { useEffect, useRef, useState } from 'react'
import { FolderOpen, Save, FilePlus, CopyPlus, MoreHorizontal } from 'lucide-react'
import { cn, shortenPath } from '@/lib/utils'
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
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!menuOpen) return
    function onDown(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) setMenuOpen(false)
    }
    function onKey(e: KeyboardEvent) { if (e.key === 'Escape') setMenuOpen(false) }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => { document.removeEventListener('mousedown', onDown); document.removeEventListener('keydown', onKey) }
  }, [menuOpen])
  return (
    <header className="flex items-center gap-2 px-3 py-1.5 bg-[var(--color-chrome)] shrink-0">
      <div className="min-w-0 flex-1 flex items-center gap-1.5">
        {activeTab.kind === 'scenario' ? (
          // The tab and the large title already say the scenario's name; this line says where its file is.
          <span className="text-xs text-[var(--color-muted-foreground)] truncate" title={activeTab.scenarioPath ?? undefined}>
            {activeTab.scenarioPath ? shortenPath(activeTab.scenarioPath.replace(/\\/g, '/'), 70) : (activeTab.name ?? 'Scenario')}
          </span>
        ) : (
          <>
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
          </>
        )}
      </div>

      <div className="ml-auto flex items-center gap-1 shrink-0">
        {activeTab.kind !== 'scenario' && activeTab.kind !== 'runner' && (
          <button type="button" onClick={onSaveRequest} title="Save request (Ctrl+S)"
            className="flex items-center gap-1.5 px-2.5 py-1 rounded border border-[var(--color-button-border)] bg-[var(--color-muted)] text-xs text-[var(--color-foreground)] hover:bg-[var(--color-card)] transition-colors">
            <Save size={13} />
            <span>Save</span>
          </button>
        )}
        {activeTab.kind !== 'scenario' && activeTab.kind !== 'runner' && <SnippetButton tab={activeTab} />}
        {activeTab.kind !== 'scenario' && activeTab.kind !== 'runner' && (
          <div ref={menuRef} className="relative">
            <button type="button" aria-haspopup="menu" aria-expanded={menuOpen} aria-label="More request actions" title="More: open a file, new request, duplicate"
              onClick={() => setMenuOpen(o => !o)}
              className="p-1.5 rounded text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors">
              <MoreHorizontal size={14} />
            </button>
            {menuOpen && (
              <div role="menu" aria-label="More request actions" className="absolute right-0 top-full z-30 mt-1 w-56 rounded border border-[var(--color-border)] bg-[var(--color-card)] py-1 shadow-xl">
                {[
                  { label: 'Open request file…', icon: FolderOpen, run: onOpenRequest },
                  { label: 'New request', hint: 'Ctrl+N', icon: FilePlus, run: onNewRequest },
                  { label: 'Duplicate tab', icon: CopyPlus, run: onDuplicateTab },
                ].map(item => (
                  <button key={item.label} type="button" role="menuitem" onClick={() => { setMenuOpen(false); item.run() }}
                    className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-xs hover:bg-[var(--color-muted)]">
                    <item.icon size={13} aria-hidden />
                    <span className="flex-1">{item.label}</span>
                    {item.hint && <span className="text-caption text-[var(--color-muted-foreground)]">{item.hint}</span>}
                  </button>
                ))}
              </div>
            )}
          </div>
        )}
      </div>
    </header>
  )
}
