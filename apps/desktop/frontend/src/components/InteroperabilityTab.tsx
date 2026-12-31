import { useState } from 'react'
import { AgentReadinessTab } from './AgentReadinessTab'
import type { AgentReadinessRequest } from './AgentReadinessTab'
import { GrpcCheck } from './GrpcCheck'
import { PageHeader } from './PageHeader'
import { cn } from '@/lib/utils'
import { badgeCls, panelTabCls } from '@/lib/styles'

const PARTS = [
  { id: 'protocols', label: 'Protocols' },
  { id: 'readiness', label: 'Agent readiness' },
] as const

type Props = { workspacePath?: string; request?: AgentReadinessRequest | null }

// Agent Interoperability: what an agent speaks (Protocols), and what its OpenAPI schema says about
// offering it to agents (Agent readiness). Both stay mounted, so switching keeps what was typed.
export function InteroperabilityTab({ workspacePath, request }: Props) {
  const [part, setPart] = useState<typeof PARTS[number]['id']>('protocols')
  return (
    <div data-testid="interoperability-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div role="tablist" aria-label="Agent Interoperability" className="shrink-0 flex px-5 border-b border-[var(--color-border)]">
        {PARTS.map(p => (
          <button key={p.id} type="button" role="tab" id={`interop-tab-${p.id}`} aria-selected={part === p.id} aria-controls={`interop-${p.id}`} className={panelTabCls(part === p.id)} onClick={() => setPart(p.id)}>{p.label}</button>
        ))}
      </div>

      <div role="tabpanel" id="interop-protocols" aria-labelledby="interop-tab-protocols" className={cn('flex-1 min-h-0 flex-col', part === 'protocols' ? 'flex' : 'hidden')}>
        <div className="shrink-0 px-8 pt-6 pb-2">
          <PageHeader purpose="Agent Interoperability" title={<>Check how an agent speaks <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
          {/* one protocol so far: the others get their place here */}
          <p className="mt-1 text-xs text-[var(--color-muted-foreground)]">Protocol: <strong className="text-[var(--color-foreground)]">gRPC</strong></p>
        </div>
        <div className="flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs">
          <GrpcCheck />
        </div>
      </div>

      <div role="tabpanel" id="interop-readiness" aria-labelledby="interop-tab-readiness" className={cn('flex-1 min-h-0 flex-col', part === 'readiness' ? 'flex' : 'hidden')}>
        <AgentReadinessTab workspacePath={workspacePath} request={request} />
      </div>
    </div>
  )
}
