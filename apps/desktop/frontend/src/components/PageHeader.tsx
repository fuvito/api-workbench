import type { ReactNode } from 'react'
import { pageTitleCls } from '@/lib/styles'

// The top of a main page: a large headline that says what can be done here, and a grey sentence under it.
export function PageHeader({ title, children }: { title: ReactNode; children: ReactNode }) {
  return (
    <>
      <h1 className={pageTitleCls}>{title}</h1>
      <p className="mt-1 text-sm text-[var(--color-muted-foreground)] [@media(max-height:700px)]:hidden">{children}</p>
    </>
  )
}
