import { EnvPicker } from '@/components/EnvPicker'
import { SlidersHorizontal } from 'lucide-react'
import { useState, useMemo, useRef, useEffect } from 'react'
import { cn } from '@/lib/utils'
import { inputCls, selectCls, primaryButtonCls, badgeCls } from '@/lib/styles'
import { HTTP_METHODS, HTTP_REQUEST_HEADERS } from '@/lib/httpUtils'
import { methodClass } from '@/lib/methodColors'
import type { HttpMethod } from '@/lib/httpUtils'
import type { KVPair, BodyState, AuthState } from '@/types'
import { KeyValueEditor } from '@/components/KeyValueEditor'
import { BodyEditor } from '@/components/BodyEditor'
import { BodyGuide } from '@/components/BodyGuide'
import { AuthEditor } from '@/components/AuthEditor'
import { HighlightedInput } from '@/components/HighlightedInput'

type RequestEditorTab = 'Query Params' | 'Headers' | 'Body' | 'Auth'

export type RequestEditorProps = {
  method: HttpMethod
  url: string
  loading: boolean
  queryParams: KVPair[]
  headers: KVPair[]
  body: BodyState
  auth: AuthState
  timeoutMs: number
  envVarMap?: Record<string, string>
  onMethodChange: (m: HttpMethod) => void
  onUrlChange: (u: string) => void
  onUrlPaste: (pastedUrl: string) => void
  onQueryParamsChange: (p: KVPair[]) => void
  onHeadersChange: (h: KVPair[]) => void
  onBodyChange: (b: BodyState) => void
  onAuthChange: (a: AuthState) => void
  onTimeoutChange: (ms: number) => void
  noFollowRedirects?: boolean
  onNoFollowRedirectsChange?: (v: boolean) => void
  onPickFile?: () => Promise<string>
  onSend: () => void
  onCancel?: () => void
  onCreateVariable?: (name: string) => void
}

export function RequestEditor({
  method, url, loading,
  queryParams, headers, body, auth, timeoutMs, envVarMap,
  onMethodChange, onUrlChange, onUrlPaste,
  onQueryParamsChange, onHeadersChange, onBodyChange, onAuthChange,
  onTimeoutChange, noFollowRedirects = false, onNoFollowRedirectsChange, onPickFile, onSend, onCancel, onCreateVariable,
}: RequestEditorProps) {
  const [activeTab, setActiveTab] = useState<RequestEditorTab>('Query Params')

  const [optionsOpen, setOptionsOpen] = useState(false)
  const optionsRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!optionsOpen) return
    function onDown(e: MouseEvent) {
      if (optionsRef.current && !optionsRef.current.contains(e.target as Node)) setOptionsOpen(false)
    }
    function onKey(e: KeyboardEvent) { if (e.key === 'Escape') setOptionsOpen(false) }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => { document.removeEventListener('mousedown', onDown); document.removeEventListener('keydown', onKey) }
  }, [optionsOpen])
  // A value that differs from the default is always on the bar, so a closed popover never hides it.
  const optionsSummary = [timeoutMs > 0 ? `${timeoutMs} ms` : '', noFollowRedirects ? 'no redirects' : ''].filter(Boolean).join(' · ')

  const urlVarNames = [...new Set(
    [...url.matchAll(/\{\{([^}]+)\}\}/g)].map(m => m[1])
  )]

  const envVarNames = useMemo(() => Object.keys(envVarMap ?? {}), [envVarMap])

  const activeParamCount = queryParams.filter(p => p.enabled && p.name).length
  const activeHeaderCount = headers.filter(h => h.enabled && h.name).length

  const tabBadge: Record<RequestEditorTab, string | undefined> = {
    'Query Params': activeParamCount > 0 ? String(activeParamCount) : undefined,
    Headers: activeHeaderCount > 0 ? String(activeHeaderCount) : undefined,
    Body: body.type !== 'none' ? '•' : undefined,
    Auth: auth.type !== 'none' ? '•' : undefined,
  }

  function handleKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter' && !loading) onSend()
  }

  return (
    <div className="flex flex-col h-full">
      {/* URL bar */}
      <div className="flex items-center gap-2 px-4 py-3 bg-[var(--color-muted)]">
        <select
          value={method}
          onChange={e => onMethodChange(e.target.value as HttpMethod)}
          className={cn(selectCls, 'font-mono font-semibold px-2 py-1', methodClass(method))}
        >
          {HTTP_METHODS.map(m => (
            <option key={m} value={m}>{m}</option>
          ))}
        </select>

        <HighlightedInput
          value={url}
          onChange={onUrlChange}
          onKeyDown={handleKeyDown}
          onPaste={e => {
            const text = e.clipboardData.getData('text').trim()
            if (/^curl\b/i.test(text) || text.includes('?')) {
              e.preventDefault()
              onUrlPaste(text)
            }
          }}
          placeholder="https://api.example.com/endpoint"
          className={cn(inputCls, 'font-mono px-3 py-1')}
          wrapperClassName="flex-1 min-w-0"
          envVarNames={envVarNames}
        />

        {loading ? (
          <button
            type="button"
            onClick={onCancel}
            className="bg-[var(--color-muted)] border border-[var(--color-border)] text-red-400 hover:text-red-300 text-xs font-semibold rounded px-4 py-1.5 transition-colors shrink-0"
          >
            Cancel
          </button>
        ) : (
          <button
            type="button"
            onClick={onSend}
            disabled={!url.trim()}
            title="Send (Ctrl+Enter)"
            className={cn(
              primaryButtonCls, 'text-xs px-4 py-1.5',
              'transition-opacity disabled:opacity-40 hover:opacity-90 shrink-0',
            )}
          >
            Send
          </button>
        )}
      </div>

      {/* Variable resolution bar */}
      {envVarMap && urlVarNames.length > 0 && (
        <div className="flex items-center gap-3 px-4 py-1.5 bg-[var(--color-muted)] flex-wrap">
          {urlVarNames.map(name => {
            const resolved = envVarMap[name]
            const missing = resolved === undefined
            if (missing && onCreateVariable) {
              return (
                <button
                  key={name}
                  type="button"
                  onClick={() => onCreateVariable(name)}
                  className="text-label font-mono text-amber-400 hover:text-amber-300 hover:underline transition-colors"
                  title="Click to add this variable to the active environment"
                >
                  ⚠ {name}
                </button>
              )
            }
            return (
              <span
                key={name}
                className={cn(
                  'text-label font-mono',
                  missing ? 'text-amber-400' : 'text-[var(--color-muted-foreground)]',
                )}
                title={missing ? 'Variable not found in active environment' : resolved || '(empty string)'}
              >
                {missing ? `⚠ ${name}` : <>{name}<span className="opacity-50"> = </span>{resolved || <em>empty</em>}</>}
              </span>
            )
          })}
        </div>
      )}

      {/* Tabs */}
      {/* wraps: beside a narrow editor the environment goes under the tabs, which must all stay in sight */}
      <div className="flex flex-wrap items-center gap-x-2 px-3 shrink-0">
      <div className="flex max-w-full overflow-x-auto">
        {(['Query Params', 'Headers', 'Body', 'Auth'] as const).map(tab => (
          <button
            key={tab}
            type="button"
            onClick={() => setActiveTab(tab)}
            className={cn(
              'shrink-0 whitespace-nowrap flex items-center gap-1 px-3 py-1.5 text-xs border-b-2 transition-colors',
              activeTab === tab
                ? 'border-[var(--color-accent)] text-[var(--color-foreground)]'
                : 'border-transparent text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]',
            )}
          >
            {tab}
            {tabBadge[tab] && (
              <span className={badgeCls('info')}>
                {tabBadge[tab]}
              </span>
            )}
          </button>
        ))}
      </div>
        <div className="ml-auto min-w-0 flex items-center justify-end gap-2 py-0.5">
        <div className="min-w-0 flex justify-end pr-2"><EnvPicker /></div>
        <div ref={optionsRef} className="relative shrink-0 pr-1">
          <button
            type="button"
            aria-haspopup="dialog"
            aria-expanded={optionsOpen}
            onClick={() => setOptionsOpen(o => !o)}
            title="Timeout and redirects for this request"
            aria-label="Options"
            className="flex items-center gap-1.5 rounded border border-[var(--color-button-border)] bg-[var(--color-muted)] px-2.5 py-1 text-xs hover:bg-[var(--color-card)]"
          >
            <SlidersHorizontal size={14} aria-hidden />
            {optionsSummary && <span data-testid="request-options-summary" className="text-[var(--color-accent-text)] font-medium">{optionsSummary}</span>}
          </button>
          {optionsOpen && (
            <div role="dialog" aria-label="Request options" className="absolute right-0 top-full z-30 mt-1 w-72 rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] p-3 shadow-xl flex flex-col gap-3">
              <div className="flex flex-col gap-1" title="Per-request timeout: 0 uses the global default from Settings">
                <label htmlFor="request-timeout" className="text-xs font-medium">Timeout</label>
                <div className="flex items-center gap-1">
                  <input
                    id="request-timeout"
                    type="number"
                    min={0}
                    step={1000}
                    value={timeoutMs || ''}
                    onChange={e => onTimeoutChange(e.target.value === '' ? 0 : Number(e.target.value))}
                    placeholder="default"
                    className={cn('w-28 text-right', inputCls, 'px-2 py-1')}
                  />
                  <span className="text-label text-[var(--color-muted-foreground)]">ms (empty uses the default from Settings)</span>
                </div>
              </div>
              {onNoFollowRedirectsChange && (
                <label
                  className="flex items-start gap-2 text-xs cursor-pointer"
                  title="Return a 3xx response as it is instead of following the redirect (so a redirect declared in the spec can be checked)"
                >
                  <input
                    type="checkbox"
                    checked={noFollowRedirects}
                    onChange={e => onNoFollowRedirectsChange(e.target.checked)}
                    className="mt-0.5 accent-[var(--color-accent)]"
                  />
                  <span>No redirects<span className="block text-caption text-[var(--color-muted-foreground)]">Return a 3xx response as it is instead of following it.</span></span>
                </label>
              )}
            </div>
          )}
        </div>
        </div>
      </div>

      {/* Tab content */}
      <div className="flex-1 overflow-hidden flex flex-col">
        {activeTab === 'Query Params' && (
          <div className="flex-1 overflow-auto p-3">
            <KeyValueEditor
              pairs={queryParams}
              onChange={onQueryParamsChange}
              keyPlaceholder="Parameter"
              valuePlaceholder="Value"
              envVarNames={envVarNames}
            />
          </div>
        )}
        {activeTab === 'Headers' && (
          <div className="flex-1 overflow-auto p-3">
            <KeyValueEditor
              pairs={headers}
              onChange={onHeadersChange}
              keyPlaceholder="Header"
              valuePlaceholder="Value"
              keySuggestions={HTTP_REQUEST_HEADERS}
              envVarNames={envVarNames}
            />
          </div>
        )}
        {activeTab === 'Body' && (
          <div className="flex-1 overflow-hidden flex flex-col gap-2 p-3">
            <BodyEditor body={body} onChange={onBodyChange} onPickFile={onPickFile} />
            {(body.type === 'json' || body.type === 'none') && (
              <BodyGuide request={{
                method, url,
                headers: headers.filter(h => h.enabled && h.name).map(h => ({ name: h.name, value: h.value })),
                queryParams: queryParams.filter(p => p.enabled && p.name).map(p => ({ name: p.name, value: p.value })),
                body: body.type === 'json' ? { type: 'json', content: body.content } : null,
              }} />
            )}
          </div>
        )}
        {activeTab === 'Auth' && (
          <div className="flex-1 overflow-auto p-3">
            <AuthEditor auth={auth} onChange={onAuthChange} />
          </div>
        )}
      </div>
    </div>
  )
}
