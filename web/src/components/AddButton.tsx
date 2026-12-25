import { Link } from 'react-router'
import { Icon } from './Icon.tsx'
import { useSite } from './site.ts'

export function AddButton() {
  const { closet } = useSite()
  return closet.own && <Link className="e-fab" to={`/${closet.slug}/pieces/new`}><Icon name="plus" />Adicionar peça</Link>
}
