// Start from a spec: a new workspace made from an OpenAPI spec.
// Part of lib/bridge.ts, which is what the rest of the app imports.
import {
  PickSpecFile as WailsPickSpecFile,
  Inspect as WailsInspect,
  Preview as WailsPreview,
  Create as WailsCreate,
  FindSpecBehindPage as WailsFindSpecBehindPage,
} from '@wailsjs/go/main/SpecStartService'

export interface SpecStartInfo {
  title: string
  version: string
  operations: number
  /** GET and HEAD operations, which a read-only check sends. */
  reads: number
  servers: string[]
  /** An address with credentials in it cannot be kept in the project */
  mustCopy?: boolean
  error?: string
}

export interface SpecStartInput {
  /** A file path or an http(s) address of the spec. */
  source: string
  folder: string
  server: string
  /** Also make read-only smoke scenarios. */
  smoke: boolean
  /** Keep a copy of a spec read from an address. */
  copySpec: boolean
  description: string
  /** Needed values the user gave, by name; a credential as a ${NAME} reference. */
  values?: Record<string, string>
}

export interface SpecStartNeeded {
  name: string
  secret: boolean
  usedBy: string[]
  /** The environment variable a credential is read from. */
  envName?: string
  /** The new environment will hold it. */
  given?: boolean
}

export interface SpecStartLeftOut {
  operation: string
  reason: string
}

export interface SpecStartResult {
  folder: string
  spec: string
  requests: number
  created: string[]
  kept: string[]
  needed: SpecStartNeeded[]
  /** Smoke scenario files, their steps, and the operations that got none. */
  scenarios: string[]
  smokeSteps: number
  leftOut: SpecStartLeftOut[]
  error?: string
}

export async function pickSpecStartFile(): Promise<string> {
  return WailsPickSpecFile()
}

export interface SpecCandidate {
  address: string
  from: string
  title: string
  version: string
  operations: number
  // true when the address was fetched and is an OpenAPI or Swagger document
  checked: boolean
  otherHost: boolean
  // Swagger's own Petstore: what an untouched Swagger UI points at, not the API of the page
  example: boolean
}

// one request of the search and how it ended
export interface SpecAttempt {
  address: string
  result: string
}

export interface SpecDiscovery {
  candidates: SpecCandidate[]
  tried: SpecAttempt[]
  error?: string
}

// Looks for the spec file behind a documentation page. It lists what it found and chooses nothing.
export async function findSpecBehindPage(address: string): Promise<SpecDiscovery> {
  return (await WailsFindSpecBehindPage(address)) as unknown as SpecDiscovery
}

export async function inspectStartSpec(source: string): Promise<SpecStartInfo> {
  return (await WailsInspect(source)) as unknown as SpecStartInfo
}

export async function previewSpecStart(input: SpecStartInput): Promise<SpecStartResult> {
  return (await WailsPreview(input as never)) as unknown as SpecStartResult
}

export async function createFromSpec(input: SpecStartInput): Promise<SpecStartResult> {
  return (await WailsCreate(input as never)) as unknown as SpecStartResult
}
