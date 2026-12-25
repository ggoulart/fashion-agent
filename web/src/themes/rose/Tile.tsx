import { photoURL } from '../../api/client.ts'
import type { Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { useWhole } from './useWhole.ts'

export function Tile({ piece: p }: { piece: Piece }) {
  const { closet } = useSite(), whole = useWhole()
  return <span className={'tile' + whole(p)}>{p.photos[0] && <img src={photoURL(closet.slug, p.photos[0])} alt="" loading="lazy" />}</span>
}
