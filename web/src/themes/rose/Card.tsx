import { Link } from 'react-router'
import { photoURL } from '../../api/client.ts'
import type { Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { useWhole } from './useWhole.ts'

export function Card({ piece: p, doubt }: { piece: Piece; doubt: boolean }) {
  const { closet } = useSite(), whole = useWhole()
  return <Link className={'card' + whole(p)} to={`/${closet.slug}/pieces/${p.id}`}>
    <span className="frame">{p.photos[0] ? <img src={photoURL(closet.slug, p.photos[0])} alt="" loading="lazy" /> : <span className="blank">sem foto</span>}</span>
    <b>{p.name}</b><small>Nº {p.id}</small>{doubt && p.doubt && <em>{p.doubt}</em>}</Link>
}
