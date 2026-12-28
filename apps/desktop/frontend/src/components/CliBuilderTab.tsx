import { useEffect, useRef, useState } from 'react'
import { Copy, Check, FolderOpen, FileText, AlertTriangle, XCircle, CheckCircle2, CircleHelp } from 'lucide-react'
import { PageHeader } from '@/components/PageHeader'
import { cn } from '@/lib/utils'
import { buttonCls, inputCls, sectionCaptionCls } from '@/lib/styles'
import { splitHelp } from '@/lib/helpText'
import { groupBySection } from '@/lib/cliSections'
import {
  getCliCatalog, getCliContext, getCliNotes, buildCliCommand, pickCliFile, pickCliFolder, viewCliSpec,
} from '@/lib/bridge'
import { ViewSpecButton } from '@/components/SpecButtons'
import { useMainSpec } from '@/lib/mainSpec'
import type {
  CliCommand, CliNote, CliInput, CliContext, CliBuildOutput, CliMessage, CliShell, CliFile, CliSuggestion,
} from '@/lib/bridge'

export type CliBuilderPreset = {
  id: number
  command: string
  values?: Record<string, string>
}

type Props = {
  preset?: CliBuilderPreset | null
  // Tells the app which command the page has selected, for the CLI Builder sidebar.
  onCommandChange?: (command: string) => void
  // Servers running in this app (the Demo and Conformance Servers). The first one fills an empty
  // Server address box.
  runningServers?: { label: string; url: string }[]
}

const SHELL_LABELS: Record<CliShell, string> = { bash: 'bash', powershell: 'PowerShell', cmd: 'cmd' }

function defaultShell(): CliShell {
  return typeof navigator !== 'undefined' && navigator.platform.toLowerCase().includes('win') ? 'powershell' : 'bash'
}

const inputClass = cn(inputCls, 'w-full px-2 py-1')

function MessageLine({ m }: { m: CliMessage }) {
  const Icon = m.severity === 'error' ? XCircle : m.severity === 'warning' ? AlertTriangle : CheckCircle2
  const color = m.severity === 'error' ? 'text-red-400' : m.severity === 'warning' ? 'text-amber-400' : 'text-emerald-400'
  return (
    <p className={cn('flex items-start gap-1.5 text-caption leading-snug', color)}>
      <Icon size={12} className="mt-[1px] shrink-0" aria-hidden />
      <span>{m.text}</span>
    </p>
  )
}

function filesFor(role: CliInput['role'], ctx: CliContext | null): CliFile[] {
  if (!ctx) return []
  if (role === 'scenario') return [...ctx.scenarioFolders, ...ctx.scenarios]
  if (role === 'environment') return ctx.environments
  if (role === 'spec') return ctx.specs
  if (role === 'request') return ctx.requests
  return []
}

type FieldProps = {
  input: CliInput
  value: string
  files: CliFile[]
  messages: CliMessage[]
  suggestion?: CliSuggestion
  runFrom: string
  note?: string
  /** The workspace's main spec, "" when it has none */
  mainSpec: string
  onChange: (v: string) => void
}

function Field({ input, value, files, messages, suggestion, runFrom, note, mainSpec, onChange }: FieldProps) {
  const id = `cli-${input.name}`
  const help = splitHelp(input.help)
  const isPath = input.kind === 'file' || input.kind === 'fileOrURL' || input.kind === 'dir' || input.kind === 'path'

  async function browse(folder: boolean) {
    const picked = folder ? await pickCliFolder(input.label, value, runFrom) : await pickCliFile(input.label, value, runFrom)
    if (picked) onChange(picked)
  }

  let control: React.ReactNode
  if (input.kind === 'bool') {
    control = (
      <label className="flex items-center gap-2 text-xs cursor-pointer">
        <input
          id={id}
          type="checkbox"
          checked={value === 'true'}
          onChange={e => onChange(e.target.checked ? 'true' : '')}
        />
        <span>{input.label}</span>
      </label>
    )
  } else if (input.kind === 'enum') {
    control = (
      <select id={id} value={value || input.default} onChange={e => onChange(e.target.value)} className={inputClass}>
        {input.enum.map(v => <option key={v} value={v}>{v}</option>)}
      </select>
    )
  } else if (isPath) {
    control = (
      <div className="flex gap-1">
        <input
          id={id}
          value={value}
          onChange={e => onChange(e.target.value)}
          placeholder={input.example}
          spellCheck={false}
          className={cn(inputClass, 'flex-1 min-w-0 font-mono')}
        />
        {files.length > 0 && (
          <select
            aria-label={`Choose ${input.label} from the workspace`}
            value=""
            onChange={e => { if (e.target.value) onChange(e.target.value) }}
            className={cn(inputClass, 'w-28 shrink-0')}
          >
            <option value="">Workspace…</option>
            {files.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
          </select>
        )}
        {input.kind === 'path' ? (
          <>
            <button
              type="button"
              onClick={() => browse(false)}
              title="Browse for a file"
              aria-label={`Browse for ${input.label} (file)`}
              className="shrink-0 px-2 rounded border border-[var(--color-button-border)] text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
            >
              <FileText size={13} />
            </button>
            <button
              type="button"
              onClick={() => browse(true)}
              title="Browse for a folder"
              aria-label={`Browse for ${input.label} (folder)`}
              className="shrink-0 px-2 rounded border border-[var(--color-button-border)] text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
            >
              <FolderOpen size={13} />
            </button>
          </>
        ) : (
          <button
            type="button"
            onClick={() => browse(input.kind === 'dir')}
            title={`Browse for ${input.label}`}
            aria-label={`Browse for ${input.label}`}
            className="shrink-0 px-2 rounded border border-[var(--color-button-border)] text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
          >
            <FolderOpen size={13} />
          </button>
        )}
      </div>
    )
  } else {
    control = (
      <input
        id={id}
        value={value}
        inputMode={input.kind === 'int' ? 'numeric' : undefined}
        onChange={e => onChange(e.target.value)}
        placeholder={input.example || (input.default ? `default ${input.default}` : '')}
        spellCheck={false}
        className={cn(inputClass, 'font-mono')}
      />
    )
  }

  return (
    <div className="flex flex-col gap-1">
      {input.kind !== 'bool' && (
        <label htmlFor={id} className="text-xs font-medium text-[var(--color-foreground)]">
          {input.label}
          {input.required && <span className="text-red-400"> *</span>}
        </label>
      )}
      {control}
      {input.role === 'spec' && (
        <div className="flex flex-wrap gap-2">
          <ViewSpecButton load={() => viewCliSpec(value, runFrom)} disabled={!value.trim()} />
          {mainSpec && value !== mainSpec && (
            <button type="button" onClick={() => onChange(mainSpec)} title={mainSpec} className="rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]">Use the main spec</button>
          )}
        </div>
      )}
      <details className="text-caption leading-snug text-[var(--color-muted-foreground)]">
        <summary aria-label="Help" title="Help" className="list-none [&::-webkit-details-marker]:hidden cursor-pointer w-fit hover:text-[var(--color-foreground)]">
          <CircleHelp size={13} aria-hidden />
        </summary>
        <p className="mt-0.5">{help.first}{help.rest && ` ${help.rest}`}</p>
      </details>
      {note && <p className="text-caption leading-snug text-emerald-400">{note}</p>}
      {messages.map((m, i) => <MessageLine key={i} m={m} />)}
      {suggestion && (
        <button
          type="button"
          onClick={() => onChange(suggestion.value)}
          title={suggestion.why}
          className="self-start text-caption text-[var(--color-accent-text)] hover:underline font-mono"
        >
          Use {suggestion.value}
        </button>
      )}
    </div>
  )
}

export function CliBuilderTab({ preset, onCommandChange, runningServers }: Props) {
  const [catalog, setCatalog] = useState<CliCommand[] | null>(null)
  const [ctx, setCtx] = useState<CliContext | null>(null)
  const [notes, setNotes] = useState<CliNote[]>([])
  const [loadError, setLoadError] = useState<string | null>(null)
  const [command, setCommand] = useState('')
  // the list of commands is the side panel's job once one is chosen; the page shows the choice on one line
  const [choosing, setChoosing] = useState(false)
  const [values, setValues] = useState<Record<string, string>>({})
  const [runFrom, setRunFrom] = useState('')
  const [shell, setShell] = useState<CliShell>(defaultShell)
  const [oneline, setOneline] = useState(false)
  const [result, setResult] = useState<CliBuildOutput | null>(null)
  const [copied, setCopied] = useState(false)
  const buildSeq = useRef(0)
  // What the Server address box was filled with from a running server, and for which command and
  // server it was last filled, so clearing the box by hand is not undone.
  const [filledFrom, setFilledFrom] = useState<{ url: string; label: string } | null>(null)
  const filledKey = useRef('')

  useEffect(() => {
    let cancelled = false
    Promise.all([getCliCatalog(), getCliContext(), getCliNotes().catch(() => [] as CliNote[])])
      .then(([cat, context, extra]) => {
        if (cancelled) return
        setCatalog(cat)
        setNotes(extra)
        setCtx(context)
        setRunFrom(prev => prev || context.runFrom)
        setCommand(prev => prev || cat[0]?.name || '')
      })
      .catch(e => { if (!cancelled) setLoadError(String(e)) })
    return () => { cancelled = true }
  }, [])

  useEffect(() => { if (command) onCommandChange?.(command) }, [command]) // eslint-disable-line react-hooks/exhaustive-deps

  const [appliedPreset, setAppliedPreset] = useState<typeof preset>(null)
  if (preset !== appliedPreset) {
    setAppliedPreset(preset)
    if (preset) {
      setCommand(preset.command)
      setValues(preset.values ?? {})
    }
  }

  useEffect(() => {
    if (!command) return
    const seq = ++buildSeq.current
    const timer = setTimeout(() => {
      buildCliCommand({ command, values, runFrom })
        .then(out => { if (seq === buildSeq.current) setResult(out) })
        .catch(e => { if (seq === buildSeq.current) setLoadError(String(e)) })
    }, 150)
    return () => clearTimeout(timer)
  }, [command, values, runFrom])

  const current = catalog?.find(c => c.name === command) ?? null
  const sections = groupBySection(catalog ?? [])

  // A command that needs the workspace folder (coverage quality) starts with the open one.
  useEffect(() => {
    if (!current || !ctx?.workspace) return
    for (const input of current.inputs) {
      if (input.role === 'workspace' && input.required && !values[input.name]) setValue(input.name, ctx.workspace)
    }
  }, [command, ctx?.workspace]) // eslint-disable-line react-hooks/exhaustive-deps
  // a spec the command cannot do without starts as the main spec, once: a cleared box stays empty
  const main = useMainSpec(ctx?.workspace)
  const mainSpec = main?.spec && !main.missing ? main.spec : ''
  const mainFilled = useRef('')
  useEffect(() => {
    if (!current || !mainSpec || mainFilled.current === command) return
    mainFilled.current = command
    const wanted = current.inputs.find(i => i.role === 'spec' && i.required && (i.name === 'spec' || i.name === 'spec-file'))
    if (wanted) setValues(prev => (prev[wanted.name] ? prev : { ...prev, [wanted.name]: mainSpec }))
  }, [command, current, mainSpec])
  const runningServer = runningServers?.[0] ?? null
  const hasServerBox = !!current?.inputs.some(i => i.name === 'base-url')
  useEffect(() => {
    if (!hasServerBox) return
    const shown = values['base-url'] ?? ''
    if (!runningServer) {
      // The server stopped: drop the address we put there, but never one the user typed.
      filledKey.current = ''
      if (filledFrom && shown === filledFrom.url) setValue('base-url', '')
      if (filledFrom) setFilledFrom(null)
      return
    }
    const key = `${command}|${runningServer.url}`
    if (filledKey.current === key) return
    filledKey.current = key
    if (shown === '') {
      setValue('base-url', runningServer.url)
      setFilledFrom(runningServer)
    }
  }, [command, hasServerBox, runningServer?.url]) // eslint-disable-line react-hooks/exhaustive-deps
  const rendering = result?.renderings.find(r => r.shell === shell)
  const text = rendering ? (oneline ? rendering.oneline : rendering.multiline) : ''

  function setValue(name: string, v: string) {
    setValues(prev => {
      const next = { ...prev }
      if (v === '') delete next[name]
      else next[name] = v
      return next
    })
  }

  function chooseCommand(name: string) {
    setCommand(name)
    setChoosing(false)
    setValues({})
    filledKey.current = ''
    mainFilled.current = ''
  }

  async function copy() {
    if (!text || !result?.valid) return
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      setCopied(false)
    }
  }

  async function browseRunFrom() {
    const picked = await pickCliFolder('Folder you will run the command from', runFrom, '')
    if (picked) setRunFrom(picked)
  }

  if (loadError) {
    return <div className="p-6 text-sm text-red-400" role="alert">Could not load the CLI builder: {loadError}</div>
  }
  if (!catalog || !current) {
    return <div className="p-6 text-sm text-[var(--color-muted-foreground)]">Loading…</div>
  }

  const knownFields = new Set(current.inputs.map(i => i.name))
  // Nothing is wrong with a form the user has not touched: required-field errors wait for the first
  // value (a preset from another screen counts), so the page does not open with a red error.
  const started = Object.keys(values).length > 0
  const shown = (result?.messages ?? []).filter(m => started || m.severity !== 'error')
  const forField = (name: string) => shown.filter(m => m.field === name)
  const general = shown.filter(m => !knownFields.has(m.field) && m.severity !== 'info')
  const essential = current.inputs.filter(i => i.group === 'essential')
  const advanced = current.inputs.filter(i => i.group === 'advanced')

  const renderField = (input: CliInput) => (
    <Field
      key={input.name}
      input={input}
      value={values[input.name] ?? ''}
      files={filesFor(input.role, ctx)}
      mainSpec={mainSpec}
      messages={forField(input.name)}
      suggestion={result?.suggestions.find(s => s.field === input.name)}
      runFrom={runFrom}
      note={input.name === 'base-url' && filledFrom && values['base-url'] === filledFrom.url ? `Filled in from the running ${filledFrom.label}.` : undefined}
      onChange={v => setValue(input.name, v)}
    />
  )

  return (
    <div className="@container flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-8 pt-6 pb-2">
        <PageHeader title="Build a clrsig command" />
      </div>

      <div className="flex flex-col @3xl:flex-row flex-1 min-h-0 overflow-y-auto @3xl:overflow-hidden">
        {/* Form */}
        <div className="shrink-0 @3xl:w-[26rem] @3xl:overflow-y-auto bg-[var(--color-section)] p-6 flex flex-col gap-5">
          {current && !choosing && (
            <div data-testid="cli-command-summary" className="flex flex-col gap-1.5">
              <span className="text-xs font-medium text-[var(--color-foreground)]">What do you want to do?</span>
              <div className="flex items-center gap-2">
                <span className="flex-1 min-w-0 text-xs">{current.goal}</span>
                <button type="button" onClick={() => setChoosing(true)} className={cn(buttonCls, 'shrink-0 px-2 py-1')}>Change command</button>
              </div>
            </div>
          )}
          {(!current || choosing) && (
          <div role="radiogroup" aria-label="What do you want to do?" className="flex flex-col gap-1.5">
            <span className="text-xs font-medium text-[var(--color-foreground)]">What do you want to do?</span>
            {sections.map(sec => (
              <details
                key={`${sec.name}-${sec.name === current?.section}`}
                open={sec.name === current?.section || sections.length === 1}
                className="flex flex-col gap-1.5"
              >
                <summary className={cn(sectionCaptionCls, 'cursor-pointer py-0.5')}>
                  {sec.name} ({sec.commands.length})
                </summary>
                <div className="mt-1.5 flex flex-col gap-1.5">
                  {sec.commands.map(c => (
                    <button
                      key={c.name}
                      type="button"
                      role="radio"
                      aria-checked={c.name === command}
                      onClick={() => chooseCommand(c.name)}
                      className={cn(
                        'text-left rounded border px-3 py-2 text-xs transition-colors',
                        c.name === command
                          ? 'border-[var(--color-accent)] bg-[var(--color-muted)] text-[var(--color-foreground)]'
                          : 'border-[var(--color-border)] text-[var(--color-foreground)] hover:bg-[var(--color-muted)] hover:border-[var(--color-accent)]',
                      )}
                    >
                      <span className="font-medium">{c.goal}</span>
                      {c.name === command && <span className="block mt-0.5 text-caption opacity-80">{c.when}</span>}
                    </button>
                  ))}
                </div>
              </details>
            ))}

          </div>
          )}

          {notes.length > 0 && (
            <details className="flex flex-col gap-1.5" aria-label="Also exists">
              <summary className={cn(sectionCaptionCls, 'cursor-pointer py-0.5')}>
                Also exists ({notes.length})
              </summary>
              <div className="mt-1.5 flex flex-col gap-2">
                {notes.map(n => (
                  <div key={n.name} className="rounded bg-[var(--color-background)] px-3 py-2.5 text-xs">
                    <span className="font-medium">{n.goal}</span>
                    <p className="mt-0.5 text-caption text-[var(--color-muted-foreground)]">{n.why}</p>
                    {n.example.map(line => (
                      <div key={line} className="mt-1 flex items-center gap-1">
                        <code className="flex-1 min-w-0 truncate font-mono text-caption">{line}</code>
                        <button
                          type="button"
                          aria-label={`Copy ${line}`}
                          onClick={() => { void navigator.clipboard?.writeText(line).catch(() => undefined) }}
                          className="shrink-0 px-1.5 py-0.5 rounded border border-[var(--color-button-border)] text-caption hover:bg-[var(--color-muted)]"
                        >
                          Copy
                        </button>
                      </div>
                    ))}
                  </div>
                ))}
              </div>
            </details>
          )}

          {essential.map(renderField)}

          {advanced.length > 0 && (
            <details className="flex flex-col gap-3">
              <summary className="cursor-pointer text-xs font-medium text-[var(--color-muted-foreground)]">
                More options ({advanced.length})
              </summary>
              <div className="mt-3 flex flex-col gap-4">{advanced.map(renderField)}</div>
            </details>
          )}

          <div className="flex flex-col gap-1 pt-2">
            <label htmlFor="cli-runfrom" className="text-xs font-medium text-[var(--color-foreground)]">Run from folder</label>
            <div className="flex gap-1">
              <input
                id="cli-runfrom"
                value={runFrom}
                onChange={e => setRunFrom(e.target.value)}
                spellCheck={false}
                className={cn(inputClass, 'flex-1 min-w-0 font-mono')}
              />
              <button
                type="button"
                onClick={browseRunFrom}
                aria-label="Browse for the run-from folder"
                title="Browse"
                className="shrink-0 px-2 rounded border border-[var(--color-button-border)] text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
              >
                <FolderOpen size={13} />
              </button>
            </div>
            <p className="text-caption leading-snug text-[var(--color-muted-foreground)]">
              The folder you will be in when you run the command. Paths in the command are written relative to it,
              so it works the same on your machine and on a CI runner that checks out the repository. The default is
              your repository root.
            </p>
            {forField('runFrom').map((m, i) => <MessageLine key={i} m={m} />)}
          </div>
        </div>

        {/* Result */}
        <div className="shrink-0 @3xl:shrink @3xl:flex-1 min-w-0 @3xl:overflow-y-auto px-8 py-6 flex flex-col gap-6">
          <section aria-label="Command">
            <div className="flex items-center gap-2 mb-2">
              <div role="tablist" aria-label="Shell" className="flex rounded border border-[var(--color-border)] overflow-hidden">
                {(Object.keys(SHELL_LABELS) as CliShell[]).map(s => (
                  <button
                    key={s}
                    type="button"
                    role="tab"
                    aria-selected={shell === s}
                    onClick={() => setShell(s)}
                    className={cn(
                      'px-3 py-1 text-xs',
                      shell === s ? 'bg-[var(--color-accent)] text-white' : 'text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)]',
                    )}
                  >
                    {SHELL_LABELS[s]}
                  </button>
                ))}
              </div>
              <label className="flex items-center gap-1.5 text-xs text-[var(--color-muted-foreground)] cursor-pointer">
                <input type="checkbox" checked={oneline} onChange={e => setOneline(e.target.checked)} />
                One line
              </label>
              <button
                type="button"
                onClick={copy}
                disabled={!result?.valid}
                className="ml-auto flex items-center gap-1.5 rounded border border-[var(--color-button-border)] px-3 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-40 disabled:cursor-not-allowed"
              >
                {copied ? <Check size={12} className="text-emerald-400" /> : <Copy size={12} />}
                {copied ? 'Copied' : 'Copy'}
              </button>
            </div>
            <pre
              data-testid="cli-command"
              className={cn(
                'rounded bg-[var(--color-section)] p-3 text-xs font-mono whitespace-pre-wrap break-all',
                result && !result.valid && 'opacity-60',
              )}
            >
              {text || 'Fill in the fields on the left to build the command.'}
            </pre>
            {started && result && !result.valid && (
              <p className="mt-1 text-caption text-red-400">Fix the problems below before using this command.</p>
            )}
          </section>

          {general.length > 0 && (
            <section aria-label="Problems and warnings" className="flex flex-col gap-1">
              {general.map((m, i) => <MessageLine key={i} m={m} />)}
            </section>
          )}

          {result && result.needs.length > 0 && (
            <section aria-label="Environment variables" className="rounded bg-[var(--color-section)] p-4">
              <h2 className="text-xs font-semibold text-[var(--color-foreground)] mb-1">Set these where the command runs</h2>
              <p className="text-caption text-[var(--color-muted-foreground)] mb-2">
                Your environment file reads these from the machine&apos;s environment variables. On a CI runner, define them in
                the pipeline&apos;s secrets or variables.
              </p>
              <ul className="flex flex-col gap-0.5 text-xs font-mono">
                {result.needs.map(n => (
                  <li key={n.name}>
                    {n.name}
                    {n.secret && <span className="ml-2 text-label text-amber-400 font-sans">secret</span>}
                    <span className="ml-2 text-label text-[var(--color-muted-foreground)] font-sans">used by {n.from}</span>
                  </li>
                ))}
              </ul>
            </section>
          )}

          {result && (
            <section aria-label="Explanation" className="rounded bg-[var(--color-section)] p-4 flex flex-col gap-4">
              <div>
                <h2 className="text-xs font-semibold text-[var(--color-foreground)]">What this does</h2>
                <p className="text-xs text-[var(--color-muted-foreground)] mt-0.5">{result.explanation.summary}</p>
              </div>

              <details>
                <summary className="cursor-pointer text-xs font-semibold text-[var(--color-foreground)] mb-1">Part by part</summary>
                <dl className="flex flex-col gap-1.5">
                  {result.explanation.parts.map((p, i) => (
                    <div key={i} className="flex flex-col gap-0.5 text-xs">
                      <dt className="font-mono break-all text-[var(--color-foreground)]">{p.token}</dt>
                      <dd className="pl-3 text-[var(--color-muted-foreground)]">{p.meaning}</dd>
                    </div>
                  ))}
                </dl>
              </details>

              <div>
                <h3 className="text-xs font-semibold text-[var(--color-foreground)] mb-1">What you get</h3>
                <ul className="list-disc pl-4 text-xs text-[var(--color-muted-foreground)] flex flex-col gap-0.5">
                  {result.explanation.outputs.map((o, i) => <li key={i}>{o}</li>)}
                </ul>
              </div>

              <div>
                <h3 className="text-xs font-semibold text-[var(--color-foreground)] mb-1">Exit codes</h3>
                <table className="w-full text-xs">
                  <tbody>
                    {result.explanation.exitCodes.map(e => (
                      <tr key={e.code} className="align-top">
                        <td className="pr-3 py-0.5 font-mono text-[var(--color-foreground)]">{e.code}</td>
                        <td className="pr-3 py-0.5 text-[var(--color-muted-foreground)]">{e.meaning}</td>
                        <td className="py-0.5 text-[var(--color-muted-foreground)] italic">{e.forCI}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}
        </div>
      </div>
    </div>
  )
}
