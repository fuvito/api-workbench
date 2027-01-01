import { LastChecks } from './DiscoveryPage'
import type { Found, LastProps } from './DiscoveryPage'
import type { InteropReport, InteropStep } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { cardCls, mutedCls } from '@/lib/interopStyles'
import { isNote, NOTE } from '@/lib/interopSteps'

const PROTOCOLS: (keyof Found)[] = ['REST', 'MCP', 'WebSocket', 'gRPC', 'A2A']
const STEPS = ['TLS', 'Access', 'Identity', 'Origin']

// Whether another agent can prove who it is, and whether everyone else is kept out.
export function SecurityPage(props: LastProps) {
  return (
    <LastChecks {...props} protocols={PROTOCOLS} empty="Nothing to show yet. Run a check on an agent, and who it lets in appears here.">
      {reports => (
        <>
          <p className={mutedCls}>This is not a security scan. Signatures of tokens and agent cards are not verified, and what one identity may do compared with another is not tried.</p>
          {reports.map(r => <Identity key={r.protocol} protocol={r.protocol} report={r.report} />)}
        </>
      )}
    </LastChecks>
  )
}

const WORDS: Record<InteropStep['status'], [string, string]> = {
  passed: ['Passed', 'text-emerald-400'],
  failed: ['Failed', 'text-red-400'],
  warning: ['Warning', 'text-amber-400'],
  'not-checked': ['Not checked', mutedCls],
  'not-applicable': ['Not applicable', mutedCls],
}

function Identity({ protocol, report }: { protocol: string; report: InteropReport }) {
  return <Findings label={`${protocol} identity`} protocol={protocol} steps={report.steps.filter(s => STEPS.includes(s.name))} />
}

// The steps of one protocol that a page is about.
export function Findings({ label, protocol, steps }: { label: string; protocol: string; steps: InteropStep[] }) {
  return (
    <section aria-label={label} className={cardCls}>
      <h3 className="font-semibold">{protocol}</h3>
      {steps.length === 0 ? <p className={mutedCls}>The check stopped before this could be looked at.</p> : (
        <table className="text-left">
          <thead><tr>{['What', 'Result', 'Found'].map(h => <th key={h} scope="col" className="pr-6 py-0.5 font-semibold">{h}</th>)}</tr></thead>
          <tbody>
            {steps.map((s, i) => (
              <tr key={i} className="border-t border-[var(--color-border)] align-top">
                <th scope="row" className="pr-6 py-1 font-normal whitespace-nowrap">{s.name === 'TLS' ? 'Encryption' : s.name}</th>
                <td className={cn('pr-6 py-1 whitespace-nowrap', isNote(s) ? NOTE.color : WORDS[s.status][1])}>{isNote(s) ? NOTE.word : WORDS[s.status][0]}</td>
                <td className="py-1 break-words">
                  {s.detail} {s.checkId && <span className={cn('font-mono', mutedCls)}>{s.checkId}</span>}
                  {s.fix && (s.status === 'failed' || s.status === 'warning') && <p className={mutedCls}>Fix: {s.fix}</p>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}
