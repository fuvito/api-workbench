import { EventsOn } from '@wailsjs/runtime/runtime'
import {
  CheckOverview as WailsCheck, CancelOverview as WailsCancel, PickOverviewFiles as WailsPick, ExportOverviewReport as WailsExport,
  ListSavedAgents as WailsListSavedAgents, LoadSavedAgent as WailsLoadSavedAgent, SaveAgent as WailsSaveAgent, SaveAgentBaseline as WailsSaveAgentBaseline,
  LoadAgentCalls as WailsLoadAgentCalls, SaveAgentCalls as WailsSaveAgentCalls, RunAgentCalls as WailsRunAgentCalls, ListAgentOperations as WailsListAgentOperations,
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
  expectRest: boolean
  expectWebSocket: boolean
  /** Headers read from environment variables of the app */
  headerVars: AgentHeader[]
  /** The saved agent that was opened, if one was */
  agentPath: string
  agentName: string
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
  result: 'answers' | 'not-found' | 'missing' | 'could-not-check' | 'not-spoken' | 'unreachable' | 'read'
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
  scope?: string
  checks: OverviewCheck[]
  findings: { check: string; checkId: string; status: string; detail: string; fix?: string }[]
  notCovered: string[]
  compared?: boolean
  changes?: { check: string; kind: 'failure' | 'note'; checkId: string; text: string }[]
}

export interface OverviewOutput {
  report?: OverviewReport
  /** The run was of a saved agent, so a baseline can be recorded */
  saved?: boolean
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

export interface AgentHeader {
  name: string
  env: string
}

export interface SavedAgent {
  path: string
  name: string
}

export interface SavedAgentsOutput {
  agents: SavedAgent[]
  /** A workspace is open, so agents can be saved */
  workspace: boolean
  error?: string
}

export interface SavedAgentOutput {
  path: string
  input: OverviewInput
  error?: string
}

export async function listSavedAgents(): Promise<SavedAgentsOutput> {
  return (await WailsListSavedAgents()) as unknown as SavedAgentsOutput
}

export async function loadSavedAgent(path: string): Promise<SavedAgentOutput> {
  return (await WailsLoadSavedAgent(path)) as unknown as SavedAgentOutput
}

export async function saveAgent(input: OverviewInput): Promise<SavedAgentOutput> {
  return (await WailsSaveAgent(input as never)) as unknown as SavedAgentOutput
}

export async function saveAgentBaseline(): Promise<{ path: string; error?: string }> {
  return (await WailsSaveAgentBaseline()) as unknown as { path: string; error?: string }
}

export type CallProtocol = 'mcp' | 'rest' | 'grpc' | 'a2a'

export interface AgentCall {
  protocol: CallProtocol
  /** The tool, operation or method; empty for an A2A message */
  name: string
  /** JSON, as typed */
  input: string
  expect: 'success' | 'refused'
  contains: string
  wrongInput: boolean
  /** A REST call that is not GET or HEAD */
  changesData: boolean
  /** Send a call that succeeded a second time, and the field of the reply that must not change */
  again: boolean
  same: string
  idempotencyKey: boolean
  /** Cancel the task an A2A message starts */
  cancel: boolean
}

export interface AgentCallsOutput {
  address: string
  calls: AgentCall[]
  report?: InteropReport
  error?: string
}

export async function loadAgentCalls(path: string): Promise<AgentCallsOutput> {
  return (await WailsLoadAgentCalls(path)) as unknown as AgentCallsOutput
}

export async function saveAgentCalls(path: string, calls: AgentCall[]): Promise<AgentCallsOutput> {
  return (await WailsSaveAgentCalls(path, calls as never)) as unknown as AgentCallsOutput
}

export async function listAgentOperations(path: string, token: string, protocol: CallProtocol): Promise<AgentCallsOutput> {
  return (await WailsListAgentOperations(path, token, protocol)) as unknown as AgentCallsOutput
}

export async function runAgentCalls(path: string, token: string, calls: AgentCall[]): Promise<AgentCallsOutput> {
  return (await WailsRunAgentCalls(path, token, calls as never)) as unknown as AgentCallsOutput
}

export type InteropKind = 'overview' | 'rest' | 'mcp' | 'ws' | 'grpc' | 'a2a'

// Calls cb with what a running check is waiting for ("interop:doing:<kind>"). Returns the function
// that stops listening. Outside the desktop app (tests, the browser mock) it does nothing.
export function onInteropDoing(kind: InteropKind, cb: (what: string) => void): () => void {
  try {
    const off = EventsOn(`interop:doing:${kind}`, cb) as unknown
    return typeof off === 'function' ? (off as () => void) : () => {}
  } catch {
    return () => {}
  }
}
