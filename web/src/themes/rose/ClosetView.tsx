import { useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { photoURL } from '../../api/client.ts'
import art from '../../art.svg'
import { AddButton } from '../../components/AddButton.tsx'
import { useSite } from '../../components/site.ts'
import { useSearch, useSearchText } from '../../components/useSearch.ts'
import { type Browsing, closetURL, type Dimension, groupOf, groupsWithOthers, looksTab, occasionsOf, ordered, tabsOf, views } from '../../model/browse.ts'
import { aboutLook } from '../../model/facts.ts'
import type { Piece } from '../../model/types.ts'
import { Cover, Menu, useWhole } from './parts.tsx'

const few = 8

export function ClosetView({ browsing: b }: { browsing: Browsing }) {
  const { closet } = useSite()
  return <><Menu /><main>
    <header>
      <img className="art" src={art} alt="" width="390" height="222" />
      <h1 className="brand"><Link to={closetURL(closet.slug)}>Fashion Agent</Link></h1>
      <p className="sub">Concierge de estilo<br />– {closet.name} –</p>
      <nav aria-label="Seções">{['', ...tabsOf(closet), looksTab].map(t =>
        <Link key={t} to={closetURL(closet.slug, { tab: t })} aria-current={!b.view && t === b.tab ? 'page' : undefined}>{t || 'Tudo'}</Link>)}</nav>
    </header>
    {b.tab === looksTab ? <Looks /> : <Pieces b={b} />}
  </main></>
}

function Looks() {
  const { closet } = useSite(), [query] = useSearchParams()
  const occasions = occasionsOf(closet), asked = query.get('occasion') ?? ''
  const occasion = occasions.includes(asked) ? asked : ''
  const looks = closet.looks.filter(l => !occasion || l.occasions.includes(occasion))
  return <>
    {occasions.length > 0 && <p className="look-filters">{['', ...occasions].map(o =>
      <Link key={o} to={closetURL(closet.slug, { tab: looksTab, occasion: o })} replace preventScrollReset aria-current={o === occasion || undefined}>{o || 'Todos'}</Link>)}</p>}
    {looks.length ? <div className="grid looks">{looks.map(l => <Link className="card" key={l.id} to={`/${closet.slug}/looks/${l.id}`}>
      <Cover look={l} /><b>{l.name}</b>{aboutLook(l) && <small>{aboutLook(l)}</small>}</Link>)}</div>
      : <p className="empty">Nenhum look salvo ainda. Peça ao Claude para montar um com estas peças e, quando gostar, diga “salva esse look”.</p>}
  </>
}

type Section = { name: string; pieces: Piece[] }

function Pieces({ b }: { b: Browsing }) {
  const { closet } = useSite(), { toggle, search, clear } = useSearch(), group = groupOf(closet)
  const text = useSearchText(b.text, search)
  const [open, setOpen] = useState(false)
  const found = ordered(closet, b, false), narrowed = b.chosen.length > 0 || !!b.text
  const sections: Section[] = b.plain
    ? groupsWithOthers(closet).map(g => ({ name: g.name, pieces: found.filter(p => group(p) === g) }))
    : [{ name: b.group || (b.view && views[b.view]) || 'Resultado', pieces: found }]
  const shown = sections.filter(s => s.pieces.length)
  const grid = !b.plain || shown.length === 1
  const back = b.view ? closetURL(closet.slug) : b.group ? closetURL(closet.slug, { tab: b.tab }) : ''

  return <>
    <form className="search" role="search" onSubmit={e => { e.preventDefault(); setOpen(false) }}>
      <input id="search" type="search" placeholder="Buscar peça, marca ou nº" aria-label="Buscar" autoComplete="off" {...text} />
      <details className={b.chosen.length ? 'active' : undefined} open={open} onToggle={e => { if (e.target === e.currentTarget) setOpen(e.currentTarget.open) }}>
        <summary>filtrar{b.chosen.length > 0 && ` (${b.chosen.length})`}</summary>
        {b.dimensions.map(d => <Filter key={d.key} d={d} onToggle={v => toggle(d.key, v)} />)}
        <button className="btn main">Ver peças ({found.length})</button>
      </details>
      {b.chosen.length > 0 && <p className="chosen">{b.chosen.map(c =>
        <button type="button" key={c.key + c.value} aria-label={`Tirar o filtro ${c.value}`} onClick={() => toggle(c.key, c.value)}>{c.value} ×</button>)}</p>}
      {narrowed && <p className="clear"><button type="button" onClick={clear}>limpar tudo</button></p>}
    </form>
    {shown.map(s => <section key={s.name}>
      <div className="title"><h2>{s.name}</h2><i />{back ? <Link to={back}>‹ voltar</Link>
        : !grid && <Link to={closetURL(closet.slug, { tab: b.tab, group: s.name })}>ver tudo ({s.pieces.length}) ›</Link>}</div>
      <div className={grid ? 'grid' : 'rail'}>{s.pieces.map(p => <Card key={p.id} piece={p} doubt={b.view === 'check'} />)}</div>
    </section>)}
    {!shown.length && <p className="empty">{b.view === 'check' && !narrowed ? 'Nada para conferir neste closet.' : closet.pieces.length ? 'Nenhuma peça com essa combinação.'
      : `Este closet ainda está vazio.${closet.own ? ' Adicione a primeira peça aqui ou peça ao Claude.' : ''}`}</p>}
    {closet.pieces.length > 0 && <p className="count" role="status">{found.length} de {closet.pieces.length} peças</p>}
    <AddButton />
  </>
}

function Card({ piece: p, doubt }: { piece: Piece; doubt: boolean }) {
  const { closet } = useSite(), whole = useWhole()
  return <Link className={'card' + whole(p)} to={`/${closet.slug}/pieces/${p.id}`}>
    <span className="frame">{p.photos[0] ? <img src={photoURL(closet.slug, p.photos[0])} alt="" loading="lazy" /> : <span className="blank">sem foto</span>}</span>
    <b>{p.name}</b><small>Nº {p.id}</small>{doubt && p.doubt && <em>{p.doubt}</em>}</Link>
}

function Filter({ d, onToggle }: { d: Dimension; onToggle: (value: string) => void }) {
  const folds = d.options.length > few + 2
  const main = folds ? d.options.slice(0, few) : d.options, more = folds ? d.options.slice(few) : []
  const chips = (options: Dimension['options']) => <div className="chips">{options.map(o =>
    <label className="chip" key={o.value}><input type="checkbox" checked={o.checked} onChange={() => onToggle(o.value)} /><span>{o.value}</span></label>)}</div>
  const [start] = useState(() => more.some(o => o.checked))
  return <fieldset><legend>{d.label}</legend>{chips(main)}
    {more.length > 0 && <details className="more" open={start}><summary>ver todas (+{more.length})</summary>{chips(more)}</details>}</fieldset>
}
