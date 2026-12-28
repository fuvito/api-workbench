import { viewScenarioSpec } from '@/lib/bridge'
import { sectionCaptionCls } from '@/lib/styles'
import { ViewSpecButton } from './SpecButtons'
import { mainSpecForScenario } from '@/lib/bridge'
import { useMainSpec } from '@/lib/mainSpec'
type Props = {
  description: string
  specFile: string
  scenarioPath?: string
  onChange: (patch: { description?: string; specFile?: string }) => void
}

export function ScenarioMetaSection({ description, specFile, scenarioPath = '', onChange }: Props) {
  const main = useMainSpec()
  // offered, never applied by itself: a scenario is checked against a spec only when it names one
  const offer = !specFile.trim() && !!main?.spec && !main.missing
  const useMain = () => {
    mainSpecForScenario(scenarioPath).then(spec => { if (spec) onChange({ specFile: spec }) }).catch(() => {})
  }
  return (
    <div className="shrink-0 flex gap-6 px-4 py-3 bg-[var(--color-section)]">
      <div className="flex-1 flex flex-col gap-1 min-w-0">
        <label className={sectionCaptionCls}>
          Description
        </label>
        <input
          value={description}
          onChange={e => onChange({ description: e.target.value })}
          placeholder="What does this scenario test?"
          className="w-full bg-transparent border-b border-[var(--color-border)] focus:border-[var(--color-accent)] outline-none text-sm text-[var(--color-foreground)] py-1 transition-colors"
        />
      </div>
      <div className="flex-1 flex flex-col gap-1 min-w-0">
        <label className={sectionCaptionCls}>
          Spec file
        </label>
        <div className="flex items-center gap-2">
        <input
          value={specFile}
          onChange={e => onChange({ specFile: e.target.value })}
          placeholder="OpenAPI spec path or URL (optional)"
          className="w-full bg-transparent border-b border-[var(--color-border)] focus:border-[var(--color-accent)] outline-none text-xs text-[var(--color-muted-foreground)] py-1 transition-colors font-mono"
        />
        {specFile.trim() && <ViewSpecButton load={() => viewScenarioSpec(scenarioPath, specFile)} />}
        {offer && <button type="button" onClick={useMain} title={main.written} className="shrink-0 whitespace-nowrap rounded border border-[var(--color-button-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]">Use the main spec</button>}
        </div>
      </div>
    </div>
  )
}
