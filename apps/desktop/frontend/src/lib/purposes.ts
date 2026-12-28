// The headings over the left bar's pages and their titles: the two purposes of the product, and
// Spec Review for the pages that only read a spec document. Requests helps any of them, and has none.
// Coverage counts only what has a spec, so it is not Contract Validation's.
export const HEADING: Partial<Record<string, 'Contract Validation' | 'Spec Conformance' | 'Spec Review'>> = {
  scenarios: 'Contract Validation',
  conformance: 'Spec Conformance',
  coverage: 'Spec Conformance',
  specreport: 'Spec Review',
  agentreadiness: 'Spec Review',
}
