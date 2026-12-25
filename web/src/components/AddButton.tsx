import { Link } from 'react-router'
import { useSite } from '../hooks/useSite.ts'

export function AddButton() {
  const { closet } = useSite()
  return closet.own && !closet.pieces.length && <Link className="e-btn e-first" to={`/${closet.slug}/pieces/new`}>Adicionar peça</Link>
}
