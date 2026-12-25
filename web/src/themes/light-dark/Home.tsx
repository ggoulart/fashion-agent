import { Link } from 'react-router'
import { closetURL, looksTab, newestFirst, shelves } from '../../domain/browse.ts'
import { aboutLook, newestWholeLook } from '../../domain/lookFacts.ts'
import { plural } from '../../domain/names.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Card } from './Card.tsx'
import { Cover } from './Cover.tsx'
import { Tile } from './Tile.tsx'

const news = 10

export function Home() {
  const { closet } = useSite(), look = newestWholeLook(closet)
  return <>
    {look && <section className="hero"><Cover look={look} />
      <div><h1>{look.name}</h1>{aboutLook(look) && <p>{aboutLook(look)}</p>}
        <Link className="btn" to={`/${closet.slug}/looks/${look.id}`}>Ver look</Link>
        <Link className="all" to={closetURL(closet.slug, { tab: looksTab })}>Todos os looks</Link></div></section>}
    <section><div className="title"><h2>Categorias</h2></div>
      <div className="shelves">{shelves(closet).map(s => <Link key={s.name} to={closetURL(closet.slug, { tab: s.tab, group: s.name })}>
        <Tile photo={s.photo} /><b>{s.name}</b><small>{plural(s.pieces, 'peça', 'peças')}</small></Link>)}</div></section>
    <section><div className="title"><h2>Novidades</h2><Link to={closetURL(closet.slug, { view: 'new' })}>Ver todas</Link></div>
      <div className="rail">{closet.pieces.toSorted(newestFirst).slice(0, news).map(p => <Card key={p.id} piece={p} />)}</div></section>
  </>
}
