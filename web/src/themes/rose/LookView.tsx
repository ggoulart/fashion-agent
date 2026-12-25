import { Link } from 'react-router'
import { closetURL, looksTab } from '../../domain/browse.ts'
import { goodTo, missingText, worn } from '../../domain/lookFacts.ts'
import { usedText } from '../../domain/pieceFacts.ts'
import type { Look } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Cover } from './Cover.tsx'
import { Tile } from './Tile.tsx'
import { TopBar } from './TopBar.tsx'
import { TopMenu } from './TopMenu.tsx'

export function LookView({ look }: { look: Look }) {
  const { closet } = useSite()
  const good = goodTo(look), occasions = look.occasions.join(', '), used = usedText('Usado', look.usage)
  return <><TopMenu /><main className="piece">
    <TopBar title="Look" to={closetURL(closet.slug, { tab: looksTab })} />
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
