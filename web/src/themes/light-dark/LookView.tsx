import { Link } from 'react-router'
import { closetURL, looksTab } from '../../domain/browse.ts'
import { fromHeadToToe, goodTo, missingText } from '../../domain/lookFacts.ts'
import { usedText } from '../../domain/pieceFacts.ts'
import type { Look, Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { BackButton } from './BackButton.tsx'
import { Bar } from './Bar.tsx'
import { Tile } from './Tile.tsx'
import { WholeLook } from './WholeLook.tsx'

export function LookView({ look }: { look: Look }) {
  const { closet } = useSite()
  const good = goodTo(look), occasions = look.occasions.join(', '), used = usedText('Usado', look.usage)
  const { clothes, accessories } = fromHeadToToe(closet, look)
  const section = (title: string, pieces: Piece[], open: boolean) => pieces.length > 0 && <details open={open}><summary><span>{title} <small>{pieces.length}</small></span></summary>
    <ul className="worn">{pieces.map(p => <li key={p.id}><Link to={`/${closet.slug}/pieces/${p.id}`}><Tile photo={p.photos[0]} />
      <span>{p.brand && <b>{p.brand}</b>}{p.name}</span></Link></li>)}</ul></details>
  return <><Bar /><main className="piece">
    <div className="photos"><BackButton to={closetURL(closet.slug, { tab: looksTab })} /><WholeLook look={look} /></div>
    <div className="text">
      <h1>{look.name}</h1>
      {(occasions || good) && <p className="about">{occasions}{good && (occasions ? `, bom ${good}` : `Bom ${good}`)}</p>}
      {used && <p className="used">{used}</p>}
      {look.note && <p className="note">{look.note}</p>}
      {section('Roupas e calçados', clothes, true)}
      {section('Acessórios', accessories, clothes.length === 0)}
      {look.missing > 0 && <p className="note">{missingText(look)}</p>}
    </div>
  </main></>
}
