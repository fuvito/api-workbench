import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, cleanup } from '@testing-library/react'
import { SettingsPanel, portProblem } from './SettingsPanel'
import { SettingsSidebarPanel } from './SettingsSidebarPanel'
import { resetSettingsGroup } from '@/lib/settingsGroups'
import type { AppSettings } from '@/lib/bridge'

const defaults: AppSettings = { theme: 'light', fontSize: 14, defaultTimeoutMs: 30000, proxyUrl: '', tlsSkipVerify: false, telemetryEnabled: false }

function setup(settings: AppSettings = defaults, withPreview = true) {
  const h = { onSave: vi.fn(), onReset: vi.fn(), onClose: vi.fn(), onPreview: withPreview ? vi.fn() : undefined }
  // the list of groups is in the side panel, the chosen group's settings are on the page
  render(<><SettingsSidebarPanel settings={settings} /><SettingsPanel settings={settings} {...h} /></>)
  return h
}

const modifiedDots = () => screen.queryAllByTitle('Modified from default')
const groupDots = () => screen.queryAllByTitle('Some settings in this group differ from the defaults')
const showGroup = (name: string) => fireEvent.click(screen.getByRole('tab', { name }))
const selectedGroup = () => screen.getByRole('tab', { selected: true }).textContent

// the dialog remembers the group it was left on: each test starts from nothing
beforeEach(() => { localStorage.clear(); resetSettingsGroup() })

describe('SettingsPanel', () => {
  it('starts from the supplied settings and flags nothing as modified at defaults', () => {
    setup()
    expect((screen.getByDisplayValue('Light') as HTMLSelectElement).value).toBe('light')
    expect(screen.getByText('Font size — 14px')).toBeInTheDocument()
    expect(modifiedDots()).toHaveLength(0)
  })

  it('flags every setting that differs from the defaults', () => {
    setup({ theme: 'dark', fontSize: 16, defaultTimeoutMs: 1000, proxyUrl: 'http://p:1', tlsSkipVerify: true, telemetryEnabled: true })
    expect(modifiedDots()).toHaveLength(6)
  })

  it('previews each change live and updates the modified marker', () => {
    const h = setup()
    fireEvent.change(screen.getByDisplayValue('Light'), { target: { value: 'dark' } })
    expect(h.onPreview).toHaveBeenLastCalledWith({ ...defaults, theme: 'dark' })
    expect(modifiedDots()).toHaveLength(1)

    fireEvent.change(screen.getByRole('slider'), { target: { value: '18' } })
    expect(h.onPreview).toHaveBeenLastCalledWith({ ...defaults, theme: 'dark', fontSize: 18 })
    expect(screen.getByText('Font size — 18px')).toBeInTheDocument()

    fireEvent.change(screen.getByPlaceholderText('30000'), { target: { value: '5000' } })
    expect(h.onPreview).toHaveBeenLastCalledWith(expect.objectContaining({ defaultTimeoutMs: 5000 }))

    showGroup('Network')
    fireEvent.click(screen.getByRole('checkbox'))
    showGroup('Privacy')
    fireEvent.click(screen.getByRole('checkbox'))
    expect(h.onPreview).toHaveBeenLastCalledWith(expect.objectContaining({ tlsSkipVerify: true, telemetryEnabled: true }))
  })

  it('works without a preview callback', () => {
    setup(defaults, false)
    expect(() => fireEvent.change(screen.getByDisplayValue('Light'), { target: { value: 'dark' } })).not.toThrow()
  })

  it('saves the edited settings and closes', () => {
    const h = setup()
    fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: ' http://proxy.test:3128 ' } })
    fireEvent.click(screen.getByText('Save'))
    expect(h.onSave).toHaveBeenCalledWith({ ...defaults, proxyUrl: ' http://proxy.test:3128 ' })
    expect(h.onClose).toHaveBeenCalled()
  })

  it('rejects an invalid proxy URL without saving, and clears the error when edited', () => {
    const h = setup()
    const input = screen.getByPlaceholderText('http://proxy.example.com:8080')
    fireEvent.change(input, { target: { value: 'not a url' } })
    fireEvent.click(screen.getByText('Save'))
    expect(screen.getByText(/Enter a valid URL/)).toBeInTheDocument()
    expect(h.onSave).not.toHaveBeenCalled()
    expect(h.onClose).not.toHaveBeenCalled()
    expect(input.className).toContain('border-red-500')

    fireEvent.change(input, { target: { value: 'http://ok.test' } })
    expect(screen.queryByText(/Enter a valid URL/)).not.toBeInTheDocument()
    fireEvent.click(screen.getByText('Save'))
    expect(h.onSave).toHaveBeenCalledTimes(1)
  })

  it('allows saving with an empty or whitespace proxy', () => {
    const h = setup()
    fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: '   ' } })
    fireEvent.click(screen.getByText('Save'))
    expect(h.onSave).toHaveBeenCalled()
  })

  it('cancel closes without saving', () => {
    const h = setup()
    fireEvent.click(screen.getByText('Cancel'))
    expect(h.onClose).toHaveBeenCalledTimes(1)
    expect(h.onSave).not.toHaveBeenCalled()
  })

  it('reset delegates to the parent', () => {
    const h = setup()
    fireEvent.click(screen.getByText('Reset to defaults'))
    expect(h.onReset).toHaveBeenCalledTimes(1)
  })
})

describe('SettingsPanel — client certificates', () => {
  it('edits the three file paths and saves them', () => {
    const h = setup()
    fireEvent.change(screen.getByLabelText('Client certificate file'), { target: { value: '/c/client.pem' } })
    fireEvent.change(screen.getByLabelText('Client key file'), { target: { value: '/c/client.key' } })
    fireEvent.change(screen.getByLabelText('CA certificate file'), { target: { value: '${CA_FILE}' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({
      clientCertFile: '/c/client.pem', clientKeyFile: '/c/client.key', caFile: '${CA_FILE}',
    }))
  })

  it('shows saved paths', () => {
    setup({ ...defaults, clientCertFile: '/c/client.pem' })
    expect((screen.getByLabelText('Client certificate file') as HTMLInputElement).value).toBe('/c/client.pem')
    expect((screen.getByLabelText('Client key file') as HTMLInputElement).value).toBe('')
  })
})

describe('SettingsPanel Dev server ports', () => {
  it('saves the configured ports', () => {
    const h = setup()
    fireEvent.change(screen.getByLabelText('Demo Server port'), { target: { value: '9090' } })
    fireEvent.change(screen.getByLabelText('Conformance Server port'), { target: { value: '9120' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({ demoServerPort: 9090, conformanceServerPort: 9120 }))
  })

  it('refuses an out-of-range port or two servers on the same port', () => {
    const h = setup()
    fireEvent.change(screen.getByLabelText('Demo Server port'), { target: { value: '80' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(screen.getByRole('alert')).toHaveTextContent('between 1024 and 65535')
    expect(h.onSave).not.toHaveBeenCalled()

    fireEvent.change(screen.getByLabelText('Demo Server port'), { target: { value: '9000' } })
    fireEvent.change(screen.getByLabelText('Conformance Server port'), { target: { value: '9000' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(screen.getByRole('alert')).toHaveTextContent('different ports')
    expect(h.onSave).not.toHaveBeenCalled()
  })

  it('treats 0 as automatic for both', () => {
    expect(portProblem(0, 0)).toBe('')
    expect(portProblem(0, 9000)).toBe('')
    expect(portProblem(1023, 0)).not.toBe('')
    expect(portProblem(70000, 0)).not.toBe('')
  })

  describe('Show on the left bar', () => {
    const setupLeft = (...args: Parameters<typeof setup>) => { const h = setup(...args); showGroup('Left bar'); return h }
    const box = (name: string) => screen.getByRole('checkbox', { name }) as HTMLInputElement
    const main = ['Requests', 'Scenarios', 'Conformance', 'Coverage', 'Spec Report', 'Agent Interoperability']
    const tools = ['CLI Command Builder']

    it('has one box for each section, only the CLI builder not ticked by default, and says where the rest is', () => {
      setupLeft()
      for (const name of main) expect(box(name).checked).toBe(true)
      for (const name of tools) expect(box(name).checked).toBe(false)
      expect(screen.getByText(/is in the More \(⋯\) menu/)).toBeInTheDocument()
      expect(modifiedDots()).toHaveLength(0)
    })

    it('saves a section taken off the bar and a tool put on it', () => {
      const h = setupLeft()
      fireEvent.click(box('Scenarios'))
      fireEvent.click(box('CLI Command Builder'))
      fireEvent.click(screen.getByText('Save'))
      expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({ hiddenSections: ['scenarios'], pinnedTools: ['cli'] }))
    })

    it('brings a section back when its box is ticked again', () => {
      setupLeft({ ...defaults, hiddenSections: ['coverage'], pinnedTools: ['cli'] })
      expect(box('Coverage').checked).toBe(false)
      fireEvent.click(box('Coverage'))
      expect(box('Coverage').checked).toBe(true)
      expect(box('CLI Command Builder').checked).toBe(true)
    })

    it('has presets that only tick the boxes, and marks the one that matches', () => {
      setupLeft()
      const preset = (name: string) => screen.getByRole('button', { name })
      const ticked = () => [...main, ...tools].filter(name => box(name).checked)
      expect(preset('Default')).toHaveAttribute('aria-pressed', 'true')
      fireEvent.click(preset('Requests only'))
      expect(ticked()).toEqual(['Requests'])
      expect(preset('Requests only')).toHaveAttribute('aria-pressed', 'true')
      expect(preset('Default')).toHaveAttribute('aria-pressed', 'false')
      fireEvent.click(preset('Contract Validation'))
      expect(ticked()).toEqual(['Requests', 'Scenarios', 'Coverage'])
      fireEvent.click(preset('Spec Conformance'))
      expect(ticked()).toEqual(['Requests', 'Conformance', 'Coverage'])
      fireEvent.click(box('Spec Report'))
      expect(preset('Spec Conformance')).toHaveAttribute('aria-pressed', 'false')
      fireEvent.click(preset('Default'))
      expect(ticked()).toEqual(main)
    })

    it('does not save anything when the page is closed with Cancel', () => {
      const h = setupLeft()
      fireEvent.click(box('CLI Command Builder'))
      fireEvent.click(screen.getByText('Cancel'))
      expect(h.onSave).not.toHaveBeenCalled()
      expect(h.onClose).toHaveBeenCalled()
    })
  })

  describe('Settings groups', () => {
    const GROUPS = ['Appearance', 'Left bar', 'Network', 'Dev servers', 'Privacy']

    it('lists the five groups in order, starts on the first, and shows only that group', () => {
      setup()
      expect(screen.getAllByRole('tab').map(t => t.textContent)).toEqual(GROUPS)
      expect(selectedGroup()).toBe('Appearance')
      expect(screen.getByRole('tabpanel')).toHaveAttribute('id', 'settings-panel-appearance')
      expect(screen.getByRole('combobox')).toBeInTheDocument() // the theme
      expect(screen.queryByRole('textbox', { name: 'Client key file' })).not.toBeInTheDocument()
    })

    it('shows the controls of the chosen group and hides the others', () => {
      setup()
      showGroup('Network')
      expect(selectedGroup()).toBe('Network')
      expect(screen.getByRole('textbox', { name: 'Client key file' })).toBeInTheDocument()
      expect(screen.queryByRole('slider')).not.toBeInTheDocument() // the font size is in Appearance
      showGroup('Dev servers')
      expect(screen.getByRole('spinbutton', { name: 'Demo Server port' })).toBeInTheDocument()
      showGroup('Privacy')
      expect(screen.getByRole('checkbox')).toBeInTheDocument()
    })

    it('keeps what was typed when the user moves to another group and back', () => {
      setup()
      showGroup('Network')
      fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: 'http://typed.test:1' } })
      showGroup('Appearance')
      showGroup('Network')
      expect((screen.getByPlaceholderText('http://proxy.example.com:8080') as HTMLInputElement).value).toBe('http://typed.test:1')
    })

    it('saves the changes of every group with one Save, and none with Cancel', () => {
      const h = setup()
      fireEvent.change(screen.getByDisplayValue('Light'), { target: { value: 'dark' } })
      showGroup('Network')
      fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: 'http://p.test:8080' } })
      showGroup('Dev servers')
      fireEvent.change(screen.getByRole('spinbutton', { name: 'Demo Server port' }), { target: { value: '8123' } })
      fireEvent.click(screen.getByText('Save'))
      expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({ theme: 'dark', proxyUrl: 'http://p.test:8080', demoServerPort: 8123 }))
    })

    it('opens the group that holds a problem when Save finds one', () => {
      const h = setup()
      showGroup('Network')
      fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: 'not a url' } })
      showGroup('Appearance')
      fireEvent.click(screen.getByText('Save'))
      expect(selectedGroup()).toBe('Network')
      expect(screen.getByText(/Enter a valid URL/)).toBeVisible()
      expect(h.onSave).not.toHaveBeenCalled()

      fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: '' } })
      showGroup('Dev servers')
      fireEvent.change(screen.getByRole('spinbutton', { name: 'Demo Server port' }), { target: { value: '80' } })
      showGroup('Privacy')
      fireEvent.click(screen.getByText('Save'))
      expect(selectedGroup()).toBe('Dev servers')
      expect(screen.getByRole('alert')).toBeVisible()
      expect(h.onSave).not.toHaveBeenCalled()
    })

    it('remembers the group it was left on, and starts on the first when what it remembered is unknown', () => {
      const first = setup()
      showGroup('Privacy')
      expect(first.onSave).not.toHaveBeenCalled()
      cleanup()
      resetSettingsGroup() // a new start of the app reads what was remembered
      setup()
      expect(selectedGroup()).toBe('Privacy')
      cleanup()
      localStorage.setItem('ui.settingsGroup', 'a-group-that-is-gone')
      resetSettingsGroup()
      setup()
      expect(selectedGroup()).toBe('Appearance')
    })

    it('marks a group whose settings differ from the defaults, and no group at the defaults', () => {
      setup()
      expect(groupDots()).toHaveLength(0)
      cleanup()
      setup({ ...defaults, proxyUrl: 'http://p:1', telemetryEnabled: true, hiddenSections: ['cli'] })
      const marked = screen.getAllByRole('tab').filter(t => t.querySelector('[title^="Some settings"]')).map(t => t.textContent)
      expect(marked).toEqual(['Left bar', 'Network', 'Privacy'])
    })

    it('moves between the groups with the arrow keys, Home and End', () => {
      setup()
      const key = (name: string, k: string) => fireEvent.keyDown(screen.getByRole('tab', { name }), { key: k })
      key('Appearance', 'ArrowDown')
      expect(selectedGroup()).toBe('Left bar')
      key('Left bar', 'ArrowUp')
      key('Appearance', 'ArrowUp')
      expect(selectedGroup()).toBe('Privacy') // wraps around
      key('Privacy', 'Home')
      expect(selectedGroup()).toBe('Appearance')
      key('Appearance', 'End')
      expect(selectedGroup()).toBe('Privacy')
      expect(screen.getByRole('tab', { name: 'Privacy' })).toHaveAttribute('tabindex', '0')
      expect(screen.getByRole('tab', { name: 'Appearance' })).toHaveAttribute('tabindex', '-1')
    })
  })
})
