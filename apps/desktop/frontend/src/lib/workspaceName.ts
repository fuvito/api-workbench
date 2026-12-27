// The temporary workspaces the local servers open are folders with a random name, which says
// nothing to a reader.
const TEMPORARY: [prefix: string, name: string][] = [
  ['clrsig-demo-', 'Demo Server'],
  ['clrsig-conformance-', 'Conformance Server'],
  ['clrsig-contract-', 'Contract Validation Server'],
]

export function workspaceName(path: string): { name: string; temporary: boolean } {
  const folder = path.replace(/\\/g, '/').split('/').filter(Boolean).pop() ?? ''
  const server = TEMPORARY.find(([prefix]) => folder.startsWith(prefix))
  return server ? { name: server[1], temporary: true } : { name: folder, temporary: false }
}
