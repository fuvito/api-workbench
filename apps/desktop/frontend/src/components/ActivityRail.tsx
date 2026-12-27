import { Fragment, useEffect, useRef, useState } from 'react'
import { FolderOpen, Play, BarChart2, Settings, HelpCircle, ChevronsRight, ChevronsLeft, Terminal, ShieldCheck, LayoutDashboard, FileSearch, Bot, MoreHorizontal, ChevronRight } from 'lucide-react'
import { cn } from '@/lib/utils'

import type { RailIcon } from '@/lib/railIcons'
import { WorkspaceBadge } from '@/components/WorkspaceBadge'

export type RailTab = RailIcon

type NavItem = {
  tab: RailTab
  icon: React.ComponentType<{ size?: number; className?: string }>
  label: string
  title: string
}

const NAV_ITEMS: NavItem[] = [
  { tab: 'explorer',  icon: FolderOpen, label: 'Requests',  title: 'Requests' },
  { tab: 'scenarios', icon: Play,       label: 'Scenarios', title: 'Scenarios' },
  // beside Scenarios: the two purposes are equal, and Coverage shows what their runs covered
  { tab: 'conformance', icon: ShieldCheck, label: 'Conformance', title: 'Conformance' },
  { tab: 'coverage',  icon: BarChart2,  label: 'Coverage', title: 'Coverage' },
  // the report on a spec document, and Agent Readiness, are not the two purposes: each is set apart by a line
  { tab: 'specreport', icon: FileSearch, label: 'Spec Report', title: 'Spec Report' },
  { tab: 'agentreadiness', icon: Bot, label: 'Agent Readiness', title: 'Agent Readiness' },
]

// The tools: they help with a purpose and are not one of the two purposes. Under the Tools entry
// unless the user pinned them to the bar (Settings, Show in the left bar).
const TOOLS: { tab: RailTab; icon: React.ComponentType<{ size?: number; className?: string }>; label: string }[] = [
  { tab: 'specreport', icon: FileSearch, label: 'Spec Report' },
  { tab: 'agentreadiness', icon: Bot, label: 'Agent Readiness' },
  { tab: 'cli', icon: Terminal, label: 'CLI Command Builder' },
]

function ToolsEntry({ tools, activeTab, expanded, onOpen }: {
  tools: typeof TOOLS
  activeTab: RailTab
  expanded: boolean
  onOpen: (tab: RailTab) => void
}) {
  const [open, setOpen] = useState(false)
  const [anchor, setAnchor] = useState<{ left: number; bottom: number } | null>(null)
  const button = useRef<HTMLButtonElement>(null)
  const menu = useRef<HTMLDivElement>(null)
  // Lit when one of the tools is the open page. The name stays: an entry that renames itself reads as
  // if the other tools were gone.
  const current = tools.find(t => t.tab === activeTab)
  const label = current?.label

  const close = (focusButton: boolean) => { setOpen(false); if (focusButton) button.current?.focus() }

  useEffect(() => {
    if (!open) return
    menu.current?.querySelector<HTMLButtonElement>('[role="menuitem"]')?.focus()
    const away = (e: MouseEvent) => {
      if (!menu.current?.contains(e.target as Node) && !button.current?.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', away)
    return () => document.removeEventListener('mousedown', away)
  }, [open])

  const toggle = () => {
    const r = button.current?.getBoundingClientRect()
    if (r) setAnchor({ left: r.right + 4, bottom: Math.max(8, window.innerHeight - r.bottom) })
    setOpen(o => !o)
  }

  const onMenuKey = (e: React.KeyboardEvent) => {
    const items = Array.from(menu.current?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]') ?? [])
    const at = items.indexOf(document.activeElement as HTMLButtonElement)
    if (e.key === 'Escape') { e.preventDefault(); close(true) }
    else if (e.key === 'ArrowDown') { e.preventDefault(); items[(at + 1) % items.length]?.focus() }
    else if (e.key === 'ArrowUp') { e.preventDefault(); items[(at - 1 + items.length) % items.length]?.focus() }
  }

  return (
    <>
      <button
        ref={button}
        type="button"
        title={expanded ? undefined : 'Tools'}
        aria-label={current ? `Tools: ${label}` : 'Tools'}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-current={current ? 'page' : undefined}
        onClick={toggle}
        className={cn(
          'relative flex items-center h-9 transition-colors',
          expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
          current
            ? 'text-[var(--color-accent-text)] bg-[var(--color-chrome)]'
            : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
        )}
      >
        {current && <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />}
        <MoreHorizontal size={16} className="shrink-0" aria-hidden />
        {expanded && <span className="text-xs font-medium truncate flex-1 text-left">Tools</span>}
        {expanded && <ChevronRight size={12} className="shrink-0 opacity-60" aria-hidden />}
      </button>
      {open && anchor && (
        <div
          ref={menu}
          role="menu"
          aria-label="Tools"
          onKeyDown={onMenuKey}
          style={{ position: 'fixed', left: anchor.left, bottom: anchor.bottom }}
          className="z-50 min-w-[200px] rounded-lg border border-[var(--color-button-border)] bg-[var(--color-card)] p-1 shadow-xl"
        >
          {tools.map(({ tab, icon: ToolIcon, label: toolLabel }) => (
            <button
              key={tab}
              type="button"
              role="menuitem"
              onClick={() => { setOpen(false); onOpen(tab) }}
              className={cn(
                'w-full flex items-center gap-2.5 px-3 py-2 rounded text-xs text-left transition-colors',
                activeTab === tab ? 'text-[var(--color-accent-text)] font-medium' : 'text-[var(--color-foreground)]',
                'hover:bg-[var(--color-muted)] focus:bg-[var(--color-muted)] focus:outline-none',
              )}
            >
              <ToolIcon size={14} className="shrink-0" aria-hidden />
              {toolLabel}
            </button>
          ))}
        </div>
      )}
    </>
  )
}

type ActivityRailProps = {
  // The icon whose sidebar is showing, and the only one lit.
  activeTab: RailTab
  expanded: boolean
  onTabClick: (tab: RailTab) => void
  onToggleExpanded: () => void
  onShowSettings: () => void
  onShowHelp: () => void
  // The local server that is running, if any: it can be stopped from the bar.
  runningServer?: { label: string; name: string; onStop: () => void }
  // Sections the user chose not to list. One that is the active page is still drawn, so a link that
  // opens it never dead-ends; it goes again when the user moves on.
  hidden?: readonly string[]
  // Tools shown on the bar itself. The other tools are under the Tools entry.
  pinned?: readonly string[]
  // The open workspace, named under the Workspace entry while the bar is expanded.
  workspacePath?: string
}

export function ActivityRail({
  activeTab, expanded,
  onTabClick, onToggleExpanded, onShowSettings, onShowHelp, runningServer, hidden = [], pinned = [], workspacePath,
}: ActivityRailProps) {
  const listed = (tab: RailTab) => !hidden.includes(tab) || activeTab === tab
  // A tool is on the bar when pinned; otherwise it is under Tools.
  const onBar = (tab: RailTab) => listed(tab) && (!TOOLS.some(t => t.tab === tab) || pinned.includes(tab))
  const underTools = TOOLS.filter(t => listed(t.tab) && !pinned.includes(t.tab))
  return (
    <div
      className="shrink-0 flex flex-col bg-[var(--color-rail)] overflow-hidden"
      // expanded: as wide as the longest name needs, whatever the font and the font size setting, but not
      // narrower than the look we designed (184), and not more than 40% of the window, so that an
      // extreme font cannot take the whole screen (a fixed 320 cut a name at 24 px in a wide font)
      style={expanded ? { width: 'max-content', minWidth: 184, maxWidth: '40vw' } : { width: 44 }}
    >
      {/* Primary nav */}
      <nav role="navigation" aria-label="Activity" className="flex flex-col py-1 mt-1">
        {(() => {
          const active = activeTab === 'workspace'
          return (
            <button
              type="button"
              title={expanded ? undefined : 'Workspace'}
              aria-label="Workspace"
              aria-current={active ? 'page' : undefined}
              onClick={() => onTabClick('workspace')}
              className={cn(
                'relative flex items-center h-9 transition-colors',
                expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
                active
                  ? 'text-[var(--color-accent-text)] bg-[var(--color-chrome)]'
                  : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
              )}
            >
              {active && (
                <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />
              )}
              <LayoutDashboard size={16} className="shrink-0" aria-hidden />
              {expanded && <span className="text-xs font-medium truncate">Workspace</span>}
            </button>
          )
        })()}
        {/* no width of its own, so a long name is cut and does not widen the bar */}
        {expanded && workspacePath && <WorkspaceBadge path={workspacePath} className="w-0 min-w-full max-w-none ml-0 pl-[38px] pr-2" />}
        <div role="separator" className="my-1 mx-2 border-t border-[var(--color-border)]" />
        {NAV_ITEMS.filter(({ tab }) => onBar(tab)).map(({ tab, icon: Icon, label, title }) => {
          const active = activeTab === tab
          return (
            <Fragment key={tab}>
            {(tab === 'scenarios' || tab === 'conformance' || tab === NAV_ITEMS.find(i => onBar(i.tab) && TOOLS.some(t => t.tab === i.tab))?.tab) && <div role="separator" className="my-1 mx-2 border-t border-[var(--color-border)]" />}
            <button
              type="button"
              title={expanded ? undefined : title}
              aria-label={title}
              aria-current={active ? 'page' : undefined}
              onClick={() => onTabClick(tab)}
              className={cn(
                'relative flex items-center h-9 transition-colors',
                expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
                active
                  ? 'text-[var(--color-accent-text)] bg-[var(--color-chrome)]'
                  : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
              )}
            >
              {active && (
                <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />
              )}
              <Icon size={16} className="shrink-0" aria-hidden />
              {expanded && (
                <span className="text-xs font-medium truncate">{label}</span>
              )}
            </button>
            </Fragment>
          )
        })}
      </nav>

      {/* Bottom: settings + help + expand toggle */}
      <div className="mt-auto flex flex-col py-1">
        {runningServer && (
          <button
            type="button"
            onClick={runningServer.onStop}
            title={`${runningServer.name[0].toUpperCase()}${runningServer.name.slice(1)} running — click to stop`}
            aria-label={`Stop ${runningServer.name}`}
            className={cn(
              'flex items-center h-9 text-emerald-400 hover:text-red-400 hover:bg-[var(--color-muted)] transition-colors',
              expanded ? 'gap-2 px-3' : 'justify-center w-11',
            )}
          >
            <span className="w-1.5 h-1.5 rounded-full bg-current animate-pulse shrink-0" aria-hidden />
            {expanded && <span className="text-label font-medium flex-1 truncate">{runningServer.label}</span>}
          </button>
        )}

        {underTools.length > 0 && (
          <ToolsEntry tools={underTools} activeTab={activeTab} expanded={expanded} onOpen={onTabClick} />
        )}

        {([
          ...(onBar('cli') ? [{ icon: Terminal, label: 'CLI Command Builder', title: 'CLI Command Builder', onClick: () => onTabClick('cli'), active: activeTab === 'cli' }] : []),
          { icon: Settings,   label: 'Settings', title: 'Settings', onClick: onShowSettings },
          { icon: HelpCircle, label: 'Help',     title: 'Help',     onClick: onShowHelp },
        ] as { icon: React.ComponentType<{ size?: number; className?: string }>; label: string; title: string; onClick: () => void; active?: boolean }[]).map(({ icon: Icon, label, title, onClick, active }) => (
          <button
            key={label}
            type="button"
            title={expanded ? undefined : title}
            aria-label={title}
            aria-current={active ? 'page' : undefined}
            onClick={onClick}
            className={cn(
              'relative flex items-center h-9 transition-colors',
              expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
              active
                ? 'text-[var(--color-accent-text)] bg-[var(--color-chrome)]'
                : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
            )}
          >
            {active && <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />}
            <Icon size={16} className="shrink-0" aria-hidden />
            {expanded && <span className="text-xs font-medium truncate">{label}</span>}
          </button>
        ))}

        {/* Expand / collapse toggle */}
        <button
          type="button"
          title={expanded ? 'Collapse rail' : 'Expand rail'}
          onClick={onToggleExpanded}
          className={cn(
            'flex items-center h-8 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors',
            expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
          )}
        >
          {expanded
            ? <ChevronsLeft size={14} className="shrink-0" />
            : <ChevronsRight size={14} className="shrink-0" />
          }
          {expanded && <span className="text-label">Collapse</span>}
        </button>
      </div>
    </div>
  )
}
