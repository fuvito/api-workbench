import { Fragment, useEffect, useRef, useState } from 'react'
import { FolderOpen, Play, BarChart2, Settings, HelpCircle, ChevronsRight, ChevronsLeft, Terminal, ShieldCheck, LayoutDashboard, FileSearch, Bot, MoreHorizontal, ChevronRight } from 'lucide-react'
import { cn } from '@/lib/utils'

import type { RailIcon } from '@/lib/railIcons'
import { railCaptionCls } from '@/lib/styles'
import { HEADING } from '@/lib/purposes'

export type RailTab = RailIcon

type NavItem = {
  tab: RailTab
  icon: React.ComponentType<{ size?: number; className?: string }>
  label: string
  // items of one group sit together; a line separates the groups
  group: number
  // on the bar only when the user put it there (Settings, Left bar); the others unless taken off
  tool?: boolean
}

// Every section but Workspace, in the bar's order. Each is on the bar or in the More menu.
const NAV_ITEMS: NavItem[] = [
  { tab: 'explorer',  icon: FolderOpen, label: 'Requests', group: 0 },
  { tab: 'scenarios', icon: Play,       label: 'Scenarios', group: 1 },
  // beside Scenarios: the two purposes are equal, and Coverage shows what their runs covered
  { tab: 'conformance', icon: ShieldCheck, label: 'Conformance', group: 2 },
  { tab: 'coverage',  icon: BarChart2,  label: 'Coverage', group: 2 },
  // the reports on a spec document are not one of the two purposes
  { tab: 'specreport', icon: FileSearch, label: 'Spec Report', group: 3 },
  // an area of its own
  { tab: 'agentreadiness', icon: Bot, label: 'Agent Interoperability', group: 4 },
  { tab: 'cli', icon: Terminal, label: 'CLI Command Builder', group: 3, tool: true },
]

function MoreEntry({ items: entries, activeTab, expanded, onOpen }: {
  items: NavItem[]
  activeTab: RailTab
  expanded: boolean
  onOpen: (tab: RailTab) => void
}) {
  const [open, setOpen] = useState(false)
  const [anchor, setAnchor] = useState<{ left: number; bottom: number } | null>(null)
  const button = useRef<HTMLButtonElement>(null)
  const menu = useRef<HTMLDivElement>(null)
  // Lit when one of its pages is the open one. The name stays: an entry that renames itself reads as
  // if the other pages were gone.
  const current = entries.find(t => t.tab === activeTab)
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
        title={expanded ? undefined : 'More pages'}
        aria-label={current ? `More pages: ${label}` : 'More pages'}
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
        {expanded && <span className="text-xs font-medium truncate flex-1 text-left">More</span>}
        {expanded && <ChevronRight size={12} className="shrink-0 opacity-60" aria-hidden />}
      </button>
      {open && anchor && (
        <div
          ref={menu}
          role="menu"
          aria-label="More pages"
          onKeyDown={onMenuKey}
          style={{ position: 'fixed', left: anchor.left, bottom: anchor.bottom }}
          className="z-50 min-w-[200px] rounded-lg border border-[var(--color-button-border)] bg-[var(--color-card)] p-1 shadow-xl"
        >
          {entries.map(({ tab, icon: ItemIcon, label: itemLabel }, i) => (
            <Fragment key={tab}>
            {HEADING[tab] && HEADING[tab] !== HEADING[entries[i - 1]?.tab] && <p role="presentation" className={cn(railCaptionCls, 'px-3 pt-2 pb-1')}>{HEADING[tab]}</p>}
            {!HEADING[tab] && HEADING[entries[i - 1]?.tab] && <div role="separator" className="my-1 mx-2 border-t border-[var(--color-border)]" />}
            <button
              type="button"
              role="menuitem"
              onClick={() => { setOpen(false); onOpen(tab) }}
              className={cn(
                'w-full flex items-center gap-2.5 px-3 py-2 rounded text-xs text-left transition-colors',
                activeTab === tab ? 'text-[var(--color-accent-text)] font-medium' : 'text-[var(--color-foreground)]',
                'hover:bg-[var(--color-muted)] focus:bg-[var(--color-muted)] focus:outline-none',
              )}
            >
              <ItemIcon size={14} className="shrink-0" aria-hidden />
              {itemLabel}
            </button>
            </Fragment>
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
  // Sections the user took off the bar; they are in the More menu.
  hidden?: readonly string[]
  // Tools the user put on the bar; the other tools are in the More menu.
  pinned?: readonly string[]
}

export function ActivityRail({
  activeTab, expanded,
  onTabClick, onToggleExpanded, onShowSettings, onShowHelp, runningServer, hidden = [], pinned = [],
}: ActivityRailProps) {
  const onBar = (item: NavItem) => (item.tool ? pinned.includes(item.tab) : !hidden.includes(item.tab))
  const bar = NAV_ITEMS.filter(item => onBar(item) && item.tab !== 'cli')
  const more = NAV_ITEMS.filter(item => !onBar(item))
  return (
    <div
      className="shrink-0 flex flex-col bg-[var(--color-rail)] border-r border-[var(--color-border)] overflow-hidden"
      // expanded: as wide as the longest name needs, whatever the font and the font size setting, but not
      // narrower than the look we designed (184), and not more than 40% of the window, so that an
      // extreme font cannot take the whole screen (a fixed 320 cut a name at 24 px in a wide font)
      style={expanded ? { width: 'max-content', minWidth: 185, maxWidth: '40vw' } : { width: 45 }}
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
        <div role="separator" className="my-1 mx-2 border-t border-[var(--color-border)]" />
        {bar.map(({ tab, icon: Icon, label, group }, i) => {
          const active = activeTab === tab
          return (
            <Fragment key={tab}>
            {i > 0 && bar[i - 1].group !== group && <div role="separator" className="my-1 mx-2 border-t border-[var(--color-border)]" />}
            {expanded && HEADING[tab] && HEADING[tab] !== HEADING[bar[i - 1]?.tab] && <p className={cn(railCaptionCls, 'w-0 min-w-full px-3 pt-1 pb-0.5')}>{HEADING[tab]}</p>}
            <button
              type="button"
              title={expanded ? undefined : HEADING[tab] ? `${HEADING[tab]}: ${label}` : label}
              aria-label={label}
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
              expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
            )}
          >
            <span className="w-4 shrink-0 flex justify-center" aria-hidden><span className="w-1.5 h-1.5 rounded-full bg-current animate-pulse" /></span>
            {expanded && <span className="text-xs font-medium flex-1 truncate text-left">{runningServer.label}</span>}
          </button>
        )}

        {more.length > 0 && (
          <MoreEntry items={more} activeTab={activeTab} expanded={expanded} onOpen={onTabClick} />
        )}

        {([
          ...(pinned.includes('cli') ? [{ icon: Terminal, label: 'CLI Command Builder', title: 'CLI Command Builder', onClick: () => onTabClick('cli'), active: activeTab === 'cli' }] : []),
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
