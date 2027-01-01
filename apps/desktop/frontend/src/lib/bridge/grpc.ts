import type { AgentHeader } from './overview'
import {
  CheckGrpc as WailsCheckGrpc, CancelGrpc as WailsCancelGrpc,
  PickGrpcFiles as WailsPickGrpcFiles, ExportGrpcReport as WailsExportGrpcReport,
} from '@wailsjs/go/main/GrpcService'
import type { RunReport } from './scenarios'

// ---- Agent Interoperability: Protocols, gRPC ----

export interface GrpcMetadataIO {
  name: string
  value: string
}

export interface GrpcInput {
  headerVars: AgentHeader[]
  address: string
  plaintext: boolean
  caFile: string
  clientCertFile: string
  clientKeyFile: string
  timeoutSeconds: number
  protos: string[]
  importPaths: string[]
  descriptorSet: string
  /** Called only when given */
  method: string
  data: string
  showReply: boolean
  metadata: GrpcMetadataIO[]
}

export type InteropStatus = 'passed' | 'failed' | 'warning' | 'not-checked' | 'not-applicable'

export interface InteropStep {
  name: string
  status: InteropStatus
  detail: string
  checkId?: string
  why?: string
  fix?: string
  durationMs: number
}

export interface InteropMethod {
  name: string
  request: string
  response: string
  clientStreams?: boolean
  serverStreams?: boolean
}

export interface InteropVersions {
  spoken: string[] | null
  refused?: string[]
  declared?: boolean
  note?: string
}

export interface InteropCallResult {
  protocol: string
  tool: string
  expect: string
  status: InteropStatus
  steps: InteropStep[]
  reply?: string
}

export interface InteropShape {
  name: string
  direction: 'input' | 'output'
  fields: InteropField[]
}

export interface InteropField {
  name: string
  type?: string
  format?: string
  required?: boolean
}

export interface InteropClaim {
  capability: string
  claimed: boolean
  answers: 'yes' | 'no' | 'not-checked'
  detail?: string
}

export interface InteropReport {
  schemaVersion: number
  target: string
  protocol: string
  encrypted: boolean
  verdict: 'answers-grpc' | 'answers-mcp' | 'answers-a2a' | 'answers-rest' | 'answers-http' | 'answers-websocket' | 'failed'
  verdictText: string
  scope?: string
  steps: InteropStep[]
  versions?: InteropVersions
  claims?: InteropClaim[]
  shapes?: InteropShape[]
  calls?: InteropCallResult[]
  contract?: { source: string; compared: boolean; services: { name: string; methods: InteropMethod[] }[] }
  offer?: {
    tools: { name: string; description?: string; arguments?: string[]; claimsReadOnly?: boolean }[]
    resources: string[]
    prompts: string[]
  skills?: string[]
  }
  call?: { method: string; status: string; reply?: string }
  notCovered: string[]
}

export interface GrpcOutput {
  report?: InteropReport
  error?: string
}

export type GrpcFileKind = 'proto' | 'folder' | 'descriptor' | 'pem'

export interface GrpcPickOutput {
  paths: string[]
  error?: string
}

export async function checkGrpc(input: GrpcInput): Promise<GrpcOutput> {
  return (await WailsCheckGrpc(input as never)) as unknown as GrpcOutput
}

export async function cancelGrpc(): Promise<void> {
  await WailsCancelGrpc()
}

export async function pickGrpcFiles(kind: GrpcFileKind): Promise<GrpcPickOutput> {
  return await WailsPickGrpcFiles(kind)
}

export async function exportGrpcReport(format: 'markdown' | 'json'): Promise<RunReport> {
  return (await WailsExportGrpcReport(format)) as unknown as RunReport
}
