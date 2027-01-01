import type { AgentHeader } from './overview'
import {
  CheckMcp as WailsCheckMcp, CancelMcp as WailsCancelMcp, PickMcpFiles as WailsPickMcpFiles,
  ExportMcpReport as WailsExportMcpReport, ExportMcpToolList as WailsExportMcpToolList,
} from '@wailsjs/go/main/McpService'
import type { RunReport } from './scenarios'
import type { GrpcPickOutput, InteropReport } from './grpc'

// ---- Agent Interoperability: Protocols, MCP ----

export interface McpHeaderIO {
  name: string
  value: string
}

export interface McpInput {
  headerVars: AgentHeader[]
  url: string
  caFile: string
  clientCertFile: string
  clientKeyFile: string
  timeoutSeconds: number
  headers: McpHeaderIO[]
  /** A saved tool list to compare with */
  expectFile: string
  /** Called only when given */
  tool: string
  arguments: string
  showReply: boolean
}

export interface McpOutput {
  report?: InteropReport
  toolListRead: boolean
  error?: string
}

export async function checkMcp(input: McpInput): Promise<McpOutput> {
  return (await WailsCheckMcp(input as never)) as unknown as McpOutput
}

export async function cancelMcp(): Promise<void> {
  await WailsCancelMcp()
}

export async function pickMcpFiles(kind: 'toollist' | 'pem'): Promise<GrpcPickOutput> {
  return await WailsPickMcpFiles(kind)
}

export async function exportMcpReport(format: 'markdown' | 'json'): Promise<RunReport> {
  return (await WailsExportMcpReport(format)) as unknown as RunReport
}

export async function exportMcpToolList(): Promise<RunReport> {
  return (await WailsExportMcpToolList()) as unknown as RunReport
}
