import { Link } from 'react-router'
import { photoURL } from '../../api/client.ts'
import { Icon } from '../../components/Icon.tsx'
import { MenuButton } from '../../components/Menu.tsx'
import { useSite } from '../../components/site.ts'
import { closetURL, looksTab, tabsOf } from '../../model/browse.ts'
import { aboutLook, price, worn } from '../../model/facts.ts'
import type { Look, Piece } from '../../model/types.ts'

export function Bar({ onFind }: { onFind?: () => void }) {
  const { account, closet } = useSite(), home = closetURL(closet.slug)
  const seen = account.closets.toSorted((a, b) => Number(b.slug === account.own) - Number(a.slug === account.own))
  return <header className="bar">
    <MenuButton><Icon name="menu" size={24} /></MenuButton>
    {seen.length > 1 && <nav className="who" aria-label="Closets">{seen.map(c =>
      <Link key={c.slug} to={closetURL(c.slug)} aria-current={c.slug === closet.slug || undefined}>{c.slug === account.own ? 'Meu closet' : c.name}</Link>)}</nav>}
    <Link className="home" to={home}>{closet.name}</Link>
    {onFind ? <button type="button" className="find" aria-label="Buscar" onClick={onFind}><Icon name="lens" size={24} /></button>
      : <Link className="find" to={home + '#search'} aria-label="Buscar"><Icon name="lens" size={24} /></Link>}
  </header>
}

export function Tabs({ current }: { current?: string }) {
  const { closet } = useSite()
  return <nav className="tabs" aria-label="Seções">{['', ...tabsOf(closet), looksTab].map(t =>
    <Link key={t} to={closetURL(closet.slug, { tab: t })} aria-current={t === current ? 'page' : undefined}>{t || 'Tudo'}</Link>)}</nav>
}

export function Tile({ photo }: { photo?: string }) {
  const { closet } = useSite()
  return <span className="tile">{photo ? <img src={photoURL(closet.slug, photo)} alt="" loading="lazy" /> : <i>sem foto</i>}</span>
}

export function Card({ piece, doubt }: { piece: Piece; doubt?: boolean }) {
  const { closet } = useSite()
  return <Link className="card" to={`/${closet.slug}/pieces/${piece.id}`}><Tile photo={piece.photos[0]} />
    {piece.brand && <b>{piece.brand}</b>}<span className="name">{piece.name}</span>
    {price(piece) && <span className="cost">{price(piece)}</span>}{doubt && piece.doubt && <em>{piece.doubt}</em>}</Link>
}

export function Cover({ look }: { look: Look }) {
  const pieces = worn(useSite().closet, look).slice(0, 4)
  return <span className={`cover of${pieces.length}`}>{pieces.map(p => <Tile key={p.id} photo={p.photos[0]} />)}</span>
}

export function LookCard({ look }: { look: Look }) {
  const { closet } = useSite(), about = aboutLook(look)
  return <Link className="look" to={`/${closet.slug}/looks/${look.id}`}><Cover look={look} /><b>{look.name}</b>{about && <small>{about}</small>}</Link>
}
