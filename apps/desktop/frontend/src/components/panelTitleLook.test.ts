import { describe, it, expect } from 'vitest'
import { panelTitleCls, panelHeadingCls, panelTabCls, panelTitleTextCls } from '@/lib/styles'

const PANELS = [
  'Sidebar', 'ScenariosPanel', 'CoverageSidebarPanel', 'ConformanceSidebarPanel',
  'CliBuilderSidebarPanel', 'SpecReportSidebarPanel', 'AgentReadinessSidebarPanel',
]

const sources = import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

// One look for one kind of element: the title of a side panel has one type, one letter-spacing and one padding,
// whichever panel it is in. A panel takes it from lib/styles.ts and never spells its own.
describe('side panel titles', () => {
  it('share one type: size, weight, case and letter-spacing', () => {
    for (const cls of [panelTitleCls, panelHeadingCls, panelTabCls(true), panelTabCls(false), panelTitleTextCls]) {
      expect(cls).toContain('text-label font-semibold uppercase tracking-widest')
    }
  })

  it('share one padding: a title and a tab are the same height', () => {
    expect(panelTitleCls).toContain('px-3 py-2')
    expect(panelTabCls(true)).toContain('px-3 py-2')
  })

  it('a panel with one title shows it as a lit tab, with the underline', () => {
    expect(panelTitleCls).toContain(panelTabCls(true))
  })

  it('are not spelled again in the panels', () => {
    const bad = PANELS.filter(name => /uppercase/.test(sources[`./${name}.tsx`] ?? 'missing'))
    // the date headings of the request history are a list header with an edge, not a title
    expect(bad.filter(n => n !== 'Sidebar')).toEqual([])
    const sidebar = (sources['./Sidebar.tsx'].match(/[^\n]*uppercase[^\n]*/g) ?? [])
    for (const line of sidebar) expect(line).toContain('tracking-widest')
  })
})
