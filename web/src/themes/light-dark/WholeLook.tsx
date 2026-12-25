import { Link } from 'react-router'
import { fromHeadToToe } from '../../domain/lookFacts.ts'
import type { Look, Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Tile } from './Tile.tsx'

export function WholeLook({ look }: { look: Look }) {
  const { closet } = useSite()
  const { main, clothes, accessories } = fromHeadToToe(closet, look)
  const others = clothes.filter(p => p !== main), minor = accessories.filter(p => p !== main)
  const photo = (p: Piece) => <Link key={p.id} to={`/${closet.slug}/pieces/${p.id}`} aria-label={p.name}><Tile photo={p.photos[0]} /></Link>
  return <div className="whole">
    <div className="top">{main && photo(main)}{others.length > 0 && <div className="others">{others.map(photo)}</div>}</div>
    {minor.length > 0 && <div className="minor">{minor.map(photo)}</div>}
  </div>
}
