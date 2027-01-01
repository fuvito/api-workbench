import { cn } from '@/lib/utils'
import { buttonCls, inputCls } from '@/lib/styles'

// The looks the screens of Agent Interoperability share.
export const fieldCls = cn(inputCls, 'px-2.5 py-1.5')
export const smallButtonCls = cn(buttonCls, 'px-2.5 py-1.5')
export const cardCls = 'rounded bg-[var(--color-section)] px-4 py-3 flex flex-col gap-3'
export const mutedCls = 'text-[var(--color-muted-foreground)]'

// Arguments as --arg name=value: unlike JSON, they are typed the same in every shell.
export const argFlags = (json: string) => Object.entries(JSON.parse(json) as Record<string, unknown>).map(([name, value]) => ` --arg ${name}=${String(value)}`).join('')

// A token as a header's value.
export const bearer = (token: string) => (/^bearer /i.test(token.trim()) ? token.trim() : `Bearer ${token.trim()}`)

// The headers to send: a typed token stands in for an Authorization header.
export const withToken = <H extends { name: string; value: string }>(headers: H[], token: string, name = 'Authorization') =>
  token.trim() ? [{ name, value: bearer(token) }, ...headers.filter(h => h.name.trim().toLowerCase() !== 'authorization')] : headers
