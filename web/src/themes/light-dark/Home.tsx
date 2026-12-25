import { Link } from 'react-router'
import { closetURL, newestFirst, shelves } from '../../domain/browse.ts'
import { newestLooks } from '../../domain/lookFacts.ts'
import { plural } from '../../domain/names.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Card } from './Card.tsx'
import { Outfits } from './Outfits.tsx'
import { Tile } from './Tile.tsx'

const news = 10

export function Home() {
  const { closet } = useSite(), looks = newestLooks(closet).slice(0, news)
  return <>
    {looks.length > 0 && <Outfits looks={looks} />}
    {closet.own && !closet.looks.length && <section className="no-looks"><h2>Nenhum look salvo ainda</h2>
      <p>Peça ao Claude para montar um com estas peças e, quando gostar, diga “salva esse look”.</p></section>}
    <section><div className="title"><h2>Categorias</h2></div>
      <div className="shelves">{shelves(closet).map(s => <Link key={s.name} to={closetURL(closet.slug, { tab: s.tab, group: s.name })}>
        <Tile photo={s.photo} /><b>{s.name}</b><small>{plural(s.pieces, 'peça', 'peças')}</small></Link>)}</div></section>
    <section><div className="title"><h2>Novidades</h2><Link to={closetURL(closet.slug, { view: 'new' })}>Ver todas</Link></div>
      <div className="rail">{closet.pieces.toSorted(newestFirst).slice(0, news).map(p => <Card key={p.id} piece={p} />)}</div></section>
  </>
}
