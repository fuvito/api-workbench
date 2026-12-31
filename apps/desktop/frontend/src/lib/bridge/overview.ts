import {
  CheckOverview as WailsCheck, CancelOverview as WailsCancel, PickOverviewFiles as WailsPick, ExportOverviewReport as WailsExport,
} from '@wailsjs/go/main/OverviewService'
import type { RunReport } from './scenarios'
import type { GrpcPickOutput, InteropReport } from './grpc'

// ---- Agent Interoperability: Overview ----

export interface OverviewInput {
  address: string
  /** Sent as Authorization: Bearer */
  token: string
  expectMcp: boolean
  expectGrpc: boolean
  expectA2a: boolean
  /** An OpenAPI address or file, for Agent readiness */
  spec: string
  caFile: string
  clientCertFile: string
  clientKeyFile: string
  protos: string[]
  expectFile: string
  timeoutSeconds: number
}

export interface OverviewCheck {
  name: string
  result: 'answers' | 'not-found' | 'missing' | 'could-not-check' | 'unreachable' | 'read'
  resultText: string
  failures: number
  warnings: number
  report?: InteropReport
  readiness?: {
    verdict: string
    findings: { id: string; title: string; severity: string; operation: string; fix: string }[]
  }
  spec?: string
}

export interface OverviewReport {
  schemaVersion: number
  target: string
  time: string
  verdict: 'problems' | 'could-not-check' | 'needs-attention' | 'no-problem-found'
  verdictText: string
  checks: OverviewCheck[]
  findings: { check: string; checkId: string; status: string; detail: string; fix?: string }[]
  notCovered: string[]
}

export interface OverviewOutput {
  report?: OverviewReport
  error?: string
}

export async function checkOverview(input: OverviewInput): Promise<OverviewOutput> {
  return (await WailsCheck(input as never)) as unknown as OverviewOutput
}

export async function cancelOverview(): Promise<void> {
  await WailsCancel()
}

export async function pickOverviewFiles(kind: 'proto' | 'toollist' | 'pem'): Promise<GrpcPickOutput> {
  return await WailsPick(kind)
}

export async function exportOverviewReport(format: 'markdown' | 'json'): Promise<RunReport> {
  return (await WailsExport(format)) as unknown as RunReport
}
