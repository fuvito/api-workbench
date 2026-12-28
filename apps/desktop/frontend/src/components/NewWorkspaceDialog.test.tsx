import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, act } from '@testing-library/react'

vi.mock('@/lib/bridge', () => ({
  newWorkspaceLocation: vi.fn(), pickWorkspaceLocation: vi.fn(), workspaceFolder: vi.fn(), createWorkspace: vi.fn(),
}))

import * as bridge from '@/lib/bridge'
import { NewWorkspaceDialog } from './NewWorkspaceDialog'

const b = vi.mocked(bridge)

beforeEach(() => {
  vi.resetAllMocks()
  b.newWorkspaceLocation.mockResolvedValue('/home/me')
  b.workspaceFolder.mockImplementation(async (location, name) => (name.includes('/') ? { folder: '', error: 'a name cannot hold /' } : { folder: `${location}/${name}`, notEmpty: name === 'taken' }))
  b.createWorkspace.mockImplementation(async (location, name) => ({ folder: `${location}/${name}` }))
})

async function setup() {
  const h = { onClose: vi.fn(), onCreated: vi.fn() }
  await act(async () => { render(<NewWorkspaceDialog {...h} />) })
  const type = async (label: RegExp, value: string) => { await act(async () => { fireEvent.change(screen.getByLabelText(label), { target: { value } }) }) }
  const create = () => screen.getByRole('button', { name: 'Create' })
  return { ...h, type, create }
}

describe('NewWorkspaceDialog', () => {
  it('shows the folder that will be made, and makes it', async () => {
    const d = await setup()
    expect(screen.getByLabelText(/^Location/)).toHaveValue('/home/me')
    expect(d.create()).toBeDisabled()
    await d.type(/^Name/, 'shop')
    expect(screen.getByTestId('ws-folder')).toHaveTextContent('Will be created: /home/me/shop')
    await d.type(/^Description/, 'Orders')
    await act(async () => { fireEvent.click(d.create()) })
    expect(b.createWorkspace).toHaveBeenCalledWith('/home/me', 'shop', 'Orders')
    expect(d.onCreated).toHaveBeenCalledWith('/home/me/shop')
  })

  it('refuses a folder that is not empty and a name that cannot be used', async () => {
    const d = await setup()
    await d.type(/^Name/, 'taken')
    expect(screen.getByTestId('ws-folder')).toHaveTextContent('use Open Workspace')
    expect(d.create()).toBeDisabled()
    await d.type(/^Name/, 'a/b')
    expect(screen.getByRole('alert')).toHaveTextContent('a name cannot hold /')
    expect(d.create()).toBeDisabled()
    expect(b.createWorkspace).not.toHaveBeenCalled()
  })
})
