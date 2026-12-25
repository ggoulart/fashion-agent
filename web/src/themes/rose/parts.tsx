import { photoURL } from '../../api/client.ts'
import { MenuButton } from '../../components/Menu.tsx'
import { useSite } from '../../components/site.ts'
import { groupOf } from '../../model/browse.ts'
import { worn } from '../../model/facts.ts'
import type { Look, Piece } from '../../model/types.ts'

export const Menu = () => <MenuButton><svg width="22" height="16" viewBox="0 0 22 16" aria-hidden="true"><path d="M0 1h22M0 8h22M0 15h22" /></svg></MenuButton>

// useWhole tells the photos that must not be cropped: all but those of clothes.
export function useWhole() {
  const group = groupOf(useSite().closet)
  return (p: Piece) => (group(p).tab === 'Roupas' ? '' : ' whole')
}

export function Tile({ piece: p }: { piece: Piece }) {
  const { closet } = useSite(), whole = useWhole()
  return <span className={'tile' + whole(p)}>{p.photos[0] && <img src={photoURL(closet.slug, p.photos[0])} alt="" loading="lazy" />}</span>
}

export function Cover({ look }: { look: Look }) {
  const pieces = worn(useSite().closet, look).slice(0, 4)
  return <span className="frame"><span className={`cover of${pieces.length}`}>{pieces.map(p => <Tile key={p.id} piece={p} />)}</span></span>
}
