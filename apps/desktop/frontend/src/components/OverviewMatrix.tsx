import type { InteropReport, InteropStatus, OverviewCheck } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { cardCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'
import { isNote, NOTE } from '@/lib/interopSteps'

const PROTOCOLS = ['REST', 'MCP', 'WebSocket', 'gRPC', 'A2A']

// Each row gathers the steps of every protocol that answer one question.
const ROWS = [
  { label: 'Reach the host', steps: ['Host name', 'TCP connection'] },
  { label: 'Encryption', steps: ['TLS'] },
  { label: 'Speaks the protocol', steps: ['HTTP', 'MCP', 'WebSocket', 'HTTP/2', 'gRPC', 'A2A'] },
  { label: 'Versions', steps: [] },
  { label: 'Identity and access', steps: ['Access', 'Identity'] },
  { label: 'Safety', steps: ['Origin', 'Errors', 'Disclosure', 'Interface', 'Signature'] },
  { label: 'Claims hold', steps: [] },
  { label: 'Data can be exchanged', steps: ['Schemas'] },
  { label: 'Calls work', steps: ['Calls'] },
  { label: 'Lifecycle', steps: ['Lifecycle'] },
  { label: 'What it offers', steps: ['Tools', 'Tool definitions', 'Tool arguments', 'Skill details', 'Resources', 'Prompts', 'Reflection', 'Agent card', 'Card contents', 'Skills', 'OpenAPI', 'Subprotocol'] },
  { label: 'Health', steps: ['Health', 'Ping', 'Close'] },
  { label: 'Matches what you gave', steps: ['Tools vs saved list', 'Contract', 'Server vs contract'] },
]

type Cell = { word: string; color: string }

const CELL: Record<InteropStatus, Cell> = {
  failed: { word: 'Failed', color: 'text-red-400' },
  warning: { word: 'Warning', color: 'text-amber-400' },
  passed: { word: 'Passed', color: 'text-emerald-400' },
  'not-checked': { word: 'Not checked', color: mutedCls },
  'not-applicable': { word: '—', color: mutedCls },
}
// the worst of a cell's steps is what it shows
const ORDER: InteropStatus[] = ['failed', 'warning', 'passed', 'not-checked', 'not-applicable']
// for calls, one that was not checked outweighs the ones that passed
const CALL_ORDER: InteropStatus[] = ['failed', 'warning', 'not-checked', 'passed']
const NONE: Cell = { word: '—', color: mutedCls }

function cell(name: string, check: OverviewCheck, row: typeof ROWS[number], target: string, calls?: InteropReport): Cell {
  // calls are made on their own page; they count here when they went to the same address
  if (row.label === 'Calls work') {
    const of = calls?.target === target ? calls?.calls?.filter(c => c.protocol === name.toLowerCase()) : undefined
    const worst = CALL_ORDER.find(status => of?.some(c => c.status === status))
    return worst ? CELL[worst] : NONE
  }
  if (row.label === 'Versions') {
    const spoken = check.report?.versions?.spoken
    return spoken?.length ? { word: spoken.join(', '), color: 'font-mono' } : NONE
  }
  if (!check.report) return NONE
  if (row.label === 'Claims hold') {
    const claimed = check.report.claims?.filter(c => c.claimed) ?? []
    if (claimed.length === 0) return NONE
    if (claimed.some(c => c.answers === 'no')) return CELL.failed
    return claimed.some(c => c.answers === 'not-checked') ? CELL['not-checked'] : CELL.passed
  }
  const reaching = row.label === 'Reach the host' || row.label === 'Encryption'
  // a protocol that refused access may still have shown how it treats a made-up token
  if (check.result === 'could-not-check' && row.steps.includes('Identity')) {
    const seen = check.report.steps.filter(s => s.name === 'Identity').map(s => s.status)
    const worst = ORDER.find(status => seen.includes(status))
    return worst ? CELL[worst] : NONE
  }
  if (!reaching && check.result === 'could-not-check') {
    return row.label === 'Speaks the protocol' ? { word: 'Access refused', color: 'text-amber-400' } : NONE
  }
  if (row.label === 'Speaks the protocol' && check.result === 'missing') return CELL.failed
  if (row.label === 'Speaks the protocol' && check.result === 'not-spoken') return { word: 'Could not check', color: 'text-amber-400' }
  const steps = check.report.steps.filter(s => row.steps.includes(s.name))
  const worst = ORDER.find(status => steps.some(s => s.status === status))
  if (worst === 'passed' && steps.some(isNote)) return NOTE
  return worst ? CELL[worst] : NONE
}

type Props = { checks: OverviewCheck[]; target: string; onOpen: (name: string) => void; calls?: InteropReport }

export function OverviewMatrix({ checks, target, onOpen, calls }: Props) {
  const of = PROTOCOLS.map(name => ({ name, check: checks.find(c => c.name === name) }))
  // a column for what is there, or was expected; the others are named in one line
  const protocols = of.flatMap(p => (p.check && p.check.result !== 'not-found' ? [{ name: p.name, check: p.check }] : []))
  const notFound = of.filter(p => p.check?.result === 'not-found').map(p => p.name)
  const notTried = of.filter(p => !p.check).map(p => p.name)
  const rows = ROWS.map(row => ({ label: row.label, cells: protocols.map(p => ({ name: p.name, ...cell(p.name, p.check, row, target, calls) })) }))
    .filter(row => row.cells.some(c => c.word !== NONE.word))
  const readiness = checks.find(c => c.name === 'Agent readiness')
  const open = (name: string, words = 'Open') => <button key={name} type="button" className={cn(smallButtonCls, 'max-lg:px-1.5')} aria-label={`Open ${name}`} onClick={() => onOpen(name)}>{words}</button>
  return (
    <div className={cn(cardCls, 'px-2 overflow-x-auto')}>
      {protocols.length > 0 && (
        <table aria-label="Checks" className="w-full max-w-4xl text-left max-lg:text-[11px]">
          <thead>
            <tr>
              <th scope="col" className="py-1 pr-1.5 font-medium"><span className="sr-only">Question</span></th>
              {protocols.map(p => <th key={p.name} scope="col" className="py-1 pr-1.5 font-semibold">{p.name}</th>)}
            </tr>
          </thead>
          <tbody>
            {rows.map(row => (
              <tr key={row.label} className="border-t border-[var(--color-border)] align-top">
                <th scope="row" className="py-1.5 pr-1.5 font-normal">{row.label}</th>
                {row.cells.map(c => <td key={c.name} className={cn('py-1.5 pr-1.5', c.color)}>{c.word}</td>)}
              </tr>
            ))}
            <tr className="border-t border-[var(--color-border)]">
              <th scope="row" className="py-1.5 pr-1.5 font-normal"><span className="sr-only">Open the check</span></th>
              {protocols.map(p => <td key={p.name} className="py-1.5 pr-1.5">{open(p.name)}</td>)}
            </tr>
          </tbody>
        </table>
      )}
      {notFound.length > 0 && <p className="flex flex-wrap items-center gap-2"><span className={mutedCls}>Not found:</span> {notFound.map(name => open(name, name))}</p>}
      {notTried.length > 0 && <p className={mutedCls}>Not tried: {notTried.join(', ')}.</p>}
      {readiness && (
        <p className="flex flex-wrap items-center gap-2 border-t border-[var(--color-border)] pt-3">
          <span className="font-semibold">Agent readiness</span>
          <span className="flex-1">{readiness.failures} failure(s), {readiness.warnings} warning(s) in the spec</span>
          {open(readiness.name)}
        </p>
      )}
    </div>
  )
}
