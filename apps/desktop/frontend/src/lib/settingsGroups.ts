import { useSyncExternalStore } from 'react'
import type { AppSettings } from '@/lib/bridge'

export const SETTINGS_DEFAULTS: AppSettings = {
  theme: 'light', fontSize: 14, defaultTimeoutMs: 30000, proxyUrl: '', tlsSkipVerify: false,
  telemetryEnabled: false, demoServerPort: 0, conformanceServerPort: 0,
}

// The groups of the Settings page, in the order of the list in its side panel. `keys` are the settings of a
// group, so that a group whose settings differ from the defaults can be marked.
export const SETTINGS_GROUPS: { id: string; label: string; keys: (keyof AppSettings)[] }[] = [
  { id: 'appearance', label: 'Appearance', keys: ['theme', 'fontSize'] },
  { id: 'leftbar', label: 'Left bar', keys: ['hiddenSections', 'pinnedTools'] },
  { id: 'network', label: 'Network', keys: ['defaultTimeoutMs', 'proxyUrl', 'tlsSkipVerify', 'clientCertFile', 'clientKeyFile', 'caFile'] },
  { id: 'servers', label: 'Dev servers', keys: ['demoServerPort', 'conformanceServerPort'] },
  { id: 'privacy', label: 'Privacy', keys: ['telemetryEnabled'] },
]

export function settingChanged<K extends keyof AppSettings>(s: AppSettings, key: K): boolean {
  return (s[key] ?? SETTINGS_DEFAULTS[key] ?? '') !== (SETTINGS_DEFAULTS[key] ?? '') // an unset optional setting is its default
}

// Whether the settings on the page differ from the saved ones.
export function settingsEdited(draft: AppSettings, saved: AppSettings): boolean {
  const value = (s: AppSettings, k: keyof AppSettings) => JSON.stringify(s[k] ?? SETTINGS_DEFAULTS[k] ?? (k === 'hiddenSections' || k === 'pinnedTools' ? [] : ''))
  return (Object.keys({ ...saved, ...draft }) as (keyof AppSettings)[]).some(k => value(draft, k) !== value(saved, k))
}

export function groupDiffers(s: AppSettings, keys: (keyof AppSettings)[]): boolean {
  return keys.some(k => (k === 'hiddenSections' ? (s.hiddenSections ?? []).length > 0 : k === 'pinnedTools' ? (s.pinnedTools ?? []).length > 0 : settingChanged(s, k)))
}

const GROUP_KEY = 'ui.settingsGroup'

// The group used last time; the first one when nothing, or something unknown, was remembered.
function rememberedGroup(): string {
  try {
    const id = localStorage.getItem(GROUP_KEY)
    if (id && SETTINGS_GROUPS.some(g => g.id === id)) return id
  } catch { /* storage may be blocked: start on the first group */ }
  return SETTINGS_GROUPS[0].id
}

// The list is in the side panel and the group's settings are on the page: both read the chosen group here.
let current: string | null = null
const listeners = new Set<() => void>()

function currentGroup(): string {
  if (current === null) current = rememberedGroup()
  return current
}

export function chooseSettingsGroup(id: string) {
  current = id
  try { localStorage.setItem(GROUP_KEY, id) } catch { /* remembering is a convenience */ }
  listeners.forEach(l => l())
}

// A new page starts from what is remembered, so tests (and a reload) begin clean.
export function resetSettingsGroup() {
  current = null
  listeners.forEach(l => l())
}

export function useSettingsGroup(): string {
  return useSyncExternalStore(l => { listeners.add(l); return () => { listeners.delete(l) } }, currentGroup)
}
