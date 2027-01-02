import { useState } from 'react'
import { Command } from './InteropParts'
import { cardCls, fieldCls, mutedCls, smallButtonCls } from '@/lib/interopStyles'

export type DemoServer = {
  name: string
  about: string
  /** Said after what this server is, in place of the panel's own note */
  note?: string
  /** Fills the form; the command does the same from a terminal */
  examples: { label: string; expect: string; command: string; fill: () => void }[]
  /** The command that only checks, when the examples do more than that */
  check?: string
}

type Props = {
  id: string
  title: string
  servers: DemoServer[]
  busy: boolean
  /** Said after what the server is, in place of the warning about a public one */
  note?: string
  /** What to do after filling in, as list items */
  children: React.ReactNode
}

// The servers for trying a protocol, one at a time.
export function TryServers({ id, title, servers, busy, note, children }: Props) {
  const [chosen, setChosen] = useState(0)
  const server = servers[chosen]
  return (
    <section id={id} aria-label={title} className={cardCls}>
      <label className="flex flex-wrap items-center gap-2">Server
        <select aria-label="Server" className={fieldCls} value={chosen} disabled={busy} onChange={e => {
          const i = Number(e.target.value)
          setChosen(i)
          // the whole form, not only the address: a token typed for one server must not go to another
          servers[i].examples[0].fill()
        }}>
          {servers.map((s, i) => <option key={s.name} value={i}>{s.name}</option>)}
        </select>
      </label>
      <p>{server.about} {server.note ?? note ?? 'It is not ours and may be unavailable. Do not send it real tokens or data.'}</p>
      <ol className="list-decimal pl-5 flex flex-col gap-1">
        <li>Choose a server, or press a button below. Either replaces what is in the form and sends nothing.</li>
        {children}
      </ol>
      <ul className="flex flex-col gap-2">
        {server.examples.map(x => (
          <li key={x.command} className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <button type="button" className={smallButtonCls} disabled={busy} onClick={x.fill}>{x.label}</button>
              <span className={mutedCls}>{x.expect}</span>
            </div>
            <Command line={x.command} />
          </li>
        ))}
      </ul>
      {server.check && (
        <>
          <p>To only check, from a terminal:</p>
          <Command key={server.check} line={server.check} />
        </>
      )}
      <p className={mutedCls}>The commands need <span className="font-mono">clrsig</span> of the same version as this app; check with <span className="font-mono">clrsig --version</span>.</p>
    </section>
  )
}
