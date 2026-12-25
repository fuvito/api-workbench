// A hint is shown as its first sentence; the rest waits behind "More". A sentence ends at . ! or ?
// followed by a space and a capital letter, so "e.g. foo" and "{{$guid}}" do not split it.
export function splitHelp(help: string): { first: string; rest: string } {
  const at = help.search(/[.!?]\s+(?=[A-Z])/)
  if (at < 0) return { first: help, rest: '' }
  return { first: help.slice(0, at + 1), rest: help.slice(at + 1).trim() }
}
