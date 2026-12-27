import type { ReactNode } from 'react'
import { pageTitleCls } from '@/lib/styles'

// The top of a main page: a large headline that says what is done here, starting with a verb.
export function PageHeader({ title }: { title: ReactNode }) {
  return <h1 className={pageTitleCls}>{title}</h1>
}
