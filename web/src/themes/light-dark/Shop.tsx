import { Link } from 'react-router'
import { AddButton } from '../../components/AddButton.tsx'
import { type Browsing, closetURL, ordered, views } from '../../domain/browse.ts'
import { plural } from '../../domain/names.ts'
import { useSearch } from '../../hooks/useSearch.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Card } from './Card.tsx'
import { Filter } from './Filter.tsx'

export function Shop({ b }: { b: Browsing }) {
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
          : `Este closet ainda está vazio.${closet.own ? ' Adicione a primeira peça aqui ou peça ao Claude.' : ''}`}<AddButton /></p>}
    </div>
  </div>
}
