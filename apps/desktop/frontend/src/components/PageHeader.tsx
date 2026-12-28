import type { ReactNode } from 'react'
import { pageTitleCls, sectionCaptionCls } from '@/lib/styles'

// The top of a main page: a large headline that says what is done here, starting with a verb.
export function PageHeader({ title, purpose }: { title: ReactNode; purpose?: string }) {
  if (!purpose) return <h1 className={pageTitleCls}>{title}</h1>
  return (
    <div>
      <p className={sectionCaptionCls}>{purpose}</p>
      <h1 className={pageTitleCls}>{title}</h1>
    </div>
  )
}
