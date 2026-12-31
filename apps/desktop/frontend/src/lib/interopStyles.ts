import { cn } from '@/lib/utils'
import { buttonCls, inputCls } from '@/lib/styles'

// The looks the screens of Agent Interoperability share.
export const fieldCls = cn(inputCls, 'px-2.5 py-1.5')
export const smallButtonCls = cn(buttonCls, 'px-2.5 py-1.5')
export const cardCls = 'rounded bg-[var(--color-section)] px-4 py-3 flex flex-col gap-3'
export const mutedCls = 'text-[var(--color-muted-foreground)]'
