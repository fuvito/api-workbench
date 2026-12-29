import { EnvPicker } from '@/components/EnvPicker'
import { AlertTriangle, Info, RefreshCw, FolderOpen, Lock, X } from 'lucide-react'
import { PanelMenu } from '@/components/PanelMenu'
import { workspaceName } from '@/lib/workspaceName'
import { useMainSpec } from '@/lib/mainSpec'
import { MainSpecSection } from '@/components/MainSpecSection'
import { WorkspaceDescription } from '@/components/WorkspaceDescription'
import { cn } from '@/lib/utils'
import { openInExplorer } from '@/lib/bridge'
import type { AttentionItem, DashEnvResult, DashSpec, EnvironmentSource, WorkspaceOverview } from '@/lib/bridge'
import { COMBINED_ENVIRONMENTS_NOTE, RUN_STATUS_LABEL, runEnvironmentLabel } from '@/lib/runEnvironment'
import { WorkspaceStart, type StartAction } from '@/components/WorkspaceStart'
import { badgeCls, sectionCaptionCls, sectionCaptionTypeCls, pageTitleCls } from '@/lib/styles'

type Props = {
  // The snapshot is read by the app (useWorkspaceOverview) and shared with the Workspace sidebar.
  overview: WorkspaceOverview | null
  error: string | null
  loading: boolean
  onRefresh: () => void
  // Set when an item in the sidebar was clicked: the page scrolls to that attention card.
  onOpenScenario: (path: string, name: string) => void
  onOpenContracts: (specRef: string) => void
  onCloseWorkspace: () => void
  onStart: (action: StartAction) => void
}

export const ENV_SOURCE_LABEL: Record<EnvironmentSource, string> = {
  remembered: 'remembered for this workspace',
  chosen: 'chosen this session',
  temporary: 'temporary workspace, not remembered',
  none: 'none chosen',
}

const SPEC_STATE_LABEL: Record<DashSpec['state'], string> = {
  found: 'found',
  missing: 'missing',
  outside: 'outside the workspace',
  url: 'URL, not checked',
}

export function attentionCount(o: WorkspaceOverview): number {
  return o.attention.length
}

function count(n: number, noun: string): string {
  return `${n} ${noun}${n === 1 ? '' : 's'}`
}

// Scenarios spell a spec from their own folder; the page shows one path, seen from the workspace.
function specLabel(spec: DashSpec, workspace: string): string {
  if (!spec.path || spec.state === 'outside') return spec.ref
  const path = spec.path.replace(/\\/g, '/')
  const root = workspace.replace(/\\/g, '/').replace(/\/+$/, '') + '/'
  return path.toLowerCase().startsWith(root.toLowerCase()) ? path.slice(root.length) : spec.ref
}

function baseName(p: string): string {
  const parts = p.replace(/\\/g, '/').split('/')
  const file = parts[parts.length - 1] ?? p
  return file.replace(/\.(ya?ml|json)$/i, '')
}

function formatTime(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

// One environment's current results. Numbers are never added across environments.
function EnvResultLine({ item }: { item: DashEnvResult }) {
  const parts = [
    `${item.scenarios} ${item.scenarios === 1 ? 'scenario' : 'scenarios'}`,
    item.failed > 0 ? `${item.failed} failed` : 'none failed',
  ]
  if (item.incomplete > 0) parts.push(`${item.incomplete} not fully run`)
  if (item.lastNotRun > 0) parts.push(`latest attempt of ${item.lastNotRun} not run`)
  const clean = item.failed === 0 && item.incomplete === 0 && item.lastNotRun === 0
  return (
    <li>
      <span className="font-medium" title={item.environment.path}>{runEnvironmentLabel(item.environment)}</span>
      {': '}
      <span className={item.failed > 0 ? 'text-red-400' : clean ? 'text-emerald-400' : 'text-amber-400'}>{parts.join(', ')}</span>
      <span className="text-[var(--color-muted-foreground)]">
        {' '}· {formatTime(item.latestAt)}{item.missing ? ' · environment file not found' : ''}
      </span>
    </li>
  )
}

const pathKey = (path: string) => path.replace(/\\/g, '/').toLowerCase()

function SpecUse({ spec, onOpenContracts }: { spec: DashSpec; onOpenContracts: (specRef: string) => void }) {
  return (
    <div className="text-[var(--color-muted-foreground)]">
      Used by {count(spec.scenarios.length, 'scenario')}
      {spec.coverage.map(c => (
        <span key={c.ref}>
          {' · '}
          <button type="button" onClick={() => onOpenContracts(c.ref)} className="underline hover:text-[var(--color-foreground)]">
            Covered {c.covered}, Not covered {c.notCovered}, Passing {c.passing}, Failing {c.failing}
          </button>
        </span>
      ))}
      {spec.coverage.length === 0 && ' · no coverage recorded yet'}
    </div>
  )
}

export function WorkspaceTab({ overview, error, loading, onRefresh, onOpenScenario, onOpenContracts, onCloseWorkspace, onStart }: Props) {
  const main = useMainSpec(overview?.path)
  if (!overview) {
    return (
      <div className="flex-1 p-6 text-sm text-[var(--color-muted-foreground)]">
        {error ? <p role="alert" className="text-red-400">{error}</p> : 'Reading the workspace…'}
      </div>
    )
  }

  const attention = overview.attention
  const mainKey = main?.spec ? pathKey(main.spec) : ''
  const mainUse = mainKey ? overview.specs.find(sp => pathKey(sp.path || sp.ref) === mainKey) : undefined
  const otherSpecs = overview.specs.filter(sp => sp !== mainUse)
  const missingVars = overview.envVars.filter(v => !v.set)

  return (
    <div className="flex-1 overflow-auto" data-testid="workspace-page">
      <div className="p-6 flex flex-col gap-6">
        <header className="flex flex-wrap items-start gap-x-3 gap-y-2">
          <div className="flex-1 min-w-[12rem]">
            <h1 className={cn(pageTitleCls, 'truncate')}>
              {(overview.temporary ? workspaceName(overview.path).name : overview.name) || 'Workspace'}
              {overview.temporary && (
                <span className={badgeCls('warn') + ' ml-2 align-middle tracking-normal'}>temporary</span>
              )}
            </h1>
            <p className="text-xs text-[var(--color-muted-foreground)] truncate" title={overview.path}>{overview.path}</p>
            <p data-testid="workspace-counts" className="text-xs text-[var(--color-muted-foreground)]">
              {count(overview.requests, 'request')} · {count(overview.scenarios, 'scenario')} · {count(overview.specs.length, 'spec')}
            </p>
          </div>
          <button type="button" onClick={onRefresh} disabled={loading} className="flex items-center gap-1.5 rounded border border-[var(--color-button-border)] px-2.5 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50">
            <RefreshCw size={12} className={cn(loading && 'animate-spin')} aria-hidden /> Refresh
          </button>
          <PanelMenu items={[
            { label: 'Show in file manager', icon: FolderOpen, onSelect: () => void openInExplorer(overview.path) },
            { label: 'Close workspace', icon: X, onSelect: onCloseWorkspace },
          ]} />
        </header>

        <WorkspaceDescription workspacePath={overview.path} onChanged={onRefresh} />

        {error && <p role="alert" className="text-xs text-red-400">{error}</p>}

        <WorkspaceStart requests={overview.requests} scenarios={overview.scenarios} specs={overview.specs.length} onStart={onStart} />

        <div className="grid gap-8 md:grid-cols-2">
          <div className="flex flex-col gap-8 min-w-0">
            {attention.length > 0 && (
              <section aria-label="Needs attention" className="rounded bg-[var(--color-section)]">
                <h2 className={cn(sectionCaptionCls, 'px-4 pt-4 pb-2')}>
                  Needs attention<span className="ml-2 tabular-nums">{attention.length}</span>
                </h2>
                <ul className="divide-y divide-[var(--color-border)]">
                  {attention.map((a, i) => (
                    <AttentionCard key={`${a.id}-${i}`} index={i} item={a} onOpenScenario={onOpenScenario} onOpenContracts={onOpenContracts} />
                  ))}
                </ul>
              </section>
            )}

            {!overview.lastRun ? (
              <p aria-label="Last results" className="text-xs text-[var(--color-muted-foreground)]">
                <span className={cn(sectionCaptionTypeCls, 'mr-3')}>Last results</span>No scenario has run in this workspace yet.
              </p>
            ) : (
            <section aria-label="Last results" className="rounded bg-[var(--color-section)]">
              <h2 className={cn(sectionCaptionCls, 'px-4 pt-4 pb-2')}>Last results</h2>
              {(
                <div className="px-4 pb-4 text-xs flex flex-col gap-2" data-testid="last-run">
                  <p>
                    Latest: <span className={overview.lastRun.status === 'passed' ? 'text-emerald-400' : overview.lastRun.status === 'failed' ? 'text-red-400' : 'text-amber-400'}>{RUN_STATUS_LABEL[overview.lastRun.status]}</span>
                    {' '}{overview.lastRun.scenario} · {runEnvironmentLabel(overview.lastRun.environment)} · {formatTime(overview.lastRun.at)}
                  </p>
                  <ul aria-label="Results by environment" className="flex flex-col gap-1.5">
                    {overview.lastRun.environments.map(e => <EnvResultLine key={`${e.environment.state}:${e.environment.path ?? ''}`} item={e} />)}
                  </ul>
                  <p className="text-[var(--color-muted-foreground)]">
                    Each environment is counted on its own. A failure stays until a full run of that scenario in the same environment replaces it. Only app runs are counted. Kept on disk, so it survives a restart.
                  </p>
                </div>
              )}
            </section>
            )}
          </div>

          <aside className="flex flex-col gap-8 min-w-0">
            <section aria-label="Environment" className="rounded bg-[var(--color-section)] px-4 py-4 text-xs">
              <div className="flex items-center justify-between gap-2 mb-1">
                <h2 className={sectionCaptionCls}>Environment</h2>
                <EnvPicker />
              </div>
              <p data-testid="env-source">
                <span className="font-medium">{overview.environmentName || 'None selected'}</span>
                {overview.environmentSource !== 'none' && <span className="block text-[var(--color-muted-foreground)]">{ENV_SOURCE_LABEL[overview.environmentSource]}</span>}
              </p>
              {overview.envVars.length > 0 && (
                <p data-testid="env-values" className={missingVars.length === 0 ? 'text-emerald-400' : 'text-[var(--color-muted-foreground)]'}>
                  {missingVars.length === 0 ? `All ${count(overview.envVars.length, 'value')} set` : `${overview.envVars.length - missingVars.length} of ${overview.envVars.length} values set`}
                </p>
              )}
              {missingVars.length > 0 && (
                <ul aria-label="Values that are not set" className="mt-2 flex flex-col gap-1">
                  {missingVars.map(v => (
                    <li key={v.name} className="flex items-center gap-1.5">
                      <span className="font-mono truncate flex-1">{v.name}</span>
                      {v.secret && <Lock size={11} aria-label="secret" className="shrink-0 text-[var(--color-muted-foreground)]" />}
                      <span className="shrink-0 text-amber-400">
                        {v.unsetRef ? `unset \${${v.unsetRef}}` : 'empty'}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </section>

            <section aria-label="Specs" className="rounded bg-[var(--color-section)]">
              <h2 className={cn(sectionCaptionCls, 'px-4 pt-4 pb-2')}>Specs</h2>
              <MainSpecSection workspacePath={overview.path} main={main} onChanged={onRefresh}>
                {mainUse && <SpecUse spec={mainUse} onOpenContracts={onOpenContracts} />}
              </MainSpecSection>
              {otherSpecs.length > 0 && (
                <ul aria-label="Specs named by scenarios" className="divide-y divide-[var(--color-border)] border-t border-[var(--color-border)]">
                  {otherSpecs.map(sp => (
                    <li key={sp.path || sp.ref} className="px-4 py-3 text-xs flex flex-col gap-1">
                      <div className="flex items-center gap-2">
                        <span className="font-mono truncate flex-1" title={sp.path || sp.ref}>{specLabel(sp, overview.path)}</span>
                        <span className={cn(badgeCls(sp.state === 'missing' ? 'bad' : sp.state === 'found' ? 'good' : 'neutral'), 'shrink-0')}>
                          {SPEC_STATE_LABEL[sp.state]}
                        </span>
                      </div>
                      <SpecUse spec={sp} onOpenContracts={onOpenContracts} />
                    </li>
                  ))}
                </ul>
              )}
              {overview.specs.some(sp => sp.coverage.length > 0) && (
                <p className="px-4 py-2 text-caption text-[var(--color-muted-foreground)] border-t border-[var(--color-border)]">{COMBINED_ENVIRONMENTS_NOTE}</p>
              )}
            </section>

            {overview.projectFile?.found && (
            <section aria-label="Project file" data-testid="project-file-card" className="rounded bg-[var(--color-section)] px-4 py-4 text-xs">
              <h2 className={cn(sectionCaptionCls, 'mb-1')}>Project file</h2>
                  <p className="font-mono">{overview.projectFile.path ?? 'clrsig.yaml'}</p>
                  {overview.projectFile.error ? (
                    <p className="mt-1 text-amber-400">Cannot be used: see Needs attention.</p>
                  ) : (
                    <p className="mt-1 text-[var(--color-muted-foreground)]">
                      {overview.projectFile.keys.length === 0 ? 'Gives no settings.' : `Gives: ${overview.projectFile.keys.join(', ')}.`}{' '}
                      From a terminal in this folder, <code>clrsig conform</code> uses these values; <code>clrsig config show</code> lists them.
                    </p>
                  )}
            </section>
            )}

            <p className="text-label text-[var(--color-muted-foreground)]">Read {formatTime(overview.snapshotAt)}</p>
          </aside>
        </div>
      </div>
    </div>
  )
}

function AttentionCard({ item, index, onOpenScenario, onOpenContracts }: {
  item: AttentionItem
  index: number
  onOpenScenario: (path: string, name: string) => void
  onOpenContracts: (specRef: string) => void
}) {
  const warn = item.severity === 'warning'
  return (
    <li>
      <article aria-label={item.what} data-attention-index={index} className="px-4 py-4 text-xs flex flex-col gap-1">
        {/* one line per problem; opening it shows where, why, the fix and the way there */}
        <details>
        <summary className="flex cursor-pointer items-start gap-2">
          {warn ? <AlertTriangle size={14} className="shrink-0 mt-0.5 text-amber-400" aria-hidden /> : <Info size={14} className="shrink-0 mt-0.5 text-sky-400" aria-hidden />}
          <span className="font-medium">{item.what}</span>
        </summary>
        <dl className="ml-6 grid grid-cols-[4.5rem_1fr] gap-x-2 gap-y-0.5">
          <dt className="text-[var(--color-muted-foreground)]">Where</dt><dd>{item.where}</dd>
          <dt className="text-[var(--color-muted-foreground)]">Why</dt><dd className="whitespace-pre-line">{item.why}</dd>
          <dt className="text-[var(--color-muted-foreground)]">Fix</dt><dd>{item.fix}</dd>
        </dl>
        <div className="ml-6 mt-1">
          {item.target.kind === 'scenario' && item.target.path && (
            <button type="button" onClick={() => onOpenScenario(item.target.path, baseName(item.target.path))} className="rounded border border-[var(--color-button-border)] px-2 py-1 hover:bg-[var(--color-muted)]">Open scenario</button>
          )}
          {item.target.kind === 'contracts' && (
            <button type="button" onClick={() => onOpenContracts(item.target.path)} className="rounded border border-[var(--color-button-border)] px-2 py-1 hover:bg-[var(--color-muted)]">Open Coverage</button>
          )}
          {item.target.kind === 'projectfile' && item.target.path && (
            <button type="button" onClick={() => void openInExplorer(item.target.path)} className="rounded border border-[var(--color-button-border)] px-2 py-1 hover:bg-[var(--color-muted)]">Show project file</button>
          )}
          {item.target.kind === 'environment' && item.target.path && (
            <button type="button" onClick={() => void openInExplorer(item.target.path)} className="rounded border border-[var(--color-button-border)] px-2 py-1 hover:bg-[var(--color-muted)]">Show environment file</button>
          )}
        </div>
        </details>
      </article>
    </li>
  )
}
