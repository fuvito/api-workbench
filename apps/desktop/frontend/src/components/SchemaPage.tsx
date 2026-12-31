import { LastChecks } from './DiscoveryPage'
import type { LastProps } from './DiscoveryPage'
import type { InteropReport, InteropShape } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { cardCls, mutedCls } from '@/lib/interopStyles'

// Which data each tool or operation takes and gives, and what stands in the way of exchanging it.
export function SchemaPage(props: LastProps) {
  return (
    <LastChecks {...props} protocols={['REST', 'MCP', 'A2A']} empty="Nothing to show yet. Run a check on an agent with MCP tools, a REST API with an OpenAPI spec, or an A2A card, and its data appears here.">
      {reports => <>{reports.map(r => <Data key={r.protocol} protocol={r.protocol} report={r.report} />)}</>}
    </LastChecks>
  )
}

function Data({ protocol, report }: { protocol: string; report: InteropReport }) {
  const shapes = report.shapes ?? []
  const found = report.steps.filter(s => s.checkId?.startsWith('CS-SCHEMA-'))
  return (
    <section aria-label={`${protocol} data`} className={cardCls}>
      <h3 className="font-semibold">{protocol}</h3>
      {found.length > 0 ? (
        <ul aria-label={`${protocol} problems`} className="flex flex-col gap-1">
          {found.map((s, i) => (
            <li key={i}>
              <span className={cn('break-words', s.status === 'failed' && 'text-red-400', s.status === 'warning' && 'text-amber-400')}>{s.detail}</span> <span className={cn('font-mono', mutedCls)}>{s.checkId}</span>
              {s.fix && <p className={mutedCls}>Fix: {s.fix}</p>}
            </li>
          ))}
        </ul>
      ) : shapes.length > 0 && <p className="text-emerald-400">Nothing found that stands in the way.</p>}
      {shapes.length === 0 && (
        <p className={mutedCls}>{protocol === 'A2A' ? 'An A2A card says media types only, not the shape of the data.' : protocol === 'REST' ? 'No OpenAPI spec was found, so the shape of the data is not known.' : 'No tool with a schema was listed.'}</p>
      )}
      {shapes.map(shape => <Shape key={shape.direction + shape.name} shape={shape} />)}
    </section>
  )
}

function Shape({ shape }: { shape: InteropShape }) {
  return (
    <details>
      <summary className="cursor-pointer w-fit"><span className="font-mono">{shape.name}</span> <span className={mutedCls}>{shape.direction === 'input' ? 'takes' : 'gives'} {shape.fields.length} field(s)</span></summary>
      {shape.fields.length > 0 && (
        <table aria-label={`${shape.name} ${shape.direction}`} className="mt-1 ml-4 text-left">
          <thead><tr>{['Field', 'Type', 'Format', 'Required'].map(h => <th key={h} scope="col" className="pr-6 py-0.5 font-semibold">{h}</th>)}</tr></thead>
          <tbody>
            {shape.fields.map(f => (
              <tr key={f.name} className="border-t border-[var(--color-border)]">
                <th scope="row" className="pr-6 py-0.5 font-normal font-mono">{f.name}</th>
                <td className="pr-6">{f.type || 'not said'}</td>
                <td className="pr-6">{f.format}</td>
                <td>{f.required ? 'yes' : ''}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </details>
  )
}
