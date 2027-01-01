import type { AgentHeader } from './overview'
import {
  CheckA2a as WailsCheckA2a, CancelA2a as WailsCancelA2a, PickA2aFiles as WailsPickA2aFiles, ExportA2aReport as WailsExportA2aReport,
} from '@wailsjs/go/main/A2aService'
import type { RunReport } from './scenarios'
import type { GrpcPickOutput, InteropReport } from './grpc'
import type { McpHeaderIO } from './mcp'

// ---- Agent Interoperability: Protocols, A2A ----

export interface A2aInput {
  headerVars: AgentHeader[]
  address: string
  caFile: string
  clientCertFile: string
  clientKeyFile: string
  timeoutSeconds: number
  headers: McpHeaderIO[]
  /** Sent only when given */
  message: string
  showReply: boolean
  /** Lets the message go to another host that the card names */
  allowHost: boolean
}

export interface A2aOutput {
  report?: InteropReport
  error?: string
}

export async function checkA2a(input: A2aInput): Promise<A2aOutput> {
  return (await WailsCheckA2a(input as never)) as unknown as A2aOutput
}

export async function cancelA2a(): Promise<void> {
  await WailsCancelA2a()
}

export async function pickA2aFiles(): Promise<GrpcPickOutput> {
  return await WailsPickA2aFiles()
}

export async function exportA2aReport(format: 'markdown' | 'json'): Promise<RunReport> {
  return (await WailsExportA2aReport(format)) as unknown as RunReport
}
