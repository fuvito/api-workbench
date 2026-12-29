import { createContext, useContext } from 'react'
import type { SpecView } from '@/lib/bridge'

/** What the "How to fix" view says about one finding. */
export type Advice = { check: string; title: string; what: string; evidence?: string; why: string; fix: string; line?: number; heuristic?: boolean; callers?: string }

export type SpecPanelApi = {
  /** Shows what `load` returns; `overDialog` keeps the panel above an open dialog, `about` repeats
   *  the message the reader came from, `advice` lets the reader turn to how to fix it */
  show: (load: () => Promise<SpecView>, options?: { overDialog?: boolean; about?: string; advice?: Advice }) => void
  /** Says how to fix a finding, in the same panel; `load` is its place in the spec, when it has one */
  advise: (advice: Advice, load?: () => Promise<SpecView>) => void
  close: () => void
}

// null where there is no panel (a component on its own): the links are then left out
export const SpecPanelContext = createContext<SpecPanelApi | null>(null)

export const useSpecPanel = () => useContext(SpecPanelContext)
