import { useState } from 'react'
import { Link } from 'react-router'
import { AddButton } from '../../components/AddButton.tsx'
import { type Browsing, closetURL, groupOf, groupsWithOthers, ordered, views } from '../../domain/browse.ts'
import type { Piece } from '../../domain/types.ts'
import { useSearch } from '../../hooks/useSearch.ts'
import { useSearchText } from '../../hooks/useSearchText.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Card } from './Card.tsx'
import { Filter } from './Filter.tsx'

type Section = { name: string; pieces: Piece[] }

export function Pieces({ b }: { b: Browsing }) {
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
