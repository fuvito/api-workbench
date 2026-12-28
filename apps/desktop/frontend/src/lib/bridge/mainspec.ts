// The main spec of a workspace: spec: in its clrsig.yaml.
// Part of lib/bridge.ts, which is what the rest of the app imports.
import type { SpecView } from './specview'
import {
  ViewCliSpec as WailsViewCliSpec, GetMainSpec as WailsGetMainSpec, SetMainSpec as WailsSetMainSpec, MainSpecForScenario as WailsMainSpecForScenario,
} from '@wailsjs/go/main/ConformanceService'

export interface MainSpec {
  /** As the project file has it, "" when the workspace names none */
  written: string
  /** What the pages choose: the full path of the file, or the address */
  spec: string
  address: boolean
  missing?: boolean
  error?: string
}

export const viewCliSpec = async (value: string, runFrom: string) => (await WailsViewCliSpec(value, runFrom)) as unknown as SpecView
export const getMainSpec = async () => (await WailsGetMainSpec()) as unknown as MainSpec
export const setMainSpec = async (spec: string) => (await WailsSetMainSpec(spec)) as unknown as MainSpec
export const mainSpecForScenario = async (scenarioPath: string) => WailsMainSpecForScenario(scenarioPath)
