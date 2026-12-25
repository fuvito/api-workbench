import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { PanelMenu } from './PanelMenu'

describe('PanelMenu', () => {
  it('renders nothing without items', () => {
    const { container } = render(<PanelMenu items={[]} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('opens, runs an item and closes', () => {
    const run = vi.fn()
    render(<PanelMenu items={[{ label: 'Refresh', onSelect: run }]} />)
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'More actions' }))
    fireEvent.click(screen.getByRole('menuitem', { name: 'Refresh' }))
    expect(run).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
  })

  it('closes on Escape and on a click outside', () => {
    render(<PanelMenu items={[{ label: 'Refresh', onSelect: vi.fn() }]} />)
    fireEvent.click(screen.getByRole('button', { name: 'More actions' }))
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'More actions' }))
    fireEvent.mouseDown(document.body)
    expect(screen.queryByRole('menu')).not.toBeInTheDocument()
  })
})
