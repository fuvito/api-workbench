import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import type { AppSettings } from '@/lib/bridge'

vi.mock('@/lib/bridge', () => ({
  getSettings: vi.fn(),
  saveSettings: vi.fn(),
  resetSettings: vi.fn(),
}))

import { getSettings, saveSettings, resetSettings } from '@/lib/bridge'
import { useSettings } from './useSettings'

const light: AppSettings = { theme: 'light', fontSize: 16, defaultTimeoutMs: 1000, proxyUrl: '', tlsSkipVerify: false, telemetryEnabled: false }
const dark: AppSettings = { ...light, theme: 'dark', fontSize: 13 }

beforeEach(() => {
  vi.clearAllMocks()
  document.documentElement.className = ''
  document.documentElement.style.removeProperty('--font-size-code')
})

describe('useSettings', () => {
  it('starts with light defaults', () => {
    const { result } = renderHook(() => useSettings())
    expect(result.current.settings).toMatchObject({ theme: 'light', fontSize: 14, defaultTimeoutMs: 30000, telemetryEnabled: false })
  })

  it('loadSettings applies theme and font size to the document', async () => {
    vi.mocked(getSettings).mockResolvedValue(light)
    const { result } = renderHook(() => useSettings())
    await act(() => result.current.loadSettings())

    expect(result.current.settings).toEqual(light)
    expect(document.documentElement.classList.contains('light')).toBe(true)
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(document.documentElement.style.getPropertyValue('--font-size-code')).toBe('16px')
  })

  it('loadSettings keeps the defaults when the backend fails', async () => {
    vi.mocked(getSettings).mockRejectedValue(new Error('boom'))
    const { result } = renderHook(() => useSettings())
    await act(() => result.current.loadSettings())
    expect(result.current.settings.theme).toBe('light')
  })

  it('handleSaveSettings stores what the backend returns, not what was sent', async () => {
    vi.mocked(saveSettings).mockResolvedValue({ ...light, fontSize: 24 })
    const { result } = renderHook(() => useSettings())
    await act(() => result.current.handleSaveSettings({ ...light, fontSize: 99 }))

    expect(saveSettings).toHaveBeenCalledWith({ ...light, fontSize: 99 })
    expect(result.current.settings.fontSize).toBe(24)
    expect(document.documentElement.style.getPropertyValue('--font-size-code')).toBe('24px')
  })

  it('handleSaveSettings leaves state alone on failure', async () => {
    const err = vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.mocked(saveSettings).mockRejectedValue(new Error('disk full'))
    const { result } = renderHook(() => useSettings())
    await act(() => result.current.handleSaveSettings(dark))
    expect(result.current.settings.theme).toBe('light')
    expect(err).toHaveBeenCalled()
    err.mockRestore()
  })

  it('handleToggleTheme flips dark and light through the backend', async () => {
    vi.mocked(saveSettings).mockImplementation(async s => s)
    const { result } = renderHook(() => useSettings())
    await act(() => result.current.handleToggleTheme())
    expect(saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ theme: 'dark' }))
    expect(result.current.settings.theme).toBe('dark')
    await act(() => result.current.handleToggleTheme())
    expect(saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ theme: 'light' }))
    expect(document.documentElement.classList.contains('light')).toBe(true)
  })

  it('handleResetSettings restores defaults and says it worked', async () => {
    vi.mocked(resetSettings).mockResolvedValue(dark)
    const { result } = renderHook(() => useSettings())
    let ok = false
    await act(async () => { ok = await result.current.handleResetSettings() })
    expect(result.current.settings).toEqual(dark)
    expect(ok).toBe(true)
  })

  it('handleResetSettings says it failed, so the page stays open', async () => {
    const err = vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.mocked(resetSettings).mockRejectedValue(new Error('nope'))
    const { result } = renderHook(() => useSettings())
    let ok = true
    await act(async () => { ok = await result.current.handleResetSettings() })
    expect(ok).toBe(false)
    err.mockRestore()
  })
})
