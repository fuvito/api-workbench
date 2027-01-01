import type { AgentHeader } from './overview'
import {
  CheckRest as WailsCheckRest, CancelRest as WailsCancelRest, PickRestFiles as WailsPickRestFiles, ExportRestReport as WailsExportRestReport,
} from '@wailsjs/go/main/RestService'
import {
  CheckWs as WailsCheckWs, CancelWs as WailsCancelWs, PickWsFiles as WailsPickWsFiles, ExportWsReport as WailsExportWsReport,
} from '@wailsjs/go/main/WsService'
import type { RunReport } from './scenarios'
import type { GrpcPickOutput, InteropReport } from './grpc'
import type { McpHeaderIO } from './mcp'

// ---- Agent Interoperability: Protocols, REST and WebSocket ----

export interface EndpointInput {
  headerVars: AgentHeader[]
  address: string
  caFile: string
  clientCertFile: string
  clientKeyFile: string
  timeoutSeconds: number
  headers: McpHeaderIO[]
  /** WebSocket only, as are the two below */
  subprotocol: string
  /** Sent only when given */
  message: string
  showReply: boolean
}

export interface EndpointOutput {
  report?: InteropReport
  error?: string
}

export async function checkRest(input: EndpointInput): Promise<EndpointOutput> {
  return (await WailsCheckRest(input as never)) as unknown as EndpointOutput
}

export async function cancelRest(): Promise<void> {
  await WailsCancelRest()
}

export async function pickRestFiles(): Promise<GrpcPickOutput> {
  return await WailsPickRestFiles()
}

export async function exportRestReport(format: 'markdown' | 'json'): Promise<RunReport> {
  return (await WailsExportRestReport(format)) as unknown as RunReport
}

export async function checkWs(input: EndpointInput): Promise<EndpointOutput> {
  return (await WailsCheckWs(input as never)) as unknown as EndpointOutput
}

export async function cancelWs(): Promise<void> {
  await WailsCancelWs()
}

export async function pickWsFiles(): Promise<GrpcPickOutput> {
  return await WailsPickWsFiles()
}

export async function exportWsReport(format: 'markdown' | 'json'): Promise<RunReport> {
  return (await WailsExportWsReport(format)) as unknown as RunReport
}
