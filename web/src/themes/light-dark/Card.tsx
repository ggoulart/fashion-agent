import { Link } from 'react-router'
import { price } from '../../domain/pieceFacts.ts'
import type { Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Tile } from './Tile.tsx'

export function Card({ piece, doubt }: { piece: Piece; doubt?: boolean }) {
  const { closet } = useSite()
  return <Link className="card" to={`/${closet.slug}/pieces/${piece.id}`}><Tile photo={piece.photos[0]} />
    {piece.brand && <b>{piece.brand}</b>}<span className="name">{piece.name}</span>
    {price(piece) && <span className="cost">{price(piece)}</span>}{doubt && piece.doubt && <em>{piece.doubt}</em>}</Link>
}
