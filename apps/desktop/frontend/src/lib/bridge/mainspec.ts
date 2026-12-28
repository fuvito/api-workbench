// The main spec of a workspace: spec: in its clrsig.yaml.
// Part of lib/bridge.ts, which is what the rest of the app imports.
import type { SpecView } from './specview'
import {
  CheckBody as WailsCheckBody, ViewBodySpec as WailsViewBodySpec,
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

export interface BodyField {
  name: string
  type: string
  required: boolean
}

/** What the main spec says about a request body */
export interface BodyGuide {
  show: boolean
  found: boolean
  method: string
  path: string
  declares: boolean
  fields: BodyField[]
  shapes: boolean
  unknown: string[]
  problems: string[]
  unfilled: string[]
  error?: string
}

export interface BodyGuideRequest {
  method: string
  url: string
  headers: { name: string; value: string }[]
  queryParams: { name: string; value: string }[]
  body: { type: string; content: string } | null
}

export const checkBody = async (r: BodyGuideRequest) => (await WailsCheckBody({ ...r, auth: null, timeoutMs: 0 } as never)) as unknown as BodyGuide
export const viewBodySpec = async (method: string, path: string) => (await WailsViewBodySpec(method, path)) as unknown as SpecView
export const viewCliSpec = async (value: string, runFrom: string) => (await WailsViewCliSpec(value, runFrom)) as unknown as SpecView
export const getMainSpec = async () => (await WailsGetMainSpec()) as unknown as MainSpec
export const setMainSpec = async (spec: string) => (await WailsSetMainSpec(spec)) as unknown as MainSpec
export const mainSpecForScenario = async (scenarioPath: string) => WailsMainSpecForScenario(scenarioPath)
