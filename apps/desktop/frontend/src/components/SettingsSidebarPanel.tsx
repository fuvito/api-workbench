import { cn } from '@/lib/utils'
import { panelTitleCls } from '@/lib/styles'
import { SETTINGS_GROUPS, chooseSettingsGroup, groupDiffers, useSettingsGroup } from '@/lib/settingsGroups'
import type { AppSettings } from '@/lib/bridge'

// The groups of the Settings page. The dot marks a group whose saved settings differ from the defaults.
export function SettingsSidebarPanel({ settings }: { settings: AppSettings }) {
  const group = useSettingsGroup()

  // Up and Down (and Home and End) move between the groups, as on any vertical tab list.
  function onKey(e: React.KeyboardEvent, index: number) {
    const last = SETTINGS_GROUPS.length - 1
    const next = e.key === 'ArrowDown' ? (index + 1) % SETTINGS_GROUPS.length
      : e.key === 'ArrowUp' ? (index - 1 + SETTINGS_GROUPS.length) % SETTINGS_GROUPS.length
      : e.key === 'Home' ? 0
      : e.key === 'End' ? last
      : -1
    if (next < 0) return
    e.preventDefault()
    chooseSettingsGroup(SETTINGS_GROUPS[next].id)
    document.getElementById(`settings-tab-${SETTINGS_GROUPS[next].id}`)?.focus()
  }

  return (
    <div data-testid="sidebar-settings" className="flex flex-col flex-1 overflow-auto text-xs">
      <h3 className={panelTitleCls}>Settings</h3>
      <div role="tablist" aria-label="Settings groups" aria-orientation="vertical" className="flex flex-col py-1">
        {SETTINGS_GROUPS.map(({ id, label, keys }, index) => {
          const selected = id === group
          return (
            <button
              key={id}
              type="button"
              role="tab"
              id={`settings-tab-${id}`}
              aria-selected={selected}
              aria-controls={`settings-panel-${id}`}
              tabIndex={selected ? 0 : -1}
              onClick={() => chooseSettingsGroup(id)}
              onKeyDown={e => onKey(e, index)}
              className={cn(
                'flex items-center justify-between gap-2 px-3 py-1.5 text-left hover:bg-[var(--color-muted)]',
                selected && 'bg-[var(--color-muted)] border-l-2 border-[var(--color-accent)] pl-[10px] font-medium',
              )}
            >
              {label}
              {groupDiffers(settings, keys) && (
                <span aria-hidden="true" title="Some settings in this group differ from the defaults" className="w-1.5 h-1.5 rounded-full bg-[var(--color-accent)] shrink-0" />
              )}
            </button>
          )
        })}
      </div>
    </div>
  )
}
