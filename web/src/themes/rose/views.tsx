import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { photoURL } from '../../api/client.ts'
import { useBack, useSite } from '../../components/site.ts'
import { useTrack } from '../../components/useTrack.ts'
import { closetURL, looksTab } from '../../model/browse.ts'
import { detailsOf, type Fact, goodTo, looksWith, missingText, shopOf, tagsOf, usedText, warmthOf, worn } from '../../model/facts.ts'
import { priceText } from '../../model/money.ts'
import type { Look, Piece } from '../../model/types.ts'
import { Cover, Menu, Tile } from './parts.tsx'

function Top({ title, to, edit }: { title: string; to: string; edit?: boolean }) {
  const back = useBack(to)
  return <header className="top"><button type="button" onClick={back}>‹ voltar</button><b>{title}</b>{edit && <Link className="e-change" to="edit">editar</Link>}</header>
}

const Facts = ({ facts }: { facts: Fact[] }) => <dl>{facts.map(f => <div key={f.label}><dt>{f.label}</dt><dd>{f.value}</dd></div>)}</dl>

export function PieceView({ piece: p }: { piece: Piece }) {
  const { closet } = useSite(), { track, now, go } = useTrack()
  const price = p.priceCents ? '€' + priceText(p.priceCents) : ''
  const shop = shopOf(p), used = usedText('Usada', p.usage), warmth = warmthOf(p, closet.tshirt), details = detailsOf(p), looks = looksWith(closet, p)
  return <><Menu /><main className="piece">
    <Top title="Detalhes" to={closetURL(closet.slug)} edit={closet.own} />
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

export function LookView({ look }: { look: Look }) {
  const { closet } = useSite()
  const good = goodTo(look), occasions = look.occasions.join(', '), used = usedText('Usado', look.usage)
  return <><Menu /><main className="piece">
    <Top title="Look" to={closetURL(closet.slug, { tab: looksTab })} />
    <div className="photos"><Cover look={look} /></div>
    <div className="text">
      <h1 className="name">{look.name}</h1>
      {(occasions || good) && <p className="facts">{occasions && <span>{occasions}</span>}{good && <span>Bom {good}</span>}</p>}
      {used && <p className="used">{used}</p>}
      {look.note && <p className="note">{look.note}</p>}
      <h2>Peças</h2><ul className="worn">{worn(closet, look).map(p => <li key={p.id}><Link to={`/${closet.slug}/pieces/${p.id}`}><Tile piece={p} />
        <span><b>{p.name}</b><small>Nº {p.id}</small></span></Link></li>)}</ul>
      {look.missing > 0 && <p className="note">{missingText(look)}</p>}
    </div>
  </main></>
}

export function FormView({ children }: { children: ReactNode }) {
  return <><Menu /><main className="form">{children}</main></>
}

export function MessageView({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return <main className="piece message"><h1 className="name">{title}</h1><p className="empty">{children}</p>{action && <div className="act">{action}</div>}</main>
}
