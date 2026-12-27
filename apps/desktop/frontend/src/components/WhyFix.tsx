// Why something is a problem and how to fix it: the same two rows wherever a problem is shown.
export function WhyFix({ why, fix, className = 'mt-1' }: { why: string; fix?: string; className?: string }) {
  return (
    <dl className={`grid grid-cols-[2.5rem_1fr] gap-x-2 gap-y-0.5 ${className}`}>
      <dt className="text-[var(--color-muted-foreground)]">Why</dt><dd>{why}</dd>
      {fix && <><dt className="text-[var(--color-muted-foreground)]">Fix</dt><dd>{fix}</dd></>}
    </dl>
  )
}
