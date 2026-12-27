import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { EnvContext, EnvPicker, type EnvChoice } from './EnvPicker'

const environments = [{ name: 'local', path: '/e/local.yaml' }, { name: 'prod', path: '/e/prod.yaml' }]

function renderPicker(over: Partial<EnvChoice> = {}) {
  const choice = { environments, activeEnv: environments[0], onEnvChange: vi.fn(), onEditEnv: vi.fn(), ...over }
  render(<EnvContext.Provider value={choice}><EnvPicker /></EnvContext.Provider>)
  return choice
}

describe('EnvPicker', () => {
  it('lists environments with the active one selected, and reports changes', () => {
    const h = renderPicker()
    const select = screen.getByRole('combobox', { name: 'Environment' }) as HTMLSelectElement
    expect(select.value).toBe('/e/local.yaml')
    expect(Array.from(select.options).map(o => o.textContent)).toEqual(['No environment', 'local', 'prod'])
    fireEvent.change(select, { target: { value: '/e/prod.yaml' } })
    expect(h.onEnvChange).toHaveBeenCalledWith('/e/prod.yaml')
    fireEvent.change(select, { target: { value: '' } })
    expect(h.onEnvChange).toHaveBeenLastCalledWith('')
  })

  it('selects "No environment" when none is active', () => {
    renderPicker({ activeEnv: null })
    expect((screen.getByRole('combobox') as HTMLSelectElement).value).toBe('')
  })

  it('hides the selector but still allows creating an environment when there are none', () => {
    const h = renderPicker({ environments: [], activeEnv: null })
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
    fireEvent.click(screen.getByTitle('Create environment'))
    expect(h.onEditEnv).toHaveBeenCalled()
  })

  it('names the active environment on the edit button', () => {
    const h = renderPicker()
    fireEvent.click(screen.getByTitle('Edit environment: local'))
    expect(h.onEditEnv).toHaveBeenCalledTimes(1)
  })

  it('draws nothing where no workspace gives it a choice', () => {
    const { container } = render(<EnvPicker />)
    expect(container).toBeEmptyDOMElement()
  })
})
