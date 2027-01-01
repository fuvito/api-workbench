import type { InteropStep } from '@/lib/bridge'

// These carry a check ID and are good news: the caller without a credential was refused.
const GOOD = ['CS-REST-008', 'CS-WS-008']

// A step that passed with a finding says something worth knowing, which is not that all is well.
export const isNote = (s: Pick<InteropStep, 'status' | 'checkId'>) => s.status === 'passed' && !!s.checkId && !GOOD.includes(s.checkId)

export const NOTE = { word: 'Note', color: 'text-[var(--color-foreground)]' }
