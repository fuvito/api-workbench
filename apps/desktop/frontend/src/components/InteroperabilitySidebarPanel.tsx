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
  const entry = (part: InteropPart, name: string, goal: string, indent: string) => (
    <button
      type="button"
      aria-pressed={selected === part}
      onClick={() => onSelect(part)}
      className={cn(
        'w-full text-left py-2 pr-3 border-b border-l-2 border-b-[var(--color-border)] hover:bg-[var(--color-muted)]', indent,
        selected === part ? 'bg-[var(--color-muted)] border-l-[var(--color-accent)]' : 'border-l-transparent',
      )}
    >
      <span className="block text-sm font-semibold text-[var(--color-foreground)]">{name}</span>
      <span className="block text-caption text-[var(--color-muted-foreground)] mt-0.5">{goal}</span>
    </button>
  )
  return (
    <div data-testid="sidebar-interop" className="flex flex-col flex-1 overflow-auto text-xs">
      <h3 className={panelTitleCls}>Agent Interoperability</h3>
      {entry('overview', 'Overview', 'Run every check on one agent', 'pl-3')}
      <section aria-label="Protocols">
        <h4 className={panelHeadingCls}>Protocols</h4>
        {entry('rest', 'REST', 'Check an endpoint over HTTP', 'pl-6')}
        {entry('mcp', 'MCP', 'Check a server and its tools', 'pl-6')}
        {entry('ws', 'WebSocket', 'Check a connection', 'pl-6')}
        {entry('grpc', 'gRPC', 'Check a running server', 'pl-6')}
        {entry('a2a', 'A2A', 'Check an agent and its card', 'pl-6')}
      </section>
      <div className="mt-3 border-t border-[var(--color-border)]">
        {entry('discovery', 'Discovery & Capability', 'What an agent claims, and whether it holds', 'pl-3')}
        {entry('schema', 'Schema & Data', 'Whether data can be exchanged', 'pl-3')}
        {entry('security', 'Identity & Security', 'Who gets in, and how', 'pl-3')}
        {entry('invocation', 'Invocation & Execution', 'Whether calls work', 'pl-3')}
        {entry('lifecycle', 'Lifecycle & Resilience', 'Sessions, tasks and broken messages', 'pl-3')}
        {entry('readiness', 'Agent readiness', 'Check an OpenAPI spec; nothing is sent to the API', 'pl-3')}
      </div>
    </div>
  )
}
