import { createContext, useContext } from 'react'
import type { SpecView } from '@/lib/bridge'

export type SpecPanelApi = {
  /** Shows what `load` returns; `overDialog` keeps the panel above an open dialog */
  show: (load: () => Promise<SpecView>, options?: { overDialog?: boolean }) => void
  close: () => void
}

// null where there is no panel (a component on its own): the links are then left out
export const SpecPanelContext = createContext<SpecPanelApi | null>(null)

export const useSpecPanel = () => useContext(SpecPanelContext)
