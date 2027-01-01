import { useState } from 'react'
import { A2aCheck } from './A2aCheck'
import { EndpointCheck } from './EndpointCheck'
import { DiscoveryPage } from './DiscoveryPage'
import type { Again, Found } from './DiscoveryPage'
import { AgentReadinessTab } from './AgentReadinessTab'
import type { AgentReadinessRequest } from './AgentReadinessTab'
import { GrpcCheck } from './GrpcCheck'
import { McpCheck } from './McpCheck'
import { OverviewCheck } from './OverviewCheck'
import type { OpenWith } from './OverviewCheck'
import type { InteropPart } from './InteroperabilitySidebarPanel'
import type { InteropReport, OverviewReport } from '@/lib/bridge'
import { SchemaPage } from './SchemaPage'
import { SecurityPage } from './SecurityPage'
import { LifecyclePage } from './LifecyclePage'
import { InvocationPage } from './InvocationPage'
import { PageHeader } from './PageHeader'
import { cn } from '@/lib/utils'
import { badgeCls } from '@/lib/styles'

// from the most to the least common
const SCREENS = [['rest', 'REST'], ['mcp', 'MCP'], ['ws', 'WebSocket'], ['grpc', 'gRPC'], ['a2a', 'A2A']] as const
type ScreenId = (typeof SCREENS)[number][0]

const NAMES: (keyof Found)[] = ['REST', 'MCP', 'WebSocket', 'gRPC', 'A2A']
// a refusal, or a card that names nothing we speak, still says something about the agent
const reportOf = (report: OverviewReport, name: string) =>
  report.checks.find(c => c.name === name && c.result !== 'not-found')?.report

// the pages that show what the last checks found
const PAGES = [['discovery', 'What an agent claims, and whether it holds', DiscoveryPage], ['schema', 'Whether data can be exchanged with an agent', SchemaPage], ['security', 'Who gets in, and how', SecurityPage], ['lifecycle', 'Sessions, tasks and broken messages', LifecyclePage]] as const

type Props = { part: InteropPart; onPart?: (part: InteropPart) => void; workspacePath?: string; request?: AgentReadinessRequest | null }

// Agent Interoperability: everything at once (Overview), what an agent speaks (Protocols), what it claims (Discovery &
// Capability), and what its OpenAPI schema says about offering it to agents (Agent readiness). The sidebar picks the screen; both stay mounted, so
// switching keeps what was typed.
export function InteroperabilityTab({ part, onPart, workspacePath, request }: Props) {
  // what Overview handed to a screen; a new object each time, so that asking again fills it again
  const [start, setStart] = useState<{ rest?: OpenWith; ws?: OpenWith; grpc?: OpenWith; mcp?: OpenWith; a2a?: OpenWith; readiness?: AgentReadinessRequest }>({})
  const [found, setFound] = useState<Found>({})
  // how to run again what found it; Overview's one check stands for both protocols
  const [agains, setAgains] = useState<Partial<Record<keyof Found | 'overview', Again>>>({})
  const [running, setRunning] = useState<Again[]>([])
  const [againError, setAgainError] = useState('')
  const [called, setCalled] = useState<InteropReport>()
  // Overview checks everything, so its answer replaces all that was known
  function overviewFound(report: OverviewReport, again: Again) {
    const of = (name: string) => reportOf(report, name)
    setFound(Object.fromEntries(NAMES.map(name => [name, of(name)])))
    setAgains({ overview: again })
    setAgainError('')
  }
  function protocolFound(id: ScreenId, report: InteropReport, again?: Again) {
    // only these say what an agent offers or what data it exchanges
    const name = ({ rest: 'REST', mcp: 'MCP', ws: 'WebSocket', grpc: 'gRPC', a2a: 'A2A' } as const)[id as 'rest' | 'mcp' | 'ws' | 'grpc' | 'a2a']
    if (!name) return
    setFound(prev => ({ ...prev, [name]: report }))
    setAgains(prev => ({ ...prev, [name]: again }))
    setAgainError('')
  }
  function screen(id: ScreenId) {
    const props = { start: start[id], onReport: (r: InteropReport, again?: Again) => protocolFound(id, r, again) }
    switch (id) {
      case 'mcp': return <McpCheck {...props} />
      case 'a2a': return <A2aCheck {...props} />
      case 'grpc': return <GrpcCheck {...props} />
      default: return <EndpointCheck kind={id} {...props} />
    }
  }
  async function runAgain() {
    // a protocol checked on its own since Overview ran has its own way; Overview covers the others
    const own = NAMES.flatMap(name => (found[name] && agains[name] ? [{ name, again: agains[name] as Again }] : []))
    const overview = agains.overview && NAMES.some(name => found[name] && !agains[name]) ? agains.overview : undefined
    setRunning([...(overview ? [overview] : []), ...own.map(o => o.again)])
    setAgainError('')
    try {
      if (overview) {
        const out = await overview.run()
        if (out.error) setAgainError(out.error)
        else if (out.report) {
          const report = out.report as OverviewReport
          const of = (name: string) => reportOf(report, name)
          setFound(prev => Object.fromEntries(NAMES.map(name => [name, agains[name] ? prev[name] : of(name)])))
        }
      }
      for (const { name, again } of own) {
        const out = await again.run()
        if (out.error) setAgainError(out.error)
        else if (out.report) setFound(prev => ({ ...prev, [name]: out.report as InteropReport }))
      }
    } catch (e) {
      setAgainError(String(e))
    } finally {
      setRunning([])
    }
  }
  function open(to: InteropPart, with_: OpenWith) {
    if (to === 'readiness') {
      // only chosen, not read: the screen reads when its button is pressed
      setStart(prev => ({ ...prev, readiness: { id: (prev.readiness?.id ?? 0) + 1, specPath: with_.spec, select: true } }))
    } else if (to !== 'overview' && to !== 'discovery' && to !== 'schema' && to !== 'security' && to !== 'invocation' && to !== 'lifecycle') {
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
        <div className="relative flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs"><OverviewCheck calls={called} onReport={overviewFound} onOpen={open} workspacePath={workspacePath} /></div>
      </div>

      {SCREENS.map(([id, name]) => (
        <div key={id} className={cn('flex-1 min-h-0 flex-col', part === id ? 'flex' : 'hidden')}>
          <div className="shrink-0 px-8 pt-6 pb-2">
            <PageHeader purpose="Protocols" title={<>Check how an agent speaks {name} <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
          </div>
          <div className="relative flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs">{screen(id)}</div>
        </div>
      ))}

      {PAGES.map(([id, title, Page]) => (
        <div key={id} className={cn('flex-1 min-h-0 flex-col', part === id ? 'flex' : 'hidden')}>
          <div className="shrink-0 px-8 pt-6 pb-2">
            <PageHeader purpose="Agent Interoperability" title={<>{title} <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
          </div>
          <div className="relative flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs">
            <Page
              found={found} running={running.length > 0} error={againError}
              onOverview={() => onPart?.('overview')} onAgain={() => void runAgain()}
              onCancel={() => running.forEach(again => void again.cancel())}
              onClear={() => { setFound({}); setAgains({}); setAgainError('') }}
            />
          </div>
        </div>
      ))}

      <div className={cn('flex-1 min-h-0 flex-col', part === 'invocation' ? 'flex' : 'hidden')}>
        <div className="shrink-0 px-8 pt-6 pb-2">
          <PageHeader purpose="Agent Interoperability" title={<>Whether calls work <span className={badgeCls('neutral') + ' align-middle tracking-normal'}>experimental</span></>} />
        </div>
        <div className="relative flex-1 min-h-0 overflow-y-auto px-8 py-4 text-xs">
          <InvocationPage active={part === 'invocation'} onOverview={() => onPart?.('overview')} onResult={setCalled} />
        </div>
      </div>

      <div className={cn('flex-1 min-h-0 flex-col', part === 'readiness' ? 'flex' : 'hidden')}>
        <AgentReadinessTab workspacePath={workspacePath} request={start.readiness ?? request} />
      </div>
    </div>
  )
}
