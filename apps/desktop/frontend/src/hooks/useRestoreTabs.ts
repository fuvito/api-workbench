import { useEffect, useRef } from 'react'
import { workspaceName } from '@/lib/workspaceName'
import type { Tabs, Workspace } from '@/hooks/appTypes'

type Left = {
  workspace: string
  files: { path: string; scenarioName: string | null }[]
  active: string | null
  away: boolean
}

/**
 * A local server puts its temporary workspace in place of the open one, whose tabs are closed.
 * This remembers them and opens them again, from the saved files, when that workspace is back.
 */
export function useRestoreTabs(tabs: Tabs, workspace: Workspace) {
  const left = useRef<Left | null>(null)

  function remember() {
    const root = workspace.workspacePath
    if (!root || workspaceName(root).temporary) return
    const norm = (p: string) => p.replace(/\\/g, '/')
    const prefix = norm(root).replace(/\/?$/, '/')
    const pathOf = (t: Tabs['tabs'][number]) => (t.kind === 'scenario' ? t.scenarioPath : t.filePath) ?? ''
    const open = tabs.tabs.filter(t => norm(pathOf(t)).startsWith(prefix))
    const active = open.find(t => t.id === tabs.activeTabId)
    left.current = {
      workspace: root,
      files: open.map(t => ({ path: pathOf(t), scenarioName: t.kind === 'scenario' ? t.scenarioName ?? '' : null })),
      active: active ? pathOf(active) : null,
      away: false,
    }
  }

  function forget() { left.current = null }

  async function reopen({ files, active }: Left) {
    for (const file of files) {
      if (file.scenarioName === null) await workspace.handleSelectFile(file.path)
      else tabs.openScenarioAsTab(file.path, file.scenarioName)
    }
    if (!active) return
    tabs.setTabsState(prev => {
      const found = prev.tabs.find(t => t.filePath === active || t.scenarioPath === active)
      return found ? { ...prev, activeTabId: found.id } : prev
    })
  }

  useEffect(() => {
    const was = left.current
    if (!was) return
    if (workspace.workspacePath !== was.workspace) { was.away = true; return }
    if (!was.away) return
    left.current = null
    reopen(was)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [workspace.workspacePath])

  return { remember, forget }
}
