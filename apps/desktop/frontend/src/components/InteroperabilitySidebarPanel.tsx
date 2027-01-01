import { cn } from '@/lib/utils'
import { panelTitleCls, panelHeadingCls } from '@/lib/styles'

export type InteropPart = 'overview' | 'rest' | 'mcp' | 'ws' | 'grpc' | 'a2a' | 'discovery' | 'schema' | 'security' | 'invocation' | 'lifecycle' | 'readiness'

type Props = {
  selected: InteropPart
  // Selects the screen and shows the page.
  onSelect: (part: InteropPart) => void
}

// The screens of Agent Interoperability: the overview, one for each protocol, and Agent readiness.
export function InteroperabilitySidebarPanel({ selected, onSelect }: Props) {
  const entry = (part: InteropPart, name: string, goal: string, indent: string, oneLine = false) => (
    <button
      type="button"
      aria-pressed={selected === part}
      onClick={() => onSelect(part)}
      className={cn(
        'w-full text-left py-1.5 pr-3 border-b border-l-2 border-b-[var(--color-border)] hover:bg-[var(--color-muted)]', indent,
        oneLine && 'flex flex-wrap items-baseline gap-x-2',
        selected === part ? 'bg-[var(--color-muted)] border-l-[var(--color-accent)]' : 'border-l-transparent',
      )}
    >
      <span className="block text-sm font-semibold text-[var(--color-foreground)]">{name}</span>
      <span className="block text-caption text-[var(--color-muted-foreground)]">{goal}</span>
    </button>
  )
  return (
    <div data-testid="sidebar-interop" className="flex flex-col flex-1 overflow-auto text-xs">
      <h3 className={panelTitleCls}>Agent Interoperability</h3>
      {entry('overview', 'Overview', 'Run every check on one agent', 'pl-3')}
      <section aria-label="Protocols">
        <h4 className={panelHeadingCls}>Protocols</h4>
        {entry('rest', 'REST', 'An endpoint over HTTP', 'pl-6', true)}
        {entry('mcp', 'MCP', 'A server and its tools', 'pl-6', true)}
        {entry('ws', 'WebSocket', 'A connection', 'pl-6', true)}
        {entry('grpc', 'gRPC', 'A running server', 'pl-6', true)}
        {entry('a2a', 'A2A', 'An agent and its card', 'pl-6', true)}
      </section>
      <section aria-label="Results">
        <h4 className={panelHeadingCls}>Results</h4>
        {entry('discovery', 'Discovery & Capability', 'What an agent claims, and whether it holds', 'pl-6')}
        {entry('schema', 'Schema & Data', 'Whether data can be exchanged', 'pl-6')}
        {entry('security', 'Identity & Security', 'Who gets in, and how', 'pl-6')}
        {entry('lifecycle', 'Lifecycle & Resilience', 'Sessions, tasks and broken messages', 'pl-6')}
      </section>
      <div className="mt-3 border-t border-[var(--color-border)]">
        {entry('invocation', 'Invocation & Execution', 'Whether calls work', 'pl-3')}
        {entry('readiness', 'Agent readiness', 'Check an OpenAPI spec; nothing is sent to the API', 'pl-3')}
      </div>
    </div>
  )
}
