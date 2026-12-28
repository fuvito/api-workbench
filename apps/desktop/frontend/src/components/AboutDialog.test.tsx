import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { AboutDialog, APP_VERSION } from './AboutDialog'

const external = vi.hoisted(() => ({ openExternal: vi.fn(), FEEDBACK_URL: 'https://github.com/fuvito/api-workbench/issues/new/choose' }))
vi.mock('@/lib/external', () => external)

describe('AboutDialog', () => {
  it('offers a way to send feedback', () => {
    render(<AboutDialog onClose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Report a problem or suggest an idea' }))
    expect(external.openExternal).toHaveBeenCalledWith('https://github.com/fuvito/api-workbench/issues/new/choose')
  })

  it('opens on the About tab with version and stack', () => {
    render(<AboutDialog onClose={vi.fn()} />)
    expect(screen.getByText(`Version ${APP_VERSION}`)).toBeInTheDocument()
    expect(screen.getByText('Go 1.26 + Wails v2')).toBeInTheDocument()
    expect(screen.getByText('MIT')).toBeInTheDocument()
  })

  it('shows release notes with only the newest marked latest', () => {
    render(<AboutDialog onClose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Release Notes' }))
    expect(screen.getByText('v0.3.0')).toBeInTheDocument()
    expect(screen.getByText('v0.2.0')).toBeInTheDocument()
    expect(screen.getByText('v0.1.0')).toBeInTheDocument()
    expect(screen.getAllByText('Latest')).toHaveLength(1)
  })

  it('shows the privacy statement, license and third-party notices', () => {
    render(<AboutDialog onClose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Legal' }))
    expect(screen.getByText('No data leaves your device')).toBeInTheDocument()
    expect(screen.getByText(/Permission is hereby granted/)).toBeInTheDocument()
    expect(screen.getByText('Wails v2')).toBeInTheDocument()
    expect(screen.getByText('cobra')).toBeInTheDocument()
  })

  it('shows each dependency as a short link that opens its page', () => {
    render(<AboutDialog onClose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Legal' }))
    const link = screen.getByRole('button', { name: 'remarkjs/react-markdown' })
    expect(link).toHaveAttribute('title', 'https://github.com/remarkjs/react-markdown')
    fireEvent.click(link)
    expect(external.openExternal).toHaveBeenCalledWith('https://github.com/remarkjs/react-markdown')
  })

  it('switches back to About', () => {
    render(<AboutDialog onClose={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Legal' }))
    fireEvent.click(screen.getByRole('button', { name: 'About' }))
    expect(screen.getByText('Runtime')).toBeInTheDocument()
  })

  it('closes from the backdrop but not from inside the dialog', () => {
    const onClose = vi.fn()
    render(<AboutDialog onClose={onClose} />)
    fireEvent.click(screen.getByText('Clear Signal'))
    expect(onClose).not.toHaveBeenCalled()
    fireEvent.click(screen.getByText('Clear Signal').closest('.fixed')!)
    expect(onClose).toHaveBeenCalledTimes(1)
  })
})
