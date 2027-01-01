import { LastChecks } from './DiscoveryPage'
import type { Found, LastProps } from './DiscoveryPage'
import { Findings } from './SecurityPage'
import { mutedCls } from '@/lib/interopStyles'

const PROTOCOLS: (keyof Found)[] = ['MCP', 'WebSocket', 'gRPC', 'A2A']
const STEPS = ['Lifecycle', 'Ping', 'Close']

// Whether an agent still behaves when a conversation is more than one request and one reply.
export function LifecyclePage(props: LastProps) {
  return (
    <LastChecks {...props} protocols={PROTOCOLS} empty="Nothing to show yet. Run a check on an agent that speaks MCP, WebSocket, gRPC or A2A, and how it handles sessions, tasks and broken messages appears here.">
      {reports => (
        <>
          <p className={mutedCls}>Whether the agent really stops working on a cancelled request cannot be seen from outside. Sending one of your calls twice, and cancelling a task, are set on the call in Invocation &amp; Execution.</p>
          {reports.map(r => <Findings key={r.protocol} label={`${r.protocol} lifecycle`} protocol={r.protocol} steps={r.report.steps.filter(s => STEPS.includes(s.name))} />)}
        </>
      )}
    </LastChecks>
  )
}
