import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent, within } from '@testing-library/react'
import { ActivityRail } from './ActivityRail'

function setup(over: Partial<React.ComponentProps<typeof ActivityRail>> = {}) {
  const props: React.ComponentProps<typeof ActivityRail> = {
    activeTab: 'explorer',
    expanded: false,
    onTabClick: vi.fn(),
    onToggleExpanded: vi.fn(),
    onShowSettings: vi.fn(),
    onShowHelp: vi.fn(),
    ...over,
  }
  const utils = render(<ActivityRail {...props} />)
  return { props, ...utils }
}

describe('ActivityRail', () => {
  it('renders the three primary tabs, settings, help and toggle', () => {
    setup()
    for (const name of ['Requests', 'Scenarios', 'Coverage', 'Settings', 'Help']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
    expect(screen.getByTitle('Expand rail')).toBeInTheDocument()
  })

  it('renders the page icons and the More entry, Workspace first; the CLI builder is not on the bar until pinned', () => {
    setup()
    for (const name of ['Workspace', 'Requests', 'Scenarios', 'Coverage', 'Conformance', 'More pages']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
    for (const name of ['CLI Command Builder']) {
      expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
    }
    const first = screen.getByRole('navigation', { name: 'Activity' }).querySelector('button')
    expect(first).toHaveAttribute('aria-label', 'Workspace')
  })

  it('puts a section the user took off the bar in the More menu, and keeps Workspace, Settings and Help whatever the setting says', () => {
    setup({ hidden: ['scenarios', 'workspace', 'settings', 'help'] })
    expect(screen.queryByRole('button', { name: 'Scenarios' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'More pages' }))
    expect(screen.getAllByRole('menuitem').map(i => i.textContent)).toEqual(['Scenarios', 'CLI Command Builder'])
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'Escape' })
    for (const name of ['Workspace', 'Requests', 'Conformance', 'Coverage', 'Settings', 'Help']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('lights the More entry while a page taken off the bar is the one in use', () => {
    setup({ hidden: ['conformance'], activeTab: 'conformance' })
    expect(screen.getByRole('button', { name: 'More pages: Conformance' })).toHaveAttribute('aria-current', 'page')
    expect(screen.queryByRole('button', { name: 'Conformance' })).not.toBeInTheDocument()
  })

  it('names the purpose above its pages, on the bar, in the menu and in the tooltip of the narrow bar', () => {
    const headings = () => Array.from(document.querySelectorAll('p'), p => p.textContent)
    const wide = setup({ expanded: true })
    expect(headings()).toEqual(['Contract Validation', 'Spec Conformance', 'Spec Review'])
    wide.unmount()
    const off = setup({ expanded: true, hidden: ['conformance', 'coverage'] })
    expect(headings()).toEqual(['Contract Validation', 'Spec Review'])
    fireEvent.click(screen.getByRole('button', { name: 'More pages' }))
    expect(headings()).toEqual(['Contract Validation', 'Spec Review', 'Spec Conformance'])
    off.unmount()
    setup({ expanded: false })
    expect(headings()).toEqual([])
    expect(screen.getByRole('button', { name: 'Coverage' })).toHaveAttribute('title', 'Spec Conformance: Coverage')
  })

  it('draws no line where a whole group is off the bar', () => {
    setup({ hidden: ['scenarios'] })
    expect(within(screen.getByRole('navigation', { name: 'Activity' })).getAllByRole('separator')).toHaveLength(4)
  })

  it('lists everything when nothing is hidden', () => {
    setup({ hidden: [], pinned: ['specreport', 'agentreadiness', 'cli'] })
    expect(screen.getAllByRole('button').length).toBeGreaterThanOrEqual(8)
    for (const name of ['Scenarios', 'CLI Command Builder', 'Conformance', 'Spec Report', 'Agent Interoperability']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('lights every section in the one accent colour: colour means state elsewhere (pass, fail), not place', () => {
    const lit = (tab: React.ComponentProps<typeof ActivityRail>['activeTab'], name: string) => {
      const { unmount } = setup({ activeTab: tab, pinned: ['specreport', 'agentreadiness', 'cli'] })
      const cls = screen.getByRole('button', { name }).className
      unmount()
      return cls.split(/\s+/).filter(c => c.startsWith('text-')).join(' ')
    }
    const lights = [lit('explorer', 'Requests'), lit('scenarios', 'Scenarios'), lit('conformance', 'Conformance'), lit('coverage', 'Coverage'), lit('agentreadiness', 'Agent Interoperability')]
    expect(new Set(lights).size).toBe(1)
    expect(lights[0]).toContain('--color-accent-text')
  })

  it('keeps the pages in order, then More, then Settings and Help', () => {
    setup()
    const names = (el: Element) => Array.from(el.querySelectorAll('button'), b => b.getAttribute('aria-label') ?? b.textContent)
    const nav = screen.getByRole('navigation', { name: 'Activity' })
    expect(names(nav)).toEqual(['Workspace', 'Requests', 'Scenarios', 'Conformance', 'Coverage', 'Spec Report', 'Agent Interoperability'])
    expect(names(nav.nextElementSibling!).slice(0, 3)).toEqual(['More pages', 'Settings', 'Help'])
  })

  it('keeps a pinned tool on the bar, set apart by a line, and the rest under More', () => {
    setup({ pinned: ['cli'], hidden: ['specreport'] })
    const nav = screen.getByRole('navigation', { name: 'Activity' })
    expect(within(nav).getByRole('button', { name: 'Agent Interoperability' })).toBeInTheDocument()
    expect(within(nav).getAllByRole('separator').length).toBeGreaterThanOrEqual(2)
    expect(screen.getByRole('button', { name: 'CLI Command Builder' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'More pages' }))
    expect(screen.getAllByRole('menuitem').map(i => i.textContent)).toEqual(['Spec Report'])
  })

  it('shows no More entry when everything is on the bar', () => {
    setup({ pinned: ['specreport', 'agentreadiness', 'cli'] })
    expect(screen.queryByRole('button', { name: /^More pages/ })).not.toBeInTheDocument()
  })

  it('opens the More menu, moves with the arrow keys, opens a page, and closes with Escape', () => {
    const { props } = setup({ hidden: ['specreport', 'agentreadiness'] })
    const entry = screen.getByRole('button', { name: 'More pages' })
    expect(entry).toHaveAttribute('aria-haspopup', 'menu')
    fireEvent.click(entry)
    expect(entry).toHaveAttribute('aria-expanded', 'true')
    const items = screen.getAllByRole('menuitem')
    expect(items.map(i => i.textContent)).toEqual(['Spec Report', 'Agent Interoperability', 'CLI Command Builder'])
    expect(items[0]).toHaveFocus()
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'ArrowDown' })
    expect(items[1]).toHaveFocus()
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'ArrowUp' })
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'ArrowUp' })
    expect(items[2]).toHaveFocus()
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'Escape' })
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
    expect(entry).toHaveFocus()
    fireEvent.click(entry)
    fireEvent.click(screen.getByRole('menuitem', { name: 'Agent Interoperability' }))
    expect(props.onTabClick).toHaveBeenCalledWith('agentreadiness')
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
  })

  it('closes the More menu when the user clicks elsewhere', () => {
    setup({ hidden: ['specreport', 'agentreadiness'] })
    fireEvent.click(screen.getByRole('button', { name: 'More pages' }))
    fireEvent.mouseDown(document.body)
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
  })

  it('lights the More entry without renaming it, expanded or not', () => {
    const { unmount } = setup({ activeTab: 'specreport', expanded: true, hidden: ['specreport', 'agentreadiness'] })
    const entry = screen.getByRole('button', { name: 'More pages: Spec Report' })
    expect(entry).toHaveAttribute('aria-current', 'page')
    expect(entry).toHaveTextContent('More')
    expect(document.querySelectorAll('[aria-current="page"]')).toHaveLength(1)
    unmount()
    setup({ activeTab: 'explorer', hidden: ['specreport', 'agentreadiness'] })
    expect(screen.getByRole('button', { name: 'More pages' })).not.toHaveAttribute('aria-current')
  })

  it('lights exactly the icon the app names, whatever kind it is', () => {
    for (const [tab, name] of [['workspace', 'Workspace'], ['explorer', 'Requests'], ['scenarios', 'Scenarios'], ['coverage', 'Coverage'], ['conformance', 'Conformance'], ['agentreadiness', 'Agent Interoperability'], ['cli', 'CLI Command Builder']] as const) {
      const { unmount } = setup({ activeTab: tab, pinned: ['specreport', 'agentreadiness', 'cli'] })
      expect(document.querySelectorAll('[aria-current="page"]')).toHaveLength(1)
      expect(screen.getByRole('button', { name })).toHaveAttribute('aria-current', 'page')
      unmount()
    }
    setup({ activeTab: 'coverage' })
    expect(screen.queryByRole('button', { name: 'History' })).not.toBeInTheDocument()
  })

  it('reports tab clicks', () => {
    const { props } = setup()
    fireEvent.click(screen.getByRole('button', { name: 'Scenarios' }))
    fireEvent.click(screen.getByRole('button', { name: 'Coverage' }))
    fireEvent.click(screen.getByRole('button', { name: 'Workspace' }))
    fireEvent.click(screen.getByRole('button', { name: 'Conformance' }))
    fireEvent.click(screen.getByRole('button', { name: 'More pages' }))
    fireEvent.click(screen.getByRole('menuitem', { name: 'CLI Command Builder' }))
    expect(props.onTabClick).toHaveBeenNthCalledWith(1, 'scenarios')
    expect(props.onTabClick).toHaveBeenNthCalledWith(2, 'coverage')
    expect(props.onTabClick).toHaveBeenNthCalledWith(3, 'workspace')
    expect(props.onTabClick).toHaveBeenNthCalledWith(4, 'conformance')
    expect(props.onTabClick).toHaveBeenNthCalledWith(5, 'cli')
  })

  it('opens settings and help', () => {
    const { props } = setup()
    fireEvent.click(screen.getByRole('button', { name: 'Settings' }))
    fireEvent.click(screen.getByRole('button', { name: 'Help' }))
    expect(props.onShowSettings).toHaveBeenCalledTimes(1)
    expect(props.onShowHelp).toHaveBeenCalledTimes(1)
  })

  it('toggles expansion', () => {
    const { props } = setup()
    fireEvent.click(screen.getByTitle('Expand rail'))
    expect(props.onToggleExpanded).toHaveBeenCalledTimes(1)
  })

  it('is narrow and label-free when collapsed', () => {
    const { container } = setup()
    expect((container.firstChild as HTMLElement).style.width).toBe('45px')
    expect(screen.queryByText('Collapse')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Requests' })).toHaveAttribute('title', 'Requests')
  })

  it('shows labels and no tooltips when expanded', () => {
    const { container } = setup({ expanded: true })
    const rail = container.firstChild as HTMLElement
    expect(rail.style.width).toBe('max-content')
    expect(rail.style.minWidth).toBe('185px')
    expect(rail.style.maxWidth).toBe('40vw')
    expect(screen.getByText('Requests')).toBeInTheDocument()
    expect(screen.getByText('Coverage')).toBeInTheDocument()
    expect(screen.getByText('Collapse')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Requests' })).not.toHaveAttribute('title')
    expect(screen.getByTitle('Collapse rail')).toBeInTheDocument()
  })

  it('hides the demo indicator unless the demo server is running', () => {
    setup()
    expect(screen.queryByRole('button', { name: 'Stop demo server' })).not.toBeInTheDocument()
  })

  it('shows a stop-demo control while the demo runs', () => {
    const onStopDemo = vi.fn()
    setup({ runningServer: { label: 'Stop Demo', name: 'demo server', onStop: onStopDemo } })
    fireEvent.click(screen.getByRole('button', { name: 'Stop demo server' }))
    expect(onStopDemo).toHaveBeenCalledTimes(1)
    expect(screen.queryByText('Stop Demo')).not.toBeInTheDocument()
  })

  it('labels the stop-demo control when expanded', () => {
    setup({ runningServer: { label: 'Stop Demo', name: 'demo server', onStop: () => {} }, expanded: true })
    expect(screen.getByText('Stop Demo')).toBeInTheDocument()
  })
})
