import { byWeight } from '../../domain/lookFacts.ts'
import type { Look } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Tile } from './Tile.tsx'

export function Outfit({ look }: { look: Look }) {
  const { main, medium, small, hidden } = byWeight(useSite().closet, look)
  return <span className="outfit">
    {main && <span className="heavy"><Tile photo={main.photos[0]} /></span>}
    {medium.length > 0 && <span className="medium">{medium.map(p => <Tile key={p.id} photo={p.photos[0]} />)}</span>}
    {(small.length > 0 || hidden > 0) && <span className="small">{small.map(p => <Tile key={p.id} photo={p.photos[0]} />)}{hidden > 0 && <span className="tile more">+{hidden}</span>}</span>}
  </span>
}
