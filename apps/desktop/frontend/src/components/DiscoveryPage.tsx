import type { ReactNode } from 'react'
import type { InteropClaim, InteropReport } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { cardCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'

/** The check that found something, to run it once more; it never calls a tool or sends a message */
export type Again = { run: () => Promise<{ report?: unknown; error?: string }>; cancel: () => Promise<void> }

/** The last report of each protocol that says what an agent offers */
export type Found = { REST?: InteropReport; MCP?: InteropReport; WebSocket?: InteropReport; gRPC?: InteropReport; A2A?: InteropReport }

const NAMES: Record<string, string> = {
  tools: 'Tools', resources: 'Resources', prompts: 'Prompts',
  streaming: 'Streaming', pushNotifications: 'Push notifications', extendedAgentCard: 'Extended card',
}

// the steps that say what another agent is missing to use this one
const DETAIL_STEPS = ['Claims', 'Tool definitions', 'Tool arguments', 'Skills', 'Skill details', 'Card contents']

function answer(c: InteropClaim): { word: string; color: string } {
  if (c.answers === 'not-checked') return { word: 'Not checked', color: mutedCls }
  if (c.answers === 'yes') return c.claimed ? { word: 'Yes', color: 'text-emerald-400' } : { word: 'Yes, though not declared', color: 'text-amber-400' }
  return c.claimed ? { word: 'No: the claim is false', color: 'text-red-400' } : { word: 'No', color: mutedCls }
}

// What an agent claims and whether it holds. It only shows what the last checks found.
export type LastProps = {
  found: Found
  running: boolean
  error: string
  onOverview: () => void
  onAgain: () => void
  onCancel: () => void
  onClear: () => void
}

// a tool call, a method call or a message that was made to get this report
const sent = (report: InteropReport) => report.steps.some(s => ['Call', 'Send', 'Calls'].includes(s.name) && s.status !== 'not-checked')

// What the pages that only show results have in common: what to do when there is nothing, and the
// way to run the checks again.
export function LastChecks({ protocols, empty, found, running, error, onOverview, onAgain, onCancel, onClear, children }: LastProps & {
  protocols: (keyof Found)[]
  empty: string
  children: (reports: { protocol: keyof Found; report: InteropReport }[]) => ReactNode
}) {
  const reports = protocols.flatMap(protocol => (found[protocol] ? [{ protocol, report: found[protocol] as InteropReport }] : []))
  if (reports.length === 0) {
    return (
      <div className={cn(cardCls, 'max-w-2xl')}>
        <p>{empty}</p>
        <button type="button" className={cn(smallButtonCls, 'w-fit')} onClick={onOverview}>Go to Overview</button>
      </div>
    )
  }
  return (
    <div className="flex flex-col gap-4">
      <p className={mutedCls}>
        {reports.some(r => sent(r.report))
          ? 'From your last checks. They include a call or a message you sent; this page sends nothing itself.'
          : 'From your last checks. No tool was run and no message was sent to find this out.'}
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <button type="button" className={smallButtonCls} disabled={running} onClick={onAgain}>{running ? 'Running…' : 'Run again'}</button>
        {running
          ? <button type="button" className={smallButtonCls} onClick={onCancel}>Cancel</button>
          : <button type="button" className={smallButtonCls} onClick={onClear}>Clear</button>}
      </div>
      {error && <p role="alert" className="text-red-400">{error}</p>}
      <ul aria-label="Checked agents">
        {reports.map(r => <li key={r.protocol}><span className="font-semibold">{r.protocol}</span> <span className="font-mono break-all">{r.report.target}</span></li>)}
      </ul>
      {children(reports)}
    </div>
  )
}

// What an agent claims and whether it holds. It only shows what the last checks found.
export function DiscoveryPage(props: LastProps) {
  return (
    <LastChecks {...props} protocols={['MCP', 'A2A']} empty="Nothing to show yet. Run a check on an agent that speaks MCP or A2A, and what it claims appears here.">
      {reports => <Claims reports={reports} />}
    </LastChecks>
  )
}

function Claims({ reports }: { reports: { protocol: string; report: InteropReport }[] }) {
  const claims = reports.flatMap(r => (r.report.claims ?? []).map(claim => ({ ...r, claim })))
  return (
    <>
      <div className={cn(cardCls, 'overflow-x-auto')}>
        <table aria-label="Capabilities" className="w-full max-w-2xl text-left">
          <thead>
            <tr>{['Capability', 'Protocol', 'Claimed', 'Actually answers'].map(h => <th key={h} scope="col" className="py-1 pr-4 font-semibold">{h}</th>)}</tr>
          </thead>
          <tbody>
            {claims.map(({ protocol, claim }) => (
              <tr key={protocol + claim.capability} className="border-t border-[var(--color-border)]">
                <th scope="row" className="py-1.5 pr-4 font-normal">{NAMES[claim.capability] ?? claim.capability}</th>
                <td className="py-1.5 pr-4">{protocol}</td>
                <td className="py-1.5 pr-4">{claim.claimed ? 'Yes' : 'No'}</td>
                <td className={cn('py-1.5 pr-4', answer(claim).color)}>{answer(claim).word}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {claims.length === 0 && <p className={mutedCls}>No claim could be read: the check did not get far enough.</p>}
      </div>
      {reports.map(({ protocol, report }) => {
        const tools = report.offer?.tools ?? []
        const skills = report.offer?.skills ?? []
        const missing = report.steps.filter(s => s.checkId && DETAIL_STEPS.includes(s.name))
        return (
          <section key={protocol} aria-label={`${protocol} details`} className={cardCls}>
            <h3 className="font-semibold">{protocol}: what another agent can use</h3>
            {tools.length + skills.length === 0 && <p className={mutedCls}>No tool or skill is listed.</p>}
            <ul className="flex flex-col gap-1">
              {tools.map(t => <li key={t.name}><span className="font-mono">{t.name}</span> <span className={mutedCls}>{t.description}</span></li>)}
              {skills.map(s => <li key={s}>{s}</li>)}
            </ul>
            {missing.length > 0 && (
              <>
                <h4 className="font-semibold">What is missing</h4>
                <ul aria-label={`${protocol} missing`} className="flex flex-col gap-1">
                  {missing.map((s, i) => (
                    <li key={i}>
                      <span className="break-words">{s.name}: {s.detail}</span> <span className={cn('font-mono', mutedCls)}>{s.checkId}</span>
                      {s.fix && <p className={mutedCls}>Fix: {s.fix}</p>}
                    </li>
                  ))}
                </ul>
              </>
            )}
          </section>
        )
      })}
    </>
  )
}
