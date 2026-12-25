import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { photoURL } from '../../api/client.ts'
import { Icon } from '../../components/Icon.tsx'
import { useBack, useSite } from '../../components/site.ts'
import { useTrack } from '../../components/useTrack.ts'
import { closetURL, looksTab } from '../../model/browse.ts'
import { detailsOf, type Fact, goodTo, looksWith, missingText, price, shopOf, tagsOf, usedText, warmthOf, worn } from '../../model/facts.ts'
import type { Look, Piece } from '../../model/types.ts'
import { Bar, Cover, LookCard, Tabs, Tile } from './parts.tsx'

function Back({ to }: { to: string }) {
  const back = useBack(to)
  return <button type="button" className="back" aria-label="Voltar" onClick={back}><Icon name="arrow" size={24} /></button>
}

const Facts = ({ facts }: { facts: Fact[] }) => <dl>{facts.map(f => <div key={f.label}><dt>{f.label}</dt><dd>{f.value}</dd></div>)}</dl>

export function PieceView({ piece: p }: { piece: Piece }) {
  const { closet } = useSite(), { track, now, go } = useTrack()
  const shop = shopOf(p), used = usedText('Usada', p.usage), warmth = warmthOf(p, closet.tshirt), details = detailsOf(p), looks = looksWith(closet, p)
  return <><Bar /><main className="piece">
    <div className="photos"><Back to={closetURL(closet.slug)} />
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

export function LookView({ look }: { look: Look }) {
  const { closet } = useSite()
  const good = goodTo(look), occasions = look.occasions.join(', '), used = usedText('Usado', look.usage)
  return <><Bar /><main className="piece">
    <div className="photos"><Back to={closetURL(closet.slug, { tab: looksTab })} /><Cover look={look} /></div>
    <div className="text">
      <h1>{look.name}</h1>
      {(occasions || good) && <p className="about">{occasions}{good && (occasions ? `, bom ${good}` : `Bom ${good}`)}</p>}
      {used && <p className="used">{used}</p>}
      {look.note && <p className="note">{look.note}</p>}
      <h2>Peças</h2><ul className="worn">{worn(closet, look).map(p => <li key={p.id}><Link to={`/${closet.slug}/pieces/${p.id}`}><Tile photo={p.photos[0]} />
        <span>{p.brand && <b>{p.brand}</b>}{p.name}<small>Nº {p.id}</small></span></Link></li>)}</ul>
      {look.missing > 0 && <p className="note">{missingText(look)}</p>}
    </div>
  </main></>
}

export function FormView({ children }: { children: ReactNode }) {
  return <><Bar /><main className="form"><Tabs />{children}</main></>
}

export function MessageView({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return <main className="closets"><h1>{title}</h1><p>{children}</p>{action && <div className="act">{action}</div>}</main>
}
