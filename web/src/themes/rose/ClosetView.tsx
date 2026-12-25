import { Link } from 'react-router'
import { type Browsing, closetURL, looksTab, tabsOf } from '../../domain/browse.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Looks } from './Looks.tsx'
import { Pieces } from './Pieces.tsx'
import { TopMenu } from './TopMenu.tsx'
import art from '../../art.svg'

export function ClosetView({ browsing: b }: { browsing: Browsing }) {
  const { closet } = useSite()
  return <><TopMenu /><main>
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
