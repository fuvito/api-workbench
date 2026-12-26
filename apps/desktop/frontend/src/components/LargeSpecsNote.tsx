/** Names the workspace specs a list leaves out because of their size. */
export function LargeSpecsNote({ names, leftOut }: { names?: string[]; leftOut?: number }) {
  if (!names?.length && !leftOut) return null
  return (
    <div className="text-caption text-amber-400 break-words">
      {!!names?.length && <p>Left out, larger than 64 MB: {names.join(', ')}. The command line reads any size.</p>}
      {!!leftOut && <p>{leftOut} more spec {leftOut === 1 ? 'file is' : 'files are'} not listed: the list is full. The command line reads any of them.</p>}
    </div>
  )
}
