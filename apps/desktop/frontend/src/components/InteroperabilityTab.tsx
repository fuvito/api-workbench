import { AgentReadinessTab } from './AgentReadinessTab'
import type { AgentReadinessRequest } from './AgentReadinessTab'
import { GrpcCheck } from './GrpcCheck'
import { McpCheck } from './McpCheck'
import type { InteropPart } from './InteroperabilitySidebarPanel'
import { PageHeader } from './PageHeader'
import { cn } from '@/lib/utils'
import { badgeCls } from '@/lib/styles'

type Props = { part: InteropPart; workspacePath?: string; request?: AgentReadinessRequest | null }

// Agent Interoperability: what an agent speaks (Protocols), and what its OpenAPI schema says about
// offering it to agents (Agent readiness). The sidebar picks the screen; both stay mounted, so
// switching keeps what was typed.
export function InteroperabilityTab({ part, workspacePath, request }: Props) {
  return (
    <div data-testid="interoperability-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      {([['grpc', 'gRPC', GrpcCheck], ['mcp', 'MCP', McpCheck]] as const).map(([id, name, Screen]) => (
        <div key={id} className={cn('flex-1 min-h-0 flex-col', part === id ? 'flex' : 'hidden')}>
          <div className="shrink-0 px-8 pt-6 pb-2">
            <PageHeader purpose="Protocols" title={<>Check how an agent speaks {name} <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
          </div>
          <div className="flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs"><Screen /></div>
        </div>
      ))}

      <div className={cn('flex-1 min-h-0 flex-col', part === 'readiness' ? 'flex' : 'hidden')}>
        <AgentReadinessTab workspacePath={workspacePath} request={request} />
      </div>
    </div>
  )
}
