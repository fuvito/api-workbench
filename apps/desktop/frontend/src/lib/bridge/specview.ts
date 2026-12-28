// The Spec panel: the text of a spec, or of one part of it.
// Part of lib/bridge.ts, which is what the rest of the app imports.
import {
  ViewRunSpec as WailsViewRunSpec, ViewReportSpec as WailsViewReportSpec, ViewSpecRef as WailsViewSpecRef,
  ViewSpec as WailsViewSpec, ViewScenarioSpec as WailsViewScenarioSpec, ViewSpecFields as WailsViewSpecFields,
  ViewResultSpec as WailsViewResultSpec, ViewCoverageSpec as WailsViewCoverageSpec, ViewAgentSpec as WailsViewAgentSpec,
} from '@wailsjs/go/main/ConformanceService'
import { ViewSpec as WailsViewStartSpec } from '@wailsjs/go/main/SpecStartService'
import type { SpecSource } from './conformance'

export interface SpecPlace {
  method?: string
  path?: string
  status?: number
  part?: string
  where?: string
  component?: string
  /** The field of a body, as a JSON pointer */
  pointer?: string
}

export interface SpecRef {
  line: number
  ref: string
  target: number
}

export interface SpecOperation {
  method: string
  path: string
  line: number
}

export interface SpecField {
  name: string
  type: string
  required: boolean
  /** Set when the fields below are those of a referenced part, read when opened */
  ref?: string
  marked?: boolean
  children?: SpecField[]
}

export interface SpecSection {
  title: string
  marked?: boolean
  /** The section the message is about */
  open?: boolean
  fields: SpecField[]
}

export interface SpecView {
  name: string
  title: string
  lines: string[]
  /** The number of lines[0] in the file */
  first: number
  markFrom: number
  markTo: number
  note: string
  reformatted: boolean
  refs: SpecRef[]
  /** Only a whole spec lists its operations */
  operations: SpecOperation[]
  /** The fields of an operation or a schema, for the structured view */
  sections?: SpecSection[]
  error?: string
}

const full = (p: SpecPlace) => ({ method: '', path: '', status: 0, part: '', where: '', component: '', pointer: '', ...p })
const view = (v: unknown) => v as SpecView

export const viewRunSpec = async (specPath: string, place: SpecPlace) => view(await WailsViewRunSpec(specPath, full(place) as never))
export const viewReportSpec = async (place: SpecPlace) => view(await WailsViewReportSpec(full(place) as never))
export const viewSpecRef = async (ref: string) => view(await WailsViewSpecRef(ref))
export const viewSpec = async (s: SpecSource) => view(await WailsViewSpec({ specPath: s.specPath ?? '', scenarioPath: s.scenarioPath ?? '' } as never))
export const viewScenarioSpec = async (scenarioPath: string, specFile: string) => view(await WailsViewScenarioSpec(scenarioPath, specFile))
export const viewSpecFields = async (ref: string) => (await WailsViewSpecFields(ref)) as unknown as SpecField[]
export const viewResultSpec = async (scenarioPath: string, specFile: string, place: SpecPlace) => view(await WailsViewResultSpec(scenarioPath, specFile, full(place) as never))
export const viewCoverageSpec = async (specFile: string, place: SpecPlace) => view(await WailsViewCoverageSpec(specFile, full(place) as never))
export const viewAgentSpec = async (place: SpecPlace) => view(await WailsViewAgentSpec(full(place) as never))
export const viewStartSpec = async (source: string) => view(await WailsViewStartSpec(source))
