import { Link } from 'react-router'
import { Icon } from '../../components/Icon.tsx'
import { MenuButton } from '../../components/MenuButton.tsx'
import { closetURL } from '../../domain/browse.ts'
import { useSite } from '../../hooks/useSite.ts'

export function Bar({ onFind }: { onFind?: () => void }) {
  const { account, closet } = useSite(), home = closetURL(closet.slug)
  const seen = account.closets.toSorted((a, b) => Number(b.slug === account.own) - Number(a.slug === account.own))
  return <header className="bar">
    <MenuButton><Icon name="menu" size={24} /></MenuButton>
    {seen.length > 1 && <nav className="who" aria-label="Closets">{seen.map(c =>
      <Link key={c.slug} to={closetURL(c.slug)} aria-current={c.slug === closet.slug || undefined}>{c.slug === account.own ? 'Meu closet' : c.name}</Link>)}</nav>}
    <Link className="home" to={home}>{closet.name}</Link>
    <div className="acts">
      {onFind ? <button type="button" className="find" aria-label="Buscar" onClick={onFind}><Icon name="lens" size={24} /></button>
        : <Link className="find" to={home + '#search'} aria-label="Buscar"><Icon name="lens" size={24} /></Link>}
      {closet.own && <Link to={`/${closet.slug}/pieces/new`} aria-label="Adicionar peça" title="Adicionar peça"><Icon name="plus" size={26} /></Link>}
    </div>
  </header>
}
