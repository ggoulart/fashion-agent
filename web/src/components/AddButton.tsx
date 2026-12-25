import { Link } from 'react-router'
import { useSite } from '../hooks/useSite.ts'
import { Icon } from './Icon.tsx'

export function AddButton() {
  const { closet } = useSite()
  return closet.own && <Link className="e-fab" to={`/${closet.slug}/pieces/new`}><Icon name="plus" />Adicionar peça</Link>
}
