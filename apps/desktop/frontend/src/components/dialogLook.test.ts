import { describe, it, expect } from 'vitest'

const sources = Object.entries(
  import.meta.glob('./*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>,
).filter(([file]) => !file.endsWith('.test.tsx'))

// One look for one kind of element, so a dialog is never mistaken for a menu or a card.
//   dialog: 60% black backdrop without blur, the section surface, a large radius, the largest shadow
//   menu:   the card surface with an edge, a large radius, a smaller shadow
describe('dialogs', () => {
  const backdrops = sources.flatMap(([file, text]) => text.split('\n').filter(l => l.includes('fixed inset-0')).map(line => ({ file, line })))

  it('finds the dialogs', () => {
    expect(backdrops.length).toBeGreaterThan(10)
  })

  it('share one backdrop: 60% black, no blur', () => {
    const bad = backdrops.filter(({ line }) => line.includes('bg-black') && (!line.includes('bg-black/60') || line.includes('backdrop-blur')))
    expect(bad.map(b => b.file)).toEqual([])
  })

  it('share one panel: a file with a dialog uses no extra-large radius', () => {
    const files = [...new Set(backdrops.map(b => b.file))]
    const bad = sources.filter(([file, text]) => files.includes(file) && text.includes('rounded-xl')).map(([file]) => file)
    expect(bad).toEqual([])
  })
})

describe('menus', () => {
  it('share one look: card surface, an edge, a large radius, the smaller shadow', () => {
    const menus = sources.flatMap(([file, text]) => text.split('\n').filter(l => l.includes('shadow-xl')).map(line => ({ file, line })))
    expect(menus.length).toBeGreaterThan(4)
    const bad = menus.filter(({ line }) => !line.includes('bg-[var(--color-card)]') || !line.includes('border') || !line.includes('rounded-lg'))
    expect(bad.map(b => `${b.file}: ${b.line.trim().slice(0, 70)}`)).toEqual([])
  })
})
