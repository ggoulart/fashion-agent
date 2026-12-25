import { useEffect, useRef, useState } from 'react'
import { Link, useLocation, useSearchParams } from 'react-router'
import { AddButton } from '../../components/AddButton.tsx'
import { Icon } from '../../components/Icon.tsx'
import { useSite } from '../../components/site.ts'
import { useSearch, useSearchText } from '../../components/useSearch.ts'
import { type Browsing, closetURL, type Dimension, looksTab, newestFirst, occasionsOf, ordered, shelves, views } from '../../model/browse.ts'
import { aboutLook, newestWholeLook } from '../../model/facts.ts'
import { plural } from '../../model/names.ts'
import { Bar, Card, Cover, LookCard, Tabs, Tile } from './parts.tsx'

const news = 10

export function ClosetView({ browsing: b }: { browsing: Browsing }) {
  const { closet } = useSite(), { search } = useSearch()
  const field = useRef<HTMLInputElement>(null)
  const asked = useLocation().hash === '#search'
  const [open, setOpen] = useState(asked)
  useEffect(() => { if (open) field.current?.focus() }, [open])
  const text = useSearchText(b.text, search)
  const onLooks = b.tab === looksTab, home = b.plain && !b.tab && closet.pieces.length > 0

  return <>
    <Bar onFind={onLooks ? undefined : () => { setOpen(true); field.current?.focus() }} />
    <main>
      <Tabs current={b.view ? undefined : b.tab} />
      {!onLooks && <form role="search" onSubmit={e => { e.preventDefault(); field.current?.blur() }}>
        <label className={'field' + (open || b.text ? ' shown' : '')}><Icon name="lens" size={24} />
          <input id="search" type="search" ref={field} placeholder="Buscar peça, marca ou nº" aria-label="Buscar" autoComplete="off" {...text} /></label>
      </form>}
      {onLooks ? <Looks /> : home ? <Home /> : <Shop b={b} />}
      {!onLooks && <AddButton />}
    </main>
  </>
}

function Looks() {
  const { closet } = useSite(), [query] = useSearchParams()
  const occasions = occasionsOf(closet), asked = query.get('occasion') ?? ''
  const occasion = occasions.includes(asked) ? asked : ''
  const looks = closet.looks.filter(l => !occasion || l.occasions.includes(occasion))
  return <>
    {occasions.length > 0 && <p className="pills">{['', ...occasions].map(o =>
      <Link key={o} to={closetURL(closet.slug, { tab: looksTab, occasion: o })} replace preventScrollReset aria-current={o === occasion || undefined}>{o || 'Todos'}</Link>)}</p>}
    {looks.length ? <div className="looks">{looks.map(l => <LookCard key={l.id} look={l} />)}</div>
      : <p className="empty">Nenhum look salvo ainda. Peça ao Claude para montar um com estas peças e, quando gostar, diga “salva esse look”.</p>}
  </>
}

function Home() {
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

function Shop({ b }: { b: Browsing }) {
  const { closet } = useSite(), { toggle, clear } = useSearch()
  const found = ordered(closet, b, true), narrowed = b.chosen.length > 0 || !!b.text
  return <div className={'shop' + (b.groups.length ? ' beside' : '')}>
    <h1>{b.group || (b.view && views[b.view]) || b.tab || 'Resultado'}</h1>
    {b.groups.length > 0 && <nav className="groups" aria-label="Grupos">{['', ...b.groups].map(g =>
      <Link key={g} to={closetURL(closet.slug, { tab: b.tab, group: g })} aria-current={g === b.group || undefined}>{g || b.tab}</Link>)}</nav>}
    <div className="goods">
      <div className="pills">{b.dimensions.map(d => <Filter key={d.key} d={d} found={found.length} onToggle={v => toggle(d.key, v)} />)}</div>
      {narrowed && <p className="chosen">{b.chosen.map(c =>
        <button type="button" key={c.key + c.value} aria-label={`Tirar o filtro ${c.value}`} onClick={() => toggle(c.key, c.value)}>{c.value} ×</button>)}
        <button type="button" className="clear" onClick={clear}>Limpar tudo</button></p>}
      {found.length ? <><p className="count" role="status">{narrowed ? `${found.length} de ${closet.pieces.length} peças` : plural(found.length, 'peça', 'peças')}</p>
        <div className="grid">{found.map(p => <Card key={p.id} piece={p} doubt={b.view === 'check'} />)}</div></>
        : <p className="empty">{b.view === 'check' && !narrowed ? 'Nada para conferir neste closet.' : closet.pieces.length ? 'Nenhuma peça com essa combinação.'
          : `Este closet ainda está vazio.${closet.own ? ' Adicione a primeira peça aqui ou peça ao Claude.' : ''}`}</p>}
    </div>
  </div>
}

function Filter({ d, found, onToggle }: { d: Dimension; found: number; onToggle: (value: string) => void }) {
  const details = useRef<HTMLDetailsElement>(null)
  const close = () => { if (details.current) { details.current.open = false; details.current.querySelector('summary')?.focus() } }
  return <details name="filter" className={d.chosen ? 'on' : undefined} ref={details} onKeyDown={e => { if (e.key === 'Escape' && details.current?.open) close() }}>
    <summary>{d.label}{d.chosen > 0 && ` (${d.chosen})`}</summary>
    <fieldset><legend>{d.label}</legend>
      <div className="options">{d.options.map(o => <label key={o.value}><input type="checkbox" checked={o.checked} onChange={() => onToggle(o.value)} />{o.value}</label>)}</div>
      <button type="button" className="btn" onClick={close}>Ver {plural(found, 'peça', 'peças')}</button></fieldset></details>
}
