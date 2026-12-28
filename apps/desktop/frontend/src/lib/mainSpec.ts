import { useEffect, useState } from 'react'
import { getMainSpec, setMainSpec } from '@/lib/bridge'
import type { MainSpec } from '@/lib/bridge'

const CHANGED = 'clrsig:main-spec'
const NONE: MainSpec = { written: '', spec: '', address: false }

/** The workspace's main spec; null until it has been read. It is optional: none is not a fault. */
export function useMainSpec(workspacePath?: string): MainSpec | null {
  const [main, setMain] = useState<MainSpec | null>(null)
  useEffect(() => {
    let current = true
    const read = async () => {
      let found = NONE
      try { found = (await getMainSpec()) ?? NONE } catch { /* outside the app there is none */ }
      if (current) setMain(found)
    }
    void read()
    const again = () => void read()
    window.addEventListener(CHANGED, again)
    return () => { current = false; window.removeEventListener(CHANGED, again) }
  }, [workspacePath])
  return main
}

/** Sets or, with "", removes the main spec, and tells every page that shows it. */
export async function changeMainSpec(spec: string): Promise<MainSpec> {
  const result = await setMainSpec(spec)
  if (!result.error) window.dispatchEvent(new Event(CHANGED))
  return result
}
