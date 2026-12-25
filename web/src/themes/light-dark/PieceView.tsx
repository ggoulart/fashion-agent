import { Link } from 'react-router'
import { photoURL } from '../../api/client.ts'
import { Facts } from '../../components/Facts.tsx'
import { Icon } from '../../components/Icon.tsx'
import { closetURL } from '../../domain/browse.ts'
import { looksWith } from '../../domain/lookFacts.ts'
import { detailsOf, price, shopOf, tagsOf, usedText, warmthOf } from '../../domain/pieceFacts.ts'
import type { Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { useTrack } from '../../hooks/useTrack.ts'
import { BackButton } from './BackButton.tsx'
import { Bar } from './Bar.tsx'
import { LookCard } from './LookCard.tsx'

export function PieceView({ piece: p }: { piece: Piece }) {
  const { closet } = useSite(), { track, now, go } = useTrack()
  const shop = shopOf(p), used = usedText('Usada', p.usage), warmth = warmthOf(p, closet.tshirt), details = detailsOf(p), looks = looksWith(closet, p)
  return <><Bar /><main className="piece">
    <div className="photos"><BackButton to={closetURL(closet.slug)} />
      {closet.own && <Link className="e-edit" to="edit"><Icon name="pen" size={20} />Editar</Link>}
      <div className="track" {...track}>{p.photos.length ? p.photos.map(id => <span className="tile" key={id}><img src={photoURL(closet.slug, id)} alt={p.name} /></span>) : <span className="tile"><i>sem foto</i></span>}</div>
      {p.photos.length > 1 && <div className="thumbs">{p.photos.map((id, i) =>
        <button type="button" className="tile" key={id} aria-label={`Foto ${i + 1}`} aria-current={i === now} onClick={() => go(i)}><img src={photoURL(closet.slug, id)} alt="" /></button>)}</div>}
    </div>
    <div className="text">
      {p.brand && <p className="brand"><Link to={closetURL(closet.slug, { brand: p.brand })}>{p.brand}</Link></p>}
      <h1>{p.name}</h1>
      {price(p) && <p className="price">{price(p)}</p>}<p className="about">Nº {p.id}</p>
      {used && <p className="used">{used}</p>}
      {p.doubt && <p className="note">A confirmar: {p.doubt}</p>}
      {shop && <><a className="btn" href={p.link} target="_blank" rel="noopener noreferrer">Ver na loja</a><p className="about shop">{p.linkText && `${p.linkText}, em `}{shop}</p></>}
      {tagsOf(p).length > 0 && <details open><summary>Categorias</summary><ul className="tags">{tagsOf(p).map(t => <li key={t}>{t}</li>)}</ul></details>}
      {warmth.length > 0 && <details><summary>Quanto esquenta</summary><Facts facts={warmth} /></details>}
      {details.length > 0 && <details><summary>Detalhes da peça</summary><Facts facts={details} /></details>}
    </div>
    {looks.length > 0 && <section className="with"><h2>Looks com esta peça</h2><div className="looks">{looks.map(l => <LookCard key={l.id} look={l} />)}</div></section>}
  </main></>
}
