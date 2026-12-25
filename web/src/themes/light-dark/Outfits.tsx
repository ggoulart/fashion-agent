import { useRef } from 'react'
import { Link } from 'react-router'
import { Icon } from '../../components/Icon.tsx'
import { closetURL, looksTab } from '../../domain/browse.ts'
import { aboutLook } from '../../domain/lookFacts.ts'
import type { Look } from '../../domain/types.ts'
import { useRow } from '../../hooks/useRow.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Outfit } from './Outfit.tsx'

export function Outfits({ looks }: { looks: Look[] }) {
  const { closet } = useSite(), row = useRef<HTMLDivElement>(null)
  const { now, atStart, atEnd, turn } = useRow(row, looks.length)
  const page = (l: Look) => `/${closet.slug}/looks/${l.id}`
  const [only] = looks
  if (only && looks.length === 1) return <section className="only"><Outfit look={only} />
    <div><h1>{only.name}</h1>{aboutLook(only) && <p>{aboutLook(only)}</p>}<Link className="btn" to={page(only)}>Ver look</Link></div></section>

  return <section>
    <div className="title"><h2>Looks</h2><div className="turn"><Link to={closetURL(closet.slug, { tab: looksTab })}>Ver todos</Link>
      {looks.length > 2 && <><button type="button" aria-label="Looks anteriores" aria-disabled={atStart} onClick={() => turn(-1)}><Icon name="arrow" size={20} /></button>
        <button type="button" aria-label="Próximos looks" aria-disabled={atEnd} onClick={() => turn(1)}><Icon name="arrow" size={20} /></button></>}</div></div>
    <div className="outfits" ref={row}>{looks.map(l => <Link className="look" key={l.id} to={page(l)}><Outfit look={l} /><b>{l.name}</b>{aboutLook(l) && <small>{aboutLook(l)}</small>}</Link>)}</div>
    <p className="dots" aria-hidden="true">{looks.map((l, i) => <i key={l.id} className={i === now ? 'on' : undefined} />)}</p>
  </section>
}
