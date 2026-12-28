// The two purposes of the product, and which pages serve each. Requests helps either, and the tools
// are neither. Coverage counts only what has a spec, so it is not Contract Validation's.
export const PURPOSE: Partial<Record<string, 'Contract Validation' | 'Spec Conformance'>> = {
  scenarios: 'Contract Validation',
  conformance: 'Spec Conformance',
  coverage: 'Spec Conformance',
}
