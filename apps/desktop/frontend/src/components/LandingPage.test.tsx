import { describe, it, expect, vi } from 'vitest'
import { cleanup, render, screen, fireEvent } from '@testing-library/react'
import { LandingPage } from './LandingPage'

vi.mock('@/lib/bridge', () => ({ getWorkspaceDescriptions: vi.fn(async (folders: string[]) => (folders.includes('/work/shop') ? { '/work/shop': 'Orders and payments' } : {})) }))

function setup(over: Partial<React.ComponentProps<typeof LandingPage>> = {}) {
  const props: React.ComponentProps<typeof LandingPage> = {
    recentWorkspaces: [],
    demoStarting: false,
    demoRunning: false,
    onNewWorkspace: vi.fn(),
    onOpenWorkspace: vi.fn(),
    onStartFromSpec: vi.fn(),
    onOpenRecentWorkspace: vi.fn(),
    onTryDemo: vi.fn(),
    onStopDemo: vi.fn(),
    ...over,
  }
  render(<LandingPage {...props} />)
  return props
}

describe('LandingPage', () => {
  it('shows branding and primary actions without recents', () => {
    const p = setup()
    expect(screen.getByText('Clear Signal')).toBeInTheDocument()
    expect(screen.queryByText(/Resume/)).not.toBeInTheDocument()
    expect(screen.queryByText('Recent')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /New Workspace/ }))
    fireEvent.click(screen.getByRole('button', { name: /Open Workspace/ }))
    expect(p.onNewWorkspace).toHaveBeenCalledTimes(1)
    expect(p.onOpenWorkspace).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: /Start from a spec/ }))
    expect(p.onStartFromSpec).toHaveBeenCalledTimes(1)
  })

  it('offers to resume the most recent workspace', () => {
    const p = setup({ recentWorkspaces: ['C:\\dev\\api-one', '/home/me/api-two'] })
    fireEvent.click(screen.getByRole('button', { name: /Resume api-one/ }))
    expect(p.onOpenRecentWorkspace).toHaveBeenCalledWith('C:\\dev\\api-one')
  })

  it('lists recents with name and full folder path and opens one', () => {
    const p = setup({ recentWorkspaces: ['C:\\dev\\api-one', '/home/me/api-two'] })
    expect(screen.getByText('api-two')).toBeInTheDocument()
    expect(screen.getByText('/home/me/api-two')).toBeInTheDocument()
    expect(screen.getByText('C:\\dev\\api-one')).toBeInTheDocument()
    fireEvent.click(screen.getByText('api-two'))
    expect(p.onOpenRecentWorkspace).toHaveBeenCalledWith('/home/me/api-two')
  })

  it('shows at most six recents', () => {
    setup({ recentWorkspaces: Array.from({ length: 9 }, (_, i) => `/w/ws${i}`) })
    expect(screen.getByText('ws5')).toBeInTheDocument()
    expect(screen.queryByText('ws6')).not.toBeInTheDocument()
  })

  it('falls back to the raw path for a single-segment workspace', () => {
    setup({ recentWorkspaces: ['solo'] })
    expect(screen.getAllByText('solo').length).toBeGreaterThan(0)
  })

  it('puts the demo first for a newcomer, and after the workspace buttons when there is one to resume', () => {
    const order = () => screen.getAllByRole('button').map(b => b.textContent?.trim() ?? '').filter(t => /demo|Resume|New Workspace|Start from/.test(t))
    setup({ recentWorkspaces: [] })
    expect(order()[0]).toBe('Try the demo')
    cleanup()
    setup({ recentWorkspaces: ['/w/api-one'] })
    expect(order()[0]).toMatch(/^Resume/)
    expect(order().indexOf('Try the demo')).toBeGreaterThan(order().indexOf('Start from a spec…'))
  })

  it('starts the demo', () => {
    const p = setup()
    fireEvent.click(screen.getByRole('button', { name: /Try the demo/ }))
    expect(p.onTryDemo).toHaveBeenCalledTimes(1)
  })

  it('disables the demo button while starting', () => {
    setup({ demoStarting: true })
    expect(screen.getByRole('button', { name: /Starting demo/ })).toBeDisabled()
  })

  it('offers to stop a running demo', () => {
    const p = setup({ demoRunning: true })
    expect(screen.queryByRole('button', { name: /Try the demo/ })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /Stop demo/ }))
    expect(p.onStopDemo).toHaveBeenCalledTimes(1)
  })
})

describe('LandingPage descriptions', () => {
  it('shows the description of a recent workspace under its name', async () => {
    setup({ recentWorkspaces: ['/work/shop', '/work/other'] })
    expect(await screen.findByText('Orders and payments')).toBeInTheDocument()
  })
})
