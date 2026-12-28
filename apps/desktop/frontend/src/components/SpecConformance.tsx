import { viewResultSpec } from '@/lib/bridge'
import type { ConformFinding, SpecPlace, StepResult } from '@/lib/bridge'
import { ViewInSpecLink } from '@/components/SpecButtons'
import { FindingView } from '@/components/FindingView'

// The operation a step called, as the spec is asked for it: the path that was sent is matched to
// the path the spec declares.
function placeOf(s: StepResult, f: ConformFinding): SpecPlace {
  let path = s.requestUrl ?? ''
  try { path = decodeURIComponent(new URL(path, 'http://localhost').pathname) } catch { /* shown as it is */ }
  return { method: s.requestMethod, path, status: s.statusCode, part: f.part, where: f.where, pointer: f.pointer }
}

// Spec Conformance summary for one run: how many checked responses match the spec, the
// violations per step, and which steps were not checked (and why). Renders nothing without a spec.
export function SpecConformance({ steps, specFile, scenarioPath }: { steps: StepResult[]; specFile?: string; scenarioPath?: string }) {
  const withSpec = steps.filter(s => s.specState)
  if (withSpec.length === 0) return null

  const matched = withSpec.filter(s => s.specState === 'matched').length
  const violating = withSpec.filter(s => s.specState === 'violations')
  const unchecked = withSpec.filter(s => s.specState === 'not-checked')
  const checked = matched + violating.length
  const name = specFile ? specFile.replace(/\\/g, '/').split('/').pop() : 'the spec'

  // the headline says what it leaves out, so that it cannot be read as covering every step
  const summary = (violating.length === 0
    ? `${matched} of ${checked} responses match ${name}`
    : `${matched} of ${checked} match ${name}, ${violating.length} ${violating.length === 1 ? 'step has' : 'steps have'} violations`)
    + (unchecked.length > 0 ? ` · ${unchecked.length} not checked` : '')

  return (
    <section aria-label="Spec conformance" className="shrink-0 px-4 py-2 text-xs bg-[var(--color-section)] flex flex-col gap-1.5">
      <p data-testid="spec-conformance-summary" className={violating.length > 0 ? 'text-red-400 font-semibold' : unchecked.length > 0 && checked > 0 ? 'text-amber-400 font-semibold' : checked > 0 ? 'text-emerald-400 font-semibold' : 'text-[var(--color-muted-foreground)]'}>
        {checked === 0 ? 'No responses were checked against the spec' : summary}
      </p>
      {violating.map(s => (
        <div key={s.label}>
          <p className="font-medium">{s.label}</p>
          {(s.specFindings ?? []).length > 0 ? (
            <div className="mt-1 flex flex-col gap-2">
              {(s.specFindings ?? []).map((f, i) => (
                <div key={i} className="flex flex-col items-start gap-1">
                  <FindingView f={f} />
                  {specFile && s.requestMethod && f.part !== 'network' && (
                    <ViewInSpecLink label={`View in spec: ${f.summary}`} about={f.summary} load={() => viewResultSpec(scenarioPath ?? '', specFile, placeOf(s, f))} />
                  )}
                </div>
              ))}
            </div>
          ) : (
            <ul className="list-disc pl-5 font-mono text-caption text-red-400">
              {(s.specViolations ?? []).map((v, i) => <li key={i} className="break-all">{v}</li>)}
            </ul>
          )}
        </div>
      ))}
      {unchecked.length > 0 && (
        <ul className="text-caption text-[var(--color-muted-foreground)]">
          {unchecked.map(s => <li key={s.label}>Not checked: {s.label} ({s.specReason})</li>)}
        </ul>
      )}
    </section>
  )
}
