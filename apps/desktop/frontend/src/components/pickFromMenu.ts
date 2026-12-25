import { fireEvent, screen } from '@testing-library/react'

// Opens a side panel's "…" menu and chooses one item.
export function pickFromMenu(name: string) {
  fireEvent.click(screen.getByRole('button', { name: 'More actions' }))
  fireEvent.click(screen.getByRole('menuitem', { name }))
}
