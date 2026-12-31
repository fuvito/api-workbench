import { useState } from 'react'
import { A2aCheck } from './A2aCheck'
import { DiscoveryPage } from './DiscoveryPage'
import type { Found } from './DiscoveryPage'
import { AgentReadinessTab } from './AgentReadinessTab'
import type { AgentReadinessRequest } from './AgentReadinessTab'
import { GrpcCheck } from './GrpcCheck'
import { McpCheck } from './McpCheck'
import { OverviewCheck } from './OverviewCheck'
import type { OpenWith } from './OverviewCheck'
import type { InteropPart } from './InteroperabilitySidebarPanel'
import type { InteropReport, OverviewReport } from '@/lib/bridge'
import { PageHeader } from './PageHeader'
import { cn } from '@/lib/utils'
import { badgeCls } from '@/lib/styles'

type Props = { part: InteropPart; onPart?: (part: InteropPart) => void; workspacePath?: string; request?: AgentReadinessRequest | null }

// Agent Interoperability: everything at once (Overview), what an agent speaks (Protocols), what it claims (Discovery &
// Capability), and what its OpenAPI schema says about offering it to agents (Agent readiness). The sidebar picks the screen; both stay mounted, so
// switching keeps what was typed.
export function InteroperabilityTab({ part, onPart, workspacePath, request }: Props) {
  // what Overview handed to a screen; a new object each time, so that asking again fills it again
  const [start, setStart] = useState<{ grpc?: OpenWith; mcp?: OpenWith; a2a?: OpenWith; readiness?: AgentReadinessRequest }>({})
  const [found, setFound] = useState<Found>({})
  // Overview checks everything, so its answer replaces all that was known
  function overviewFound(report: OverviewReport) {
    const of = (name: string) => report.checks.find(c => c.name === name && c.result === 'answers')?.report
    setFound({ MCP: of('MCP'), A2A: of('A2A') })
  }
  function protocolFound(id: 'grpc' | 'mcp' | 'a2a', report: InteropReport) {
    if (id !== 'grpc') setFound(prev => ({ ...prev, [id === 'mcp' ? 'MCP' : 'A2A']: report }))
  }
  function open(to: InteropPart, with_: OpenWith) {
    if (to === 'readiness') {
      // only chosen, not read: the screen reads when its button is pressed
      setStart(prev => ({ ...prev, readiness: { id: (prev.readiness?.id ?? 0) + 1, specPath: with_.spec, select: true } }))
    } else if (to !== 'overview' && to !== 'discovery') {
      setStart(prev => ({ ...prev, [to]: with_ }))
    }
    onPart?.(to)
  }
  return (
    <div data-testid="interoperability-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className={cn('flex-1 min-h-0 flex-col', part === 'overview' ? 'flex' : 'hidden')}>
        <div className="shrink-0 px-8 pt-6 pb-2">
          <PageHeader purpose="Agent Interoperability" title={<>Run every check on one agent <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
        </div>
        <div className="flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs"><OverviewCheck onReport={overviewFound} onOpen={open} workspacePath={workspacePath} /></div>
      </div>

      {([['grpc', 'gRPC', GrpcCheck], ['mcp', 'MCP', McpCheck], ['a2a', 'A2A', A2aCheck]] as const).map(([id, name, Screen]) => (
        <div key={id} className={cn('flex-1 min-h-0 flex-col', part === id ? 'flex' : 'hidden')}>
          <div className="shrink-0 px-8 pt-6 pb-2">
            <PageHeader purpose="Protocols" title={<>Check how an agent speaks {name} <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
          </div>
          <div className="flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs"><Screen start={start[id]} onReport={(r: InteropReport) => protocolFound(id, r)} /></div>
        </div>
      ))}

      <div className={cn('flex-1 min-h-0 flex-col', part === 'discovery' ? 'flex' : 'hidden')}>
        <div className="shrink-0 px-8 pt-6 pb-2">
          <PageHeader purpose="Agent Interoperability" title={<>What an agent claims, and whether it holds <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
        </div>
        <div className="flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs"><DiscoveryPage found={found} onOverview={() => onPart?.('overview')} /></div>
      </div>

      <div className={cn('flex-1 min-h-0 flex-col', part === 'readiness' ? 'flex' : 'hidden')}>
        <AgentReadinessTab workspacePath={workspacePath} request={start.readiness ?? request} />
      </div>
    </div>
  )
}
