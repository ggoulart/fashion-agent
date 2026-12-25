import { Link } from 'react-router'
import { closetURL, looksTab, tabsOf } from '../../domain/browse.ts'
import { useSite } from '../../hooks/useSite.ts'

export function Tabs({ current }: { current?: string }) {
  const { closet } = useSite()
  return <nav className="tabs" aria-label="Seções">{['', ...tabsOf(closet), looksTab].map(t =>
    <Link key={t} to={closetURL(closet.slug, { tab: t })} aria-current={t === current ? 'page' : undefined}>{t || 'Tudo'}</Link>)}</nav>
}
