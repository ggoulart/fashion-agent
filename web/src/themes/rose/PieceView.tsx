import { Link } from 'react-router'
import { photoURL } from '../../api/client.ts'
import { Facts } from '../../components/Facts.tsx'
import { closetURL } from '../../domain/browse.ts'
import { looksWith } from '../../domain/lookFacts.ts'
import { priceText } from '../../domain/money.ts'
import { detailsOf, shopOf, tagsOf, usedText, warmthOf } from '../../domain/pieceFacts.ts'
import type { Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { useTrack } from '../../hooks/useTrack.ts'
import { TopBar } from './TopBar.tsx'
import { TopMenu } from './TopMenu.tsx'

export function PieceView({ piece: p }: { piece: Piece }) {
  const { closet } = useSite(), { track, now, go } = useTrack()
  const price = p.priceCents ? '€' + priceText(p.priceCents) : ''
  const shop = shopOf(p), used = usedText('Usada', p.usage), warmth = warmthOf(p, closet.tshirt), details = detailsOf(p), looks = looksWith(closet, p)
  return <><TopMenu /><main className="piece">
    <TopBar title="Detalhes" to={closetURL(closet.slug)} edit={closet.own} />
    <div className="photos">
      <div className="frame"><div className="track" {...track}>{p.photos.length ? p.photos.map(id => <img key={id} src={photoURL(closet.slug, id)} alt={p.name} />) : <span className="blank">sem foto</span>}</div></div>
      {p.photos.length > 1 && <div className="thumbs">{p.photos.map((id, i) =>
        <button type="button" className="frame" key={id} aria-label={`Foto ${i + 1}`} aria-current={i === now} onClick={() => go(i)}><img src={photoURL(closet.slug, id)} alt="" /></button>)}</div>}
    </div>
    <div className="text">
      <h1 className="name">{p.name}</h1><p className="number">Nº {p.id}</p>
      {used && <p className="used">{used}</p>}
      {tagsOf(p).length > 0 && <><h2>Categorias</h2><ul className="chips">{tagsOf(p).map(t => <li className="tag" key={t}>{t}</li>)}</ul></>}
      {p.doubt && <p className="note">A confirmar: {p.doubt}</p>}
      {(shop || price) && <><h2>{shop ? 'Na loja' : 'Preço'}</h2>
        <div className="price">{price && <b>{price}</b>}<span>{shop}</span></div>
        {p.linkText && <p className="note">{p.linkText}</p>}
        {shop && <a className="btn main" href={p.link} target="_blank" rel="noopener noreferrer">Ver na loja ↗</a>}</>}
      {looks.length > 0 && <><h2>Nos looks</h2><ul className="chips">{looks.map(l => <li key={l.id}><Link className="tag" to={`/${closet.slug}/looks/${l.id}`}>{l.name}</Link></li>)}</ul></>}
      {warmth.length > 0 && <><h2>Quanto esquenta</h2><Facts facts={warmth} /></>}
      {details.length > 0 && <><h2>Detalhes da peça</h2><Facts facts={details} /></>}
    </div>
  </main></>
}
